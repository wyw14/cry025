package domain

import "strings"

func IdempotencyScope(enterpriseID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
