package infrastructure

import (
	"fmt"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
)

// AppendNamePage expects a SELECT with a WHERE clause and text name and id columns.
func AppendNamePage(sql string, args []any, page *criteria.PageRequest) (string, []any) {
	if page == nil {
		return sql, args
	}
	if page.After != nil {
		sql += fmt.Sprintf(" AND (name, id) > ($%d, $%d)", len(args)+1, len(args)+2)
		args = append(args, page.After.Value, page.After.ID)
	}
	return sql + fmt.Sprintf(" ORDER BY name, id LIMIT $%d", len(args)+1), append(args, page.Limit+1)
}

// AppendLogPage expects a SELECT with a WHERE clause. idColumn is a constant SQL identifier.
func AppendLogPage(sql, idColumn string, page criteria.PageRequest) (string, []any, error) {
	var args []any
	idCast := "::text"
	if idColumn == "event_id" {
		idCast += "::uuid"
	}
	if page.After != nil {
		if page.After.Value == "" {
			sql += " AND occurred_at IS NULL AND " + idColumn + " < $1" + idCast
			args = append(args, page.After.ID)
		} else {
			at, err := time.Parse(time.RFC3339Nano, page.After.Value)
			if err != nil {
				return "", nil, err
			}
			sql += " AND ((occurred_at, " + idColumn + ") < ($1, $2" + idCast + ") OR occurred_at IS NULL)"
			args = append(args, at, page.After.ID)
		}
	}
	sql += fmt.Sprintf(" ORDER BY occurred_at DESC NULLS LAST, %s DESC LIMIT $%d", idColumn, len(args)+1)
	return sql, append(args, page.Limit+1), nil
}
