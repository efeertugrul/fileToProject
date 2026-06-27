package auth

import "strings"

type APIKeyAuth struct {
	keys map[string]struct{}
}

func NewAPIKeyAuth(keys []string) *APIKeyAuth {
	keySet := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		trimmed := strings.TrimSpace(key)
		if trimmed != "" {
			keySet[trimmed] = struct{}{}
		}
	}
	return &APIKeyAuth{keys: keySet}
}

func (a *APIKeyAuth) Enabled() bool {
	return len(a.keys) > 0
}

func (a *APIKeyAuth) IsAllowed(key string) bool {
	if !a.Enabled() {
		return true
	}
	_, ok := a.keys[strings.TrimSpace(key)]
	return ok
}
