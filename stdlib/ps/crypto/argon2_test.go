package crypto_test

import (
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/ps/crypto"
)

// TestArgon2 covers the interop check the whole encoding exists for, the
// variant each stored tag names, a round trip through password_hash, a fresh
// salt, and every way a stored string can fail to be a hash this build reads.
func TestArgon2(t *testing.T) {
	t.Run("php vectors", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			password string
			hash     string
		}{
			{
				"correct horse battery staple",
				"$argon2id$v=19$m=19456,t=2,p=1$LmJSU2xoQUNSa1p1OVpKWA$7kRchyC7pQ9sCXYoi2xZuRCW6Uax/WYiYbabL3xf7fo",
			},
			{
				"pw",
				"$argon2id$v=19$m=1025,t=1,p=3$OWd2TDdiMUxBMk9tV2syNw$vqfB4dlZHnNFOkkJZknpBDTwUei2hL8bSMY08Prw+3M",
			},
			{
				"pw",
				"$argon2id$v=19$m=8,t=1,p=1$TXFMaVh2TXU5M1E4eEZkbg$c4nH+aOkmzeXQJE1Z4NUzzsLqpodHh53o8HrGJxlvCE",
			},
			{
				"pw",
				"$argon2i$v=19$m=256,t=1,p=1$cS9QSzJUc0FEdG9GMHA2Wg$DqXqGB6ym/9L5u2JTWBA/tIjewj0KUPJOnJgpw5WdK4",
			},
			{
				"pw",
				"$argon2id$v=19$m=256,t=3,p=2$d3ZTWk9yMk16Y0t4SkgvYQ$f+VzAc7Ya5B04A2ZJWeJCPJ5jkZZFRaUTXxR982VaN8",
			},
		}

		for _, tc := range cases {
			if !pkg.PasswordVerify(tc.password, tc.hash) {
				t.Errorf("PasswordVerify(%q, %q) = false", tc.password, tc.hash)
			}
			if pkg.PasswordVerify(tc.password+"x", tc.hash) {
				t.Errorf("PasswordVerify accepted a wrong password for %q", tc.hash)
			}
		}
	})

	t.Run("variants differ", func(t *testing.T) {
		t.Parallel()
		const i = "$argon2i$v=19$m=256,t=1,p=1$cS9QSzJUc0FEdG9GMHA2Wg$DqXqGB6ym/9L5u2JTWBA/tIjewj0KUPJOnJgpw5WdK4"
		id := strings.Replace(i, "$argon2i$", "$argon2id$", 1)
		if pkg.PasswordVerify("pw", id) {
			t.Error("an argon2i tag verified as argon2id")
		}
	})

	t.Run("round trip", func(t *testing.T) {
		t.Parallel()
		hash := hashPassword(t, "pw", "argon2id", map[string]any{
			"memory_cost": int64(256),
			"time_cost":   int64(1),
			"threads":     int64(1),
		})
		if !strings.HasPrefix(hash, "$argon2id$v=19$m=256,t=1,p=1$") {
			t.Errorf("password_hash wrote %q", hash)
		}
		if !pkg.IsPasswordHash(hash) {
			t.Errorf("IsPasswordHash(%q) = false", hash)
		}
		if !pkg.PasswordVerify("pw", hash) {
			t.Errorf("own hash %q did not verify", hash)
		}
	})

	t.Run("salt is fresh", func(t *testing.T) {
		t.Parallel()
		p := map[string]any{"memory_cost": int64(256), "time_cost": int64(1), "threads": int64(1)}
		first := hashPassword(t, "pw", "argon2id", p)
		second := hashPassword(t, "pw", "argon2id", p)
		if first == second {
			t.Errorf("two hashes of one password are equal: %q", first)
		}
	})

	t.Run("decode rejects", func(t *testing.T) {
		t.Parallel()
		const good = "$argon2id$v=19$m=256,t=1,p=1$cS9QSzJUc0FEdG9GMHA2Wg$DqXqGB6ym/9L5u2JTWBA/tIjewj0KUPJOnJgpw5WdK4"

		cases := map[string]string{
			"empty":                  "",
			"no leading dollar":      strings.TrimPrefix(good, "$"),
			"unknown variant":        strings.Replace(good, "argon2id", "argon2x", 1),
			"argon2 1.0":             strings.Replace(good, "$v=19", "", 1),
			"future version":         strings.Replace(good, "v=19", "v=20", 1),
			"unknown parameter":      strings.Replace(good, "m=256", "k=256", 1),
			"parameter no value":     strings.Replace(good, "m=256", "m", 1),
			"parameter not a number": strings.Replace(good, "m=256", "m=lots", 1),
			"lanes above uint8":      strings.Replace(good, "p=1", "p=256", 1),
			"memory below a lane":    strings.Replace(good, "m=256", "m=4", 1),
			"zero passes":            strings.Replace(good, "t=1", "t=0", 1),
			"salt not base64":        strings.Replace(good, "cS9QSzJUc0FEdG9GMHA2Wg", "not base64!", 1),
			"empty tag":              strings.Replace(good, "DqXqGB6ym/9L5u2JTWBA/tIjewj0KUPJOnJgpw5WdK4", "", 1),
		}

		for name, hash := range cases {
			if pkg.PasswordVerify("pw", hash) {
				t.Errorf("%s: PasswordVerify(%q) = true", name, hash)
			}
		}
		if !pkg.IsPasswordHash(good) {
			t.Errorf("IsPasswordHash of the control = false")
		}
	})
}
