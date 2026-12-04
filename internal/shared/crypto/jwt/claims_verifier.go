package jwt

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// ClaimsVerifier checks claims after the JWT signature has been verified.
type ClaimsVerifier struct {
	expected         map[string]any
	requiredStrings  []string
	verifyExpiration bool
}

func NewClaimsVerifier() *ClaimsVerifier {
	return &ClaimsVerifier{expected: make(map[string]any)}
}

func (v *ClaimsVerifier) WithExpectedClaim(name string, value any) *ClaimsVerifier {
	v.expected[name] = value
	return v
}

func (v *ClaimsVerifier) WithVerifyExpiration() *ClaimsVerifier {
	v.verifyExpiration = true
	return v
}

func (v *ClaimsVerifier) WithRequiredStringClaim(name string) *ClaimsVerifier {
	v.requiredStrings = append(v.requiredStrings, name)
	return v
}

func (v *ClaimsVerifier) Verify(claims map[string]any) error {
	jwtClaims := jwt.MapClaims(claims)
	if v.verifyExpiration {
		if err := jwt.NewValidator(jwt.WithExpirationRequired()).Validate(jwtClaims); err != nil {
			return err
		}
	}

	for _, name := range v.requiredStrings {
		value, _ := claims[name].(string)
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("missing or invalid string claim: %s", name)
		}
	}

	for name, expected := range v.expected {
		actual, present := claims[name]
		if !present {
			return fmt.Errorf("missing claim: %s", name)
		}
		if audience, ok := expected.(string); name == "aud" && ok {
			values, err := jwtClaims.GetAudience()
			if err != nil || !slices.Contains(values, audience) {
				return fmt.Errorf("invalid claim: %s", name)
			}
			continue
		}
		if !reflect.DeepEqual(actual, expected) {
			return fmt.Errorf("invalid claim: %s", name)
		}
	}
	return nil
}
