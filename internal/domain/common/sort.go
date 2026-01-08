package common

import (
	"strings"
)

// BuildOrderClause builds a safe ORDER BY clause from a sort string.
// Example input: "name|asc,created_at|desc"
func BuildOrderClause(
	sort *string,
	allowedFields map[string]string,
	defaultOrder string,
) string {

	if sort == nil {
		return defaultOrder
	}

	raw := strings.TrimSpace(*sort)
	if raw == "" {
		return defaultOrder
	}

	parts := strings.Split(raw, ",")
	orders := make([]string, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		fd := strings.Split(part, "|")
		if len(fd) != 2 {
			continue
		}

		field := strings.TrimSpace(fd[0])
		dir := strings.ToLower(strings.TrimSpace(fd[1]))

		dbField, ok := allowedFields[field]
		if !ok {
			continue
		}

		if dir != "asc" && dir != "desc" {
			continue
		}

		orders = append(orders, dbField+" "+dir)
	}

	if len(orders) == 0 {
		return defaultOrder
	}

	return strings.Join(orders, ", ")
}
