package apitokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

// Prefix marks a CronCompose personal access token. Distinct from ccdep_ deploy
// tokens so middleware can tell them apart without a database lookup.
const Prefix = "ccpat_"

// displayPrefixLen is how much of the token the UI shows to tell tokens apart.
const displayPrefixLen = len(Prefix) + 6

// generate returns a new plaintext token with 32 bytes of entropy.
func generate() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return Prefix + base64.RawURLEncoding.EncodeToString(buf), nil
}

// hash is what the database stores. Tokens are high-entropy, so a fast hash is fine.
func hash(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

// displayPrefix is the non-secret head of a token, e.g. "ccpat_Ab12Cd".
func displayPrefix(plaintext string) string {
	if len(plaintext) < displayPrefixLen {
		return plaintext
	}
	return plaintext[:displayPrefixLen]
}

// IsPAT reports whether a bearer value looks like a personal access token.
func IsPAT(raw string) bool { return strings.HasPrefix(raw, Prefix) }
