// Package redact removes API keys, app secrets and presigned URL signatures
// from text that may end up in a terminal or a CI log.
package redact

import (
	"net/url"
	"regexp"
	"strings"
	"sync"
)

// Placeholder replaces every removed value.
const Placeholder = "[hidden]"

// minSecretLength keeps short values from blanking unrelated text.
// PatchKit API keys and app secrets are much longer.
const minSecretLength = 8

var (
	mu      sync.RWMutex
	secrets = map[string]struct{}{}
)

// patterns match secrets by position, so they also cover unregistered values.
// The first group is kept, the rest is replaced.
var patterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)([?&]|\\u0026)((?:api_key|token|signature|policy|key-pair-id|x-amz-(?:signature|credential|security-token))=)[^&\s"\\]+`),
	regexp.MustCompile(`(/\d+/apps/)()[^/?\s"\\)]+`),
	regexp.MustCompile(`("(?:[a-z_]*secret|api_key|key)"\s*:\s*")()[^"]+`),
}

// Register marks values that must never be printed.
func Register(values ...string) {
	mu.Lock()
	defer mu.Unlock()
	for _, v := range values {
		if len(v) < minSecretLength {
			continue
		}
		secrets[v] = struct{}{}
		secrets[url.QueryEscape(v)] = struct{}{}
	}
}

// String returns s with all known secrets replaced by Placeholder.
func String(s string) string {
	for _, p := range patterns {
		s = p.ReplaceAllString(s, "${1}${2}"+Placeholder)
	}

	mu.RLock()
	defer mu.RUnlock()
	for secret := range secrets {
		s = strings.ReplaceAll(s, secret, Placeholder)
	}
	return s
}
