package auth_test

import (
	"context"
	"strings"
	"testing"
)

// The stored values every test in this package authenticates against, all for
// the password below. Each comes from the tool that owns its format; a row that
// stops verifying is a compatibility break, not a test to update:
//
//	php -r 'echo password_hash("hunter2hunter2", PASSWORD_BCRYPT, ["cost" => 4]);'
//	php -r 'echo password_hash("hunter2hunter2", PASSWORD_ARGON2ID, ["memory_cost" => 8, "time_cost" => 1, "threads" => 1]);'
//	php -r 'echo "{SHA}" . base64_encode(sha1("hunter2hunter2", true));'
//	openssl passwd -apr1 -salt Zx1kLm9q hunter2hunter2
//
// The work factors are the lowest each format accepts: the test covers
// dispatch, not derivation. A file in production holds
// bcrypt at a cost docs/reference/extensions/hashing.md prices.
const testPassword = "hunter2hunter2"

var testHashes = map[string]string{
	"bcrypt":   "$2y$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEbQGW",
	"argon2id": "$argon2id$v=19$m=8,t=1,p=1$cy9CN0dXU2gvYnVVemZmRw$bJcfAH11Sej7T96VdH4lBTbzdCH4FhajmuGb8ZYGRh0",
	"argon2i":  "$argon2i$v=19$m=8,t=1,p=1$d0ZBSS9jeXNtWk9pTnpPUg$Y0SmMSfibxyy3Zgf6r/qRA6/5I9TS5Uua0L8FcKDig0",
	"apr1":     "$apr1$Zx1kLm9q$BwLItAYS8lPw/bCsIXHax1",
	"sha":      "{SHA}/IxesZSAbjGiE/BzEx5zsAEqD7U=",
}

// unreadableHashes are the values a line may not hold. Four of them are real
// formats this build will not read. The rest model a damaged file. They share
// one list because one refusal covers both; a plain-text password is not
// distinguishable from a truncated hash.
var unreadableHashes = map[string]string{
	"plain text":       "hunter2hunter2",
	"empty":            "",
	"crypt des":        "abFjERrjIDnVE",
	"php md5 crypt":    "$1$abcdefgh$W3/Qmrm9IyJrlaEZhHu/p.",
	"truncated bcrypt": "$2y$04$j1zOEFHUWgLb8D1SytMeoe",
	// The 1997 spelling with no minor revision, then a revision php's crypt
	// never wrote. php -r answers bool(false) for both through
	// password_verify and a line holding either would verify nowhere.
	"bcrypt no revision":  "$2$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEbQGW",
	"bcrypt bad revision": "$2c$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEbQGW",
	"bcrypt bad base64":   "$2y$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEb!!!",
	"argon2 no version":   "$argon2id$m=8,t=1,p=1$cy9CN0dXU2gvYnVVemZmRw$bJcfAH11Sej7T96VdH4lBTbzdCH4FhajmuGb8ZYGRh0",
	"sha not base64":      "{SHA}not base64 at all",
	"sha wrong width":     "{SHA}YWJj",
}

// TestPasswordFormats covers the accepted formats and the values a file may not
// hold, through the exported store: the parse accepts a readable line and the
// refusal names the remedy.
func TestPasswordFormats(t *testing.T) {
	t.Run("accepted", func(t *testing.T) {
		t.Parallel()
		for name, stored := range testHashes {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				store := writeFile(t, "admin:"+stored)
				user, err := store.Authenticate(context.Background(), "admin", testPassword)
				if err != nil || user == nil {
					t.Fatalf("Authenticate(%q, %q) = %v, %v, want the user", "admin", testPassword, user, err)
				}
				if user, _ := store.Authenticate(context.Background(), "admin", "wrong password"); user != nil {
					t.Errorf("Authenticate accepted a wrong password against %q", stored)
				}
			})
		}
	})

	t.Run("unreadable", func(t *testing.T) {
		t.Parallel()
		for name, stored := range unreadableHashes {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				if err := refuseFile(t, "admin:"+stored); err == nil {
					t.Errorf("NewPasswordFile accepted the unreadable value %q", stored)
				}
			})
		}
	})

	t.Run("remedy", func(t *testing.T) {
		t.Parallel()
		for _, test := range []struct {
			stored string
			want   string
		}{
			{stored: "$1$abcdefgh$W3/Qmrm9IyJrlaEZhHu/p.", want: "md5-crypt is php's $1$"},
			{stored: "", want: "no password hash"},
			{stored: "hunter2hunter2", want: "unreadable password hash"},
		} {
			if err := refuseFile(t, "admin:"+test.stored); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("refusal(%q) = %v, want a message carrying %q", test.stored, err, test.want)
			}
		}
	})

	t.Run("sha", func(t *testing.T) {
		t.Parallel()
		store := writeFile(t, "admin:"+testHashes["sha"])
		if user, err := store.Authenticate(context.Background(), "admin", testPassword); err != nil || user == nil {
			t.Errorf("a valid {SHA} line did not authenticate: %v, %v", user, err)
		}
		// The prefix alone is not the format: a line nothing can verify would
		// otherwise claim it and then refuse every password.
		for _, stored := range []string{"{SHA}", "{SHA}YWJj", "{SHA}not base64"} {
			if err := refuseFile(t, "admin:"+stored); err == nil {
				t.Errorf("NewPasswordFile accepted %q", stored)
			}
		}
	})
}
