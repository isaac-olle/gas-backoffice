package users

import (
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Repository interface {
	persistance.Repository[*User, ids.UserId]
}

// TotalsRepository reconciles and reads the list count projection.
type TotalsRepository interface {
	persistance.TotalsRepository
}
