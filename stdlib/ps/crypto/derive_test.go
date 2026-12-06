package crypto_test

import (
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/ps/crypto"
)

// TestDerive covers both derivations through the entry point
// password_hash() uses: a bcrypt hash holds php's revision marker plus the
// cost it derives at; an argon2 hash holds the PHC string form. Each
// derivation verifies.
func TestDerive(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		algo   any
		opts   map[string]any
		prefix string
	}{
		{"bcrypt", "2y", map[string]any{"cost": int64(4)}, "$2y$04$"},
		{"argon2id", "argon2id", map[string]any{"memory_cost": int64(8), "time_cost": int64(1), "threads": int64(1)}, "$argon2id$v=19$"},
		{"argon2i", "argon2i", map[string]any{"memory_cost": int64(8), "time_cost": int64(1), "threads": int64(1)}, "$argon2i$v=19$"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hash := hashPassword(t, "correct horse", tc.algo, tc.opts)
			if !strings.HasPrefix(hash, tc.prefix) {
				t.Errorf("password_hash() = %q, want a hash starting %q", hash, tc.prefix)
			}
			if !pkg.PasswordVerify("correct horse", hash) {
				t.Error("the hash it wrote does not verify")
			}
			if pkg.PasswordVerify("wrong horse", hash) {
				t.Error("a different password verified against it")
			}
		})
	}
}

// phpBcryptHash is php's own derivation of "hunter2hunter2" at cost 4, the
// vector the auth fixtures also hold:
//
//	php -r 'echo password_hash("hunter2hunter2", PASSWORD_BCRYPT, ["cost" => 4]);'
const phpBcryptHash = "$2y$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEbQGW"

// TestBcryptVerify covers the bcrypt half on a hash written at php's revision
// marker and the cost read back off it.
func TestBcryptVerify(t *testing.T) {
	t.Parallel()
	hash := hashPassword(t, "hunter2", "2y", map[string]any{"cost": int64(4)})
	if !strings.HasPrefix(hash, "$2y$") {
		t.Fatalf("password_hash() = %q, want php's marker", hash)
	}

	if !pkg.PasswordVerify("hunter2", hash) {
		t.Error("PasswordVerify() = false on the password the hash was written from")
	}
	if pkg.PasswordVerify("hunter3", hash) {
		t.Error("PasswordVerify() = true on a different password")
	}

	if cost := hash[4:6]; cost != "04" {
		t.Errorf("recorded cost = %q, want 04", cost)
	}
	if pkg.IsPasswordHash("not-a-bcrypt-hash") {
		t.Error("IsPasswordHash read a string that is not a hash")
	}
}

// TestBcryptVerifyPinsTheRevision covers the dispatch answering what php
// answers across the revision markers, on one php-written body. php reads
// $2a$, $2b$, $2x$ and $2y$; its crypt answers the failure string "*0" for
// the 1997 "$2$" spelling, which has no minor revision, and for a marker php
// never wrote. password_verify answers false for both:
//
//	php -r 'var_dump(password_verify("hunter2hunter2", "$2$04$j1zOEF..."));'  // bool(false)
//	php -r 'var_dump(password_verify("hunter2hunter2", "$2c$04$j1zOEF..."));' // bool(false)
//
// x/crypto parses both spellings and verifies the body. The refusal comes from
// the dispatch, not from the library.
func TestBcryptVerifyPinsTheRevision(t *testing.T) {
	t.Parallel()
	body := strings.TrimPrefix(phpBcryptHash, "$2y")

	for _, rev := range []string{"$2a", "$2b", "$2x", "$2y"} {
		if !pkg.PasswordVerify("hunter2hunter2", rev+body) {
			t.Errorf("PasswordVerify refused the %s$ revision php reads", rev)
		}
	}

	for _, hash := range []string{"$2" + body, "$2c" + body} {
		if pkg.PasswordVerify("hunter2hunter2", hash) {
			t.Errorf("PasswordVerify(%q) = true, where php answers false", hash)
		}
		if pkg.IsPasswordHash(hash) {
			t.Errorf("IsPasswordHash(%q) read parameters off a hash php reports as unknown", hash)
		}
	}
}
