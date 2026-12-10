package auth

import (
	"strings"
	"testing"
)

func init() { Iterations = 1000 }

func TestHashAndCheck(t *testing.T) {
	h, err := Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "pbkdf2-sha256$1000$") {
		t.Fatalf("hash = %q", h)
	}
	if !Check(h, "correct horse") {
		t.Error("the right passphrase doesn't match")
	}
	for _, wrong := range []string{"", "correct horse ", "Correct horse"} {
		if Check(h, wrong) {
			t.Errorf("%q matches", wrong)
		}
	}
	h2, _ := Hash("correct horse")
	if h == h2 {
		t.Error("two hashes of one passphrase are the same (no salt?)")
	}
	// A hash made with another work factor still checks.
	Iterations = 2000
	h3, _ := Hash("battery staple")
	Iterations = 1000
	if !Check(h3, "battery staple") {
		t.Error("a hash with other iterations doesn't check")
	}
}

func TestCheckRejectsMalformedHashes(t *testing.T) {
	for _, bad := range []string{"", "plain", "pbkdf2-sha256$x$a$b", "md5$1000$AAAA$AAAA", "pbkdf2-sha256$1000$!!$AAAA",
		"pbkdf2-sha256$0$AAAA$AAAA", "pbkdf2-sha256$1000$AAAA$"} {
		if Check(bad, "anything") {
			t.Errorf("%q matched", bad)
		}
	}
}

func TestTokens(t *testing.T) {
	tok, hash, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(tok) < 40 || TokenHash(tok) != hash || len(hash) != 64 {
		t.Fatalf("token %q hash %q", tok, hash)
	}
	tok2, _, _ := NewToken()
	if tok == tok2 {
		t.Error("two tokens are the same")
	}
}

func TestCheckLength(t *testing.T) {
	if CheckLength("short") == "" || CheckLength("long enough") != "" || CheckLength("ünïcödé") == "" {
		t.Error("length checks are off")
	}
}
