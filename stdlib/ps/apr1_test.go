package ps_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

var apr1Vectors = []struct {
	name     string
	password string
	stored   string
}{
	{"eight character salt", "hunter2hunter2", "$apr1$Zx1kLm9q$BwLItAYS8lPw/bCsIXHax1"},
	{"a password with a space", "correct horse", "$apr1$abcdefgh$sIQmFnT1CuEXAsyjuXjUX/"},
	{"one character of each", "a", "$apr1$1$Yegk67yDYwZqJvbovPjB10"},
	{"salt openssl generated", "no salt given", "$apr1$oXYNWLEc$uJxNHFrDLcme960LYN0.C0"},
	{"the empty password", "", "$apr1$abcdefgh$L.PT565ESX4Tp2bqNs7Ie."},
}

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
			"$apr1$abcdefgh",
			"$apr1$abcdefgh$",
			"$apr1$toolongasalt$sIQmFnT1CuEXAsyjuXjUX/",
			"$1$abcdefgh$XD5rCJDbNIrOSbHkWEWmy.",
			"$2y$10$Wq8K7fFvTfGZ6Qf0i3bHhuDG0VH1v8sKoKZBHP7X9",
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

func BenchmarkAPR1Verify(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if !pkg.APR1Verify("hunter2hunter2", "$apr1$Zx1kLm9q$BwLItAYS8lPw/bCsIXHax1") {
			b.Fatal("verify failed")
		}
	}
}
