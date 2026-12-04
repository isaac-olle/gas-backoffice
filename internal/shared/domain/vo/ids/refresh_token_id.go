package ids

import (
	"fmt"

	"github.com/google/uuid"
)

type RefreshTokenId struct{ Uuid }

func NewRefreshTokenId() RefreshTokenId {
	return RefreshTokenId{GenerateUuid()}
}

func NewRefreshTokenIdFromString(raw string) (RefreshTokenId, error) {
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return RefreshTokenId{}, fmt.Errorf("invalid refresh token id: %w", err)
	}
	if parsed == uuid.Nil {
		return RefreshTokenId{}, fmt.Errorf("refresh token id is empty")
	}
	return RefreshTokenId{NewUuid(parsed)}, nil
}
