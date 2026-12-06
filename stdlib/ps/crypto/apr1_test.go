package crypto_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/ps/crypto"
)

// apr1Vectors are openssl's output, the reference for this derivation because
// php writes no such hash: `crypt()` answers "*0" for an `$apr1$` setting.
// Each row comes from
//
//	openssl passwd -apr1 -salt <salt> <password>
//
// so a change here that still passes is a change openssl disagrees with.
var apr1Vectors = []struct {
	name     string
	password string
	stored   string
}{
	{"eight character salt", "hunter2hunter2", "$apr1$Zx1kLm9q$BwLItAYS8lPw/bCsIXHax1"},
	{"a password with a space", "correct horse", "$apr1$abcdefgh$sIQmFnT1CuEXAsyjuXjUX/"},
	// One character of each: the password length drives the bit loop, and a
	// length of 1 takes the zero-byte branch on its only pass.
	{"one character of each", "a", "$apr1$1$Yegk67yDYwZqJvbovPjB10"},
	{"salt openssl generated", "no salt given", "$apr1$oXYNWLEc$uJxNHFrDLcme960LYN0.C0"},
	{"the empty password", "", "$apr1$abcdefgh$L.PT565ESX4Tp2bqNs7Ie."},
}

// TestAPR1 covers the derivation's vectors and the values that are not its
// format. A value the shape test refuses costs no derivation.
func TestAPR1(t *testing.T) {
	t.Run("vectors", func(t *testing.T) {
		t.Parallel()
		for _, tc := range apr1Vectors {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				if !pkg.APR1Verify(tc.password, tc.stored) {
					t.Errorf("APR1Verify(%q, %q) = false, want true", tc.password, tc.stored)
				}
				if pkg.APR1Verify(tc.password+"x", tc.stored) {
					t.Errorf("APR1Verify accepted %q against the hash of %q", tc.password+"x", tc.password)
				}
			})
		}
	})

	t.Run("refusals", func(t *testing.T) {
		t.Parallel()
		for _, stored := range []string{
			"",
			"plaintext",
			"$apr1$",
			"$apr1$abcdefgh",  // no tag
			"$apr1$abcdefgh$", // empty tag
			"$apr1$toolongasalt$sIQmFnT1CuEXAsyjuXjUX/",        // salt over eight characters
			"$1$abcdefgh$XD5rCJDbNIrOSbHkWEWmy.",               // md5-crypt, not apache's
			"$2y$10$Wq8K7fFvTfGZ6Qf0i3bHhuDG0VH1v8sKoKZBHP7X9", // bcrypt
		} {
			t.Run(stored, func(t *testing.T) {
				t.Parallel()

				if pkg.IsAPR1(stored) {
					t.Errorf("IsAPR1(%q) = true, want false", stored)
				}
				if pkg.APR1Verify("hunter2hunter2", stored) {
					t.Errorf("APR1Verify accepted %q", stored)
				}
			})
		}
	})
}

// BenchmarkAPR1Verify is the cost of one guess against this format, which is
// the argument docs/security.md makes for `htpasswd -B`. The bcrypt and argon2
// rows of docs/reference/extensions/hashing.md are the comparison.
func BenchmarkAPR1Verify(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if !pkg.APR1Verify("hunter2hunter2", "$apr1$Zx1kLm9q$BwLItAYS8lPw/bCsIXHax1") {
			b.Fatal("verify failed")
		}
	}
}
