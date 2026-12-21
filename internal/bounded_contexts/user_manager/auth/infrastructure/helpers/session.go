package helpers

import (
	"fmt"
	"slices"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type SessionPersistence struct {
	encrypter persistance.Encrypter
}

func NewSessionPersistence(encrypter persistance.Encrypter) *SessionPersistence {
	return &SessionPersistence{encrypter: encrypter}
}

func (p *SessionPersistence) Encode(session *auth.Session) (*auth.SessionPrimitives, error) {
	primitives := session.ToPrimitives()
	if primitives.CSRFToken == "" {
		return primitives, nil
	}
	encrypted, err := p.encrypter.Encrypt(primitives.CSRFToken)
	if err != nil {
		return nil, fmt.Errorf("encrypt backoffice session CSRF token: %w", err)
	}
	primitives.CSRFToken = encrypted
	return primitives, nil
}

func (p *SessionPersistence) Decode(primitives *auth.SessionPrimitives) (*auth.Session, error) {
	if primitives.CSRFToken != "" {
		token, err := p.encrypter.Decrypt(primitives.CSRFToken)
		if err != nil {
			return nil, fmt.Errorf("decrypt backoffice session CSRF token: %w", err)
		}
		primitives.CSRFToken = token
	}
	return auth.SessionFromPrimitives(*primitives)
}

func (p *SessionPersistence) ValidateCriteria(criteriaValue criteria.Criteria) error {
	for _, filter := range criteriaValue.Filters {
		switch filter.Field {
		case "id", "user_id", "user_role":
		default:
			return fmt.Errorf("unsupported session filter field %q", filter.Field)
		}
		switch filter.Operator {
		case criteria.Equals:
			if _, ok := filter.Value.(string); !ok {
				return fmt.Errorf("session filter %q requires a string", filter.Field)
			}
		case criteria.AnyOf:
			if _, ok := filter.Value.([]string); !ok {
				return fmt.Errorf("session filter %q requires a string slice", filter.Field)
			}
		default:
			return fmt.Errorf("unsupported session filter operator %q", filter.Operator)
		}
	}
	return nil
}

func (p *SessionPersistence) Matches(primitives *auth.SessionPrimitives, criteriaValue criteria.Criteria) bool {
	for _, filter := range criteriaValue.Filters {
		var value string
		switch filter.Field {
		case "id":
			value = primitives.SessionId
		case "user_id":
			value = primitives.UserId
		case "user_role":
			value = primitives.Role
		}
		switch filter.Operator {
		case criteria.Equals:
			if value != filter.Value.(string) {
				return false
			}
		case criteria.AnyOf:
			if !slices.Contains(filter.Value.([]string), value) {
				return false
			}
		}
	}
	return true
}
