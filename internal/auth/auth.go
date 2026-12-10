// Package auth holds the dashboard's secrets: passphrase hashes and session tokens. It's pure (no
// storage): the app stores what these functions return.
//
// A passphrase is kept as one string, "pbkdf2-sha256$<iterations>$<salt>$<hash>" (salt and hash in
// unpadded base64), so the work factor can grow later without breaking older hashes. A session
// token is 32 random bytes the browser keeps in a cookie; only its SHA-256 is stored.
package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// MinLength is the shortest passphrase accepted, in characters.
const MinLength = 8

// Iterations is the PBKDF2 work factor for new hashes. Tests lower it.
var Iterations = 600_000

const scheme = "pbkdf2-sha256"

var b64 = base64.RawStdEncoding

// CheckLength reports a passphrase that's too short or long, as a sentence for the person.
func CheckLength(pass string) string {
	n := utf8.RuneCountInString(pass)
	switch {
	case n < MinLength:
		return fmt.Sprintf("use at least %d characters", MinLength)
	case n > 200:
		return "use at most 200 characters"
	}
	return ""
}

// Hash makes the stored form of a passphrase.
func Hash(pass string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, pass, salt, Iterations, 32)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s$%d$%s$%s", scheme, Iterations, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// Check reports whether pass matches a hash made by Hash. A malformed hash matches nothing.
func Check(stored, pass string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != scheme {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter < 1 || iter > 10_000_000 {
		return false
	}
	salt, err1 := b64.DecodeString(parts[2])
	want, err2 := b64.DecodeString(parts[3])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, pass, salt, iter, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

// NewToken makes a session token for the browser and the hash to store for it.
func NewToken() (token, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, TokenHash(token), nil
}

// TokenHash is what's stored for a token.
func TokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
