package seed

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	clientCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	clientCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/create"
	idpCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/identity_providers/application/create"
	prCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	prCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/create"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes"
	scopeAddAllowedClientCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/add_allowed_client"
	scopeCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/create"
	clientSecretCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_secrets/application/create"
	subscriptionCreateCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/create"
	createAdminCmd "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/application/create_user"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// seedRequest describes the initial state of the system, in the order it is created:
// the first administrator, the subscription that owns everything, the two protected
// resources with their scopes, the User Manager client and the identity providers.
type seedRequest struct {
	Admin              seedAdmin              `json:"admin"               binding:"required"`
	Subscription       seedSubscription       `json:"subscription"        binding:"required"`
	ProtectedResources seedProtectedResources `json:"protected_resources" binding:"required"`
	Client             seedClient             `json:"client"              binding:"required"`
	IdentityProviders  []seedIdentityProvider `json:"identity_providers"`
}

type seedAdmin struct {
	Name  string `json:"name"  binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

// seedSubscription is the GAS subscription. Its id is fixed by configuration because backoffice
// only accepts clients that belong to it.
type seedSubscription struct {
	Id   string `json:"id"   binding:"required"`
	Name string `json:"name" binding:"required"`
}

// seedProtectedResources holds the two resources of the platform. Backoffice is the one the
// User Manager client authenticates against and manages; Audit only declares its scopes.
type seedProtectedResources struct {
	Backoffice seedProtectedResource `json:"backoffice" binding:"required"`
	Audit      seedProtectedResource `json:"audit"      binding:"required"`
}

type seedProtectedResource struct {
	Id   string `json:"id"   binding:"required"`
	Name string `json:"name" binding:"required"`
	// Url is the base URL of the bounded context behind the resource. It becomes the "aud" claim
	// of the access tokens issued for it, so it must equal the URL that context validates.
	Url    string      `json:"url"    binding:"required,url"`
	Scopes []seedScope `json:"scopes" binding:"required,min=1,dive"`
}

type seedScope struct {
	Id   string `json:"id"   binding:"required"`
	Name string `json:"name" binding:"required"`
}

// seedClient is the User Manager OAuth client: a confidential client that uses
// authorization_code with PKCE and authenticates with a client_secret.
type seedClient struct {
	Id           string   `json:"id"            binding:"required"`
	Name         string   `json:"name"          binding:"required"`
	RedirectUris []string `json:"redirect_uris" binding:"required,min=1"`
	Secret       string   `json:"secret"        binding:"required"`
}

type seedIdentityProvider struct {
	Id                    string   `json:"id"                     binding:"required"`
	ReferenceName         string   `json:"reference_name"         binding:"required"`
	Name                  string   `json:"name"                   binding:"required"`
	Issuer                string   `json:"issuer"                 binding:"required"`
	ClientId              string   `json:"client_id"              binding:"required"`
	ClientSecret          string   `json:"client_secret"`
	AuthorizationEndpoint string   `json:"authorization_endpoint" binding:"required"`
	TokenEndpoint         string   `json:"token_endpoint"         binding:"required"`
	UserinfoEndpoint      string   `json:"userinfo_endpoint"`
	JwksUri               string   `json:"jwks_uri"               binding:"required"`
	Scopes                []string `json:"scopes"`
	BackofficeRedirectUri string   `json:"backoffice_redirect_uri"`
}

type seedResponse struct {
	AdminId string `json:"admin_id"`
}

type Handler struct {
	repo     seedRepository
	executor command.CommandExecutor
}

type seedRepository interface {
	IsSeeded(context.Context) (bool, error)
	MarkSeeded(context.Context) error
}

func NewHandler(repo seedRepository, executor command.CommandExecutor) *Handler {
	return &Handler{repo: repo, executor: executor}
}

func (h *Handler) Execute(c *gin.Context) {
	var req seedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isSeeded, err := h.repo.IsSeeded(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check seed state"})
		return
	}
	if isSeeded {
		c.JSON(http.StatusConflict, gin.H{"error": "system already seeded"})
		return
	}

	adminId := ids.NewUserId()
	subscriptionId, err := ids.NewSubscriptionIdFromString(req.Subscription.Id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	commands, appErr := h.buildCommands(adminId, subscriptionId, req)
	if appErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": appErr.Error()})
		return
	}

	// The seed actor is a system administrator. System administrators are
	// global and therefore do not receive a subscription membership.
	author, err := vo.NewUserAuthorFromString(adminId.String(), adminId.String(), vo.SystemAdministratorRole)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to build seed author"})
		return
	}
	ctx := vo.WithAuthor(c.Request.Context(), author)
	ctx = ids.WithSubscriptionId(ctx, subscriptionId)

	if err = h.executor.MultipleExecution(ctx, commands...); err != nil {
		var appErr *app_errors.AppError
		if errors.As(err, &appErr) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "seed failed"})
		return
	}

	if err = h.repo.MarkSeeded(c.Request.Context()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to mark seed as done"})
		return
	}

	c.JSON(http.StatusCreated, seedResponse{AdminId: adminId.String()})
}

// buildCommands returns the seed commands in dependency order: the owner and subscription,
// the protected resources with their scopes, the client with its secret and scope grants,
// and finally the identity providers.
func (h *Handler) buildCommands(adminId ids.UserId, subscriptionId ids.SubscriptionId, req seedRequest) ([]command.Command, error) {
	backofficeId, err := ids.NewProtectedResourceIdFromString(req.ProtectedResources.Backoffice.Id)
	if err != nil {
		return nil, err
	}
	auditId, err := ids.NewProtectedResourceIdFromString(req.ProtectedResources.Audit.Id)
	if err != nil {
		return nil, err
	}
	clientId, err := ids.NewClientIdFromString(req.Client.Id)
	if err != nil {
		return nil, err
	}

	// 1. First administrator and the subscription that owns the seeded resources.
	cmds := []command.Command{
		createAdminCmd.NewCommand(adminId, adminId, req.Admin.Name, vo.SystemAdministratorRole, true, req.Admin.Email),
		subscriptionCreateCmd.NewCommand(subscriptionId, req.Subscription.Name, adminId, true),
	}

	// 2. Protected resources and their scopes.
	backofficeCmds, backofficeScopeIds, err := buildProtectedResource(subscriptionId, backofficeId, req.ProtectedResources.Backoffice)
	if err != nil {
		return nil, err
	}
	auditCmds, auditScopeIds, err := buildProtectedResource(subscriptionId, auditId, req.ProtectedResources.Audit)
	if err != nil {
		return nil, err
	}
	cmds = append(cmds, backofficeCmds...)
	cmds = append(cmds, auditCmds...)

	// 3. The User Manager client receives every scope of both resources. It uses
	// authorization_code for the browser login and client_credentials to call Backoffice and Audit.
	cmds = append(cmds,
		clientCreateCmd.NewCommand(
			clientId,
			req.Client.Name,
			clientCreate.NewOwnership(subscriptionId),
			[]string{"authorization_code", "client_credentials"},
			req.Client.RedirectUris,
			false,
			true,
		),
		clientSecretCreateCmd.NewCommand(ids.NewClientSecretId(), clientId, req.Client.Secret),
	)
	// It also calls Audit as a machine client, so it receives the audit scopes.
	for _, scopeId := range append(backofficeScopeIds, auditScopeIds...) {
		cmds = append(cmds, scopeAddAllowedClientCmd.NewCommand(scopeId.String(), clientId.String()))
	}

	// 4. Identity providers.
	for _, idp := range req.IdentityProviders {
		idpId, err := ids.NewIdentityProviderIdFromString(idp.Id)
		if err != nil {
			return nil, err
		}

		idpScopes := idp.Scopes
		if len(idpScopes) == 0 {
			idpScopes = []string{"openid", "email", "profile"}
		}

		cmds = append(cmds, idpCreateCmd.NewCommand(
			idpId,
			idp.ReferenceName,
			idp.Name,
			idp.Issuer,
			idp.ClientId,
			idp.ClientSecret,
			idp.AuthorizationEndpoint,
			idp.TokenEndpoint,
			idp.UserinfoEndpoint,
			idp.JwksUri,
			idpScopes,
			idp.BackofficeRedirectUri,
		))
	}

	return cmds, nil
}

// buildProtectedResource returns the commands that create a system protected resource and its
// scopes, plus the scope ids selected for direct client grants in declaration order.
func buildProtectedResource(
	subscriptionId ids.SubscriptionId, id ids.ProtectedResourceId, resource seedProtectedResource,
) ([]command.Command, []ids.ScopeId, error) {
	cmds := []command.Command{
		prCreateCmd.NewCommand(id, resource.Name, prCreate.NewOwnership(subscriptionId), true).WithURL(resource.Url),
	}
	scopeIds := make([]ids.ScopeId, 0, len(resource.Scopes))
	for _, scope := range resource.Scopes {
		scopeId, err := ids.NewScopeIdFromString(scope.Id)
		if err != nil {
			return nil, nil, err
		}
		scopeIds = append(scopeIds, scopeId)
		cmds = append(cmds, scopeCreateCmd.NewCommand(
			scopeId, scope.Name, scopes.NewOwnershipFromVos(id, subscriptionId), true,
		))
	}
	return cmds, scopeIds, nil
}
