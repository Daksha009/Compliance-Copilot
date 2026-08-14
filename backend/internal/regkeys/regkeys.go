// Package regkeys computes stable identity and content fingerprints for regulations.
// Used by the scraper, DB layer, and migrations — kept separate to avoid import cycles.
package regkeys

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// StableKey identifies one logical circular (regulator + canonical URL).
func StableKey(source, url string) string {
	h := sha256.Sum256([]byte(source + "|" + url))
	return hex.EncodeToString(h[:])
}

// ContentHash changes when title or excerpt text changes materially.
func ContentHash(title, excerpt string) string {
	h := sha256.Sum256([]byte(strings.TrimSpace(title) + "\n" + strings.TrimSpace(excerpt)))
	return hex.EncodeToString(h[:])
}

// SourceHash is the legacy row fingerprint (includes title) — still unique per DB row version.
func SourceHash(source, url, title string) string {
	h := sha256.Sum256([]byte(source + "|" + url + "|" + title))
	return hex.EncodeToString(h[:])
}
