package ids

import (
	"fmt"

	"github.com/google/uuid"
)

type TokenId struct{ Uuid }

func NewTokenId() TokenId { return TokenId{GenerateUuid()} }

func NewTokenIdFromString(raw string) (TokenId, error) {
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return TokenId{}, fmt.Errorf("invalid token id: %w", err)
	}
	if parsed == uuid.Nil {
		return TokenId{}, fmt.Errorf("token id is empty")
	}
	return TokenId{NewUuid(parsed)}, nil
}
