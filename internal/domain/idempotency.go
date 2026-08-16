package domain

import "strings"

func IdempotencyScope(enterpriseID, actorID, operation, key string) string {
	parts := []string{enterpriseID, actorID, operation, key}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ":")
}
