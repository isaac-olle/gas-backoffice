package protected_resources

import (
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/vos"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	aggregate2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/aggregate"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	ids2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

var protectedResourceAggregateName aggregate2.Name = aggregate2.ProtectedResource

type ProtectedResource struct {
	*aggregate2.Root
	id         ids2.ProtectedResourceId
	name       vos.ProtectedResourceName
	url        vos.ProtectedResourceURL
	ownership  Ownership
	isSystem   bool
	enabled    bool
	scopeIds   *vo.SetVo[ids2.ScopeId]
	version    int
	authorId   ids2.UserId
	authorRole vo.Role
}

func (pr *ProtectedResource) SubscriptionId() ids2.SubscriptionId { return pr.ownership.SubscriptionId }

func (pr *ProtectedResource) EnsureSubscriptionAccess(allowed []ids2.SubscriptionId) error {
	for _, id := range allowed {
		if id == pr.ownership.SubscriptionId {
			return nil
		}
	}
	return app_errors.ForbiddenError(ErrInvalidOwnership).
		WithDescription("resource does not belong to an accessible subscription")
}

func NewProtectedResource(prId ids2.ProtectedResourceId, name string, ownership Ownership, isSystem bool) (*ProtectedResource, error) {
	return NewProtectedResourceWithURL(prId, name, ownership, isSystem, "")
}

func NewProtectedResourceWithURL(prId ids2.ProtectedResourceId, name string, ownership Ownership, isSystem bool, rawURL string) (*ProtectedResource, error) {
	errArr := app_errors.NewEmptyErrorArray()

	prName, err := vos.NewProtectedResourceName(name)
	if err != nil {
		errArr.AddError(err)
	}
	prURL, err := vos.NewProtectedResourceURL(rawURL)
	if err != nil {
		errArr.AddError(err)
	}

	if errArr.HasErrors() {
		return nil, errArr
	}

	pr := &ProtectedResource{
		Root:      aggregate2.NewRoot(protectedResourceAggregateName),
		id:        prId,
		name:      prName,
		url:       prURL,
		ownership: ownership,
		isSystem:  isSystem,
		enabled:   true,
		scopeIds:  vo.NewEmptySetVo[ids2.ScopeId](),
		version:   1,
	}
	pr.Record(backoffice.NewProtectedResourceCreated(pr.id.String(), pr.name.String(), pr.ownership.SubscriptionId.String()))
	return pr, nil
}

func (pr *ProtectedResource) UpdateName(newName vos.ProtectedResourceName) {
	pr.name = newName
	pr.Record(backoffice.NewProtectedResourceNameUpdated(pr.id.String(), pr.name.String()))
}

func (pr *ProtectedResource) UpdateURL(newURL vos.ProtectedResourceURL) {
	pr.url = newURL
	pr.Record(backoffice.NewProtectedResourceURLUpdated(pr.id.String(), pr.url.String()))
}

func FromPrimitives(p ProtectedResourcePrimitives) (*ProtectedResource, error) {
	errArr := app_errors.NewEmptyErrorArray()

	id, err := ids2.NewProtectedResourceIdFromString(p.Id)
	if err != nil {
		errArr.AddError(err)
	}

	name := vos.ProtectedResourceNameFromPrimitives(p.Name)
	prURL, err := vos.NewProtectedResourceURL(p.URL)
	if err != nil {
		errArr.AddError(err)
	}

	ownership, err := NewOwnershipFromStrings(p.SubscriptionId)
	if err != nil {
		errArr.AddError(err)
	}

	scopeIds := vo.NewEmptySetVo[ids2.ScopeId]()
	for _, raw := range p.ScopeIds {
		scopeId, scErr := ids2.NewScopeIdFromString(raw)
		if scErr != nil {
			errArr.AddError(scErr)
		} else {
			scopeIds.Add(scopeId)
		}
	}

	if errArr.HasErrors() {
		return nil, errArr
	}
	var authorId ids2.UserId
	if p.AuthorId != "" {
		authorId, err = ids2.NewUserIdFromString(p.AuthorId)
		if err != nil {
			errArr.AddError(err)
		}
	}
	authorRole := vo.Role("")
	if p.AuthorRole != "" {
		authorRole, err = vo.NewRole(p.AuthorRole)
		if err != nil {
			errArr.AddError(err)
		}
	}
	if errArr.HasErrors() {
		return nil, errArr
	}

	// A persisted protected resource always has version >= 1 (the table
	// defaults new rows to 1, and Save always writes a positive version). A
	// zero only ever comes from a hand-built ProtectedResourcePrimitives{} in
	// a test that didn't set it.
	version := p.Version
	if version == 0 {
		version = 1
	}

	pr := &ProtectedResource{
		Root:       aggregate2.NewRoot(protectedResourceAggregateName),
		id:         id,
		name:       name,
		url:        prURL,
		ownership:  ownership,
		isSystem:   p.IsSystem,
		enabled:    p.Enabled,
		scopeIds:   scopeIds,
		version:    version,
		authorId:   authorId,
		authorRole: authorRole,
	}
	return pr, nil
}

func (pr *ProtectedResource) IsEnabled() bool { return pr.enabled }

func (pr *ProtectedResource) Enable() {
	pr.enabled = true
	pr.Record(backoffice.NewProtectedResourceEnabled(pr.id.String()))
}

func (pr *ProtectedResource) Disable() {
	pr.enabled = false
	pr.Record(backoffice.NewProtectedResourceDisabled(pr.id.String()))
}

func (pr *ProtectedResource) IsSystemResource() bool { return pr.isSystem }

// AddScopeId and RemoveScopeId keep the denormalized, event-driven read cache
// of this protected resource's scopes in sync. They record no event: the
// primary domain action is the Scope's own creation/deletion.
func (pr *ProtectedResource) AddScopeId(scopeId ids2.ScopeId) {
	pr.scopeIds.Add(scopeId)
}

func (pr *ProtectedResource) RemoveScopeId(scopeId ids2.ScopeId) {
	pr.scopeIds.Remove(scopeId)
}

func (pr *ProtectedResource) Delete() {
	pr.Record(backoffice.NewProtectedResourceDeleted(pr.id.String(), pr.ownership.SubscriptionId.String()))
}

// EnsureOwnership allows the caller when the protected resource belongs to
// the given subscription. Membership of the caller in that subscription is
// validated earlier, at the subscription path param middleware.
func (pr *ProtectedResource) EnsureOwnership(subscriptionIds []ids2.SubscriptionId, allowAll ...bool) error {
	if len(allowAll) > 0 && allowAll[0] {
		return nil
	}
	for _, id := range subscriptionIds {
		if id == pr.ownership.SubscriptionId {
			return nil
		}
	}
	return app_errors.ForbiddenError(ErrInvalidOwnership).
		WithDescription("resource does not belong to an accessible subscription")
}

func (pr *ProtectedResource) Id() ids2.ProtectedResourceId { return pr.id }
