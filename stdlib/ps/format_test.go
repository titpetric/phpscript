package ps_test

import (
	"context"
	"strings"
	"testing"
)

const testPassword = "hunter2hunter2"

var testHashes = map[string]string{
	"bcrypt":   "$2y$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEbQGW",
	"argon2id": "$argon2id$v=19$m=8,t=1,p=1$cy9CN0dXU2gvYnVVemZmRw$bJcfAH11Sej7T96VdH4lBTbzdCH4FhajmuGb8ZYGRh0",
	"argon2i":  "$argon2i$v=19$m=8,t=1,p=1$d0ZBSS9jeXNtWk9pTnpPUg$Y0SmMSfibxyy3Zgf6r/qRA6/5I9TS5Uua0L8FcKDig0",
	"apr1":     "$apr1$Zx1kLm9q$BwLItAYS8lPw/bCsIXHax1",
	"sha":      "{SHA}/IxesZSAbjGiE/BzEx5zsAEqD7U=",
}

var unreadableHashes = map[string]string{
	"plain text":          "hunter2hunter2",
	"empty":               "",
	"crypt des":           "abFjERrjIDnVE",
	"php md5 crypt":       "$1$abcdefgh$W3/Qmrm9IyJrlaEZhHu/p.",
	"truncated bcrypt":    "$2y$04$j1zOEFHUWgLb8D1SytMeoe",
	"bcrypt no revision":  "$2$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEbQGW",
	"bcrypt bad revision": "$2c$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEbQGW",
	"bcrypt bad base64":   "$2y$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEb!!!",
	"argon2 no version":   "$argon2id$m=8,t=1,p=1$cy9CN0dXU2gvYnVVemZmRw$bJcfAH11Sej7T96VdH4lBTbzdCH4FhajmuGb8ZYGRh0",
	"sha not base64":      "{SHA}not base64 at all",
	"sha wrong width":     "{SHA}YWJj",
}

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
		for _, stored := range []string{"{SHA}", "{SHA}YWJj", "{SHA}not base64"} {
			if err := refuseFile(t, "admin:"+stored); err == nil {
				t.Errorf("NewPasswordFile accepted %q", stored)
			}
		}
	})
}
