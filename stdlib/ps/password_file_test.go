package ps_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	crypto "github.com/titpetric/phpscript/stdlib/ps"
	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

func writeFile(t *testing.T, lines ...string) *pkg.PasswordFile {
	t.Helper()

	path := filepath.Join(t.TempDir(), ".htpasswd")
	body := ""
	if len(lines) > 0 {
		body = strings.Join(lines, "\n") + "\n"
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := pkg.NewPasswordFile(path)
	if err != nil {
		t.Fatalf("pkg.NewPasswordFile(%q) = %v", path, err)
	}
	return store
}

func refuseFile(t *testing.T, lines ...string) error {
	t.Helper()

	path := filepath.Join(t.TempDir(), ".htpasswd")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := pkg.NewPasswordFile(path)
	if err == nil {
		t.Fatalf("pkg.NewPasswordFile(%v) = %+v, want a refusal", lines, store)
	}
	return err
}

func TestPasswordFileAuthenticate(t *testing.T) {
	t.Parallel()

	for format, stored := range testHashes {
		t.Run(format, func(t *testing.T) {
			t.Parallel()

			store := writeFile(t, "admin:"+stored)
			user, err := store.Authenticate(context.Background(), "admin", testPassword)
			if err != nil {
				t.Fatalf("Authenticate() = %v", err)
			}
			if user == nil {
				t.Fatalf("Authenticate(%q, %q) refused the right password", "admin", testPassword)
			}
			if user.String() != "admin" {
				t.Errorf("String() = %q, want the username", user.String())
			}
			if want := crypto.ULIDFrom("admin"); user.GetID() != want {
				t.Errorf("GetID() = %q, want %q", user.GetID(), want)
			}
		})
	}
}

func TestPasswordFileRefusesACredential(t *testing.T) {
	t.Parallel()

	store := writeFile(t, "admin:"+testHashes["bcrypt"])
	for _, test := range []struct{ name, key, secret string }{
		{"the wrong password", "admin", "hunter3hunter3"},
		{"an empty password", "admin", ""},
		{"a user that is not in the file", "nobody", testPassword},
		{"the username in another case", "Admin", testPassword},
		{"an empty username", "", testPassword},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			user, err := store.Authenticate(context.Background(), test.key, test.secret)
			if err != nil {
				t.Fatalf("Authenticate() = %v, want no error for a refusal", err)
			}
			if user != nil {
				t.Errorf("Authenticate(%q, %q) = %v, want no user", test.key, test.secret, user)
			}
		})
	}
}

func TestPasswordFileRefusesTheFile(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		lines []string
		want  string
	}{
		{
			name:  "a line with no separator",
			lines: []string{"admin"},
			want:  "line 1: no username:hash separator",
		},
		{
			name:  "a username that is not lowercase",
			lines: []string{"admin:" + testHashes["bcrypt"], "Reader:" + testHashes["bcrypt"]},
			want:  "line 2: username \"Reader\" is not lowercase",
		},
		{
			name:  "the same username twice",
			lines: []string{"admin:" + testHashes["bcrypt"], "admin:" + testHashes["apr1"]},
			want:  "line 2: \"admin\" is already in this file",
		},
		{
			name:  "an empty username",
			lines: []string{":" + testHashes["bcrypt"]},
			want:  "line 1: empty username",
		},
		{
			name:  "a plain text password",
			lines: []string{"admin:hunter2hunter2"},
			want:  "unreadable password hash",
		},
		{
			name:  "a utf-8 byte order mark ahead of the first username",
			lines: []string{"\ufeffadmin:" + testHashes["bcrypt"]},
			want:  "line 1: a utf-8 byte order mark",
		},
		{
			name:  "no hash at all",
			lines: []string{"admin:"},
			want:  "no password hash",
		},
		{
			name:  "php's md5-crypt in place of apache's",
			lines: []string{"admin:$1$abcdefgh$W3/Qmrm9IyJrlaEZhHu/p."},
			want:  "md5-crypt is php's $1$",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if err := refuseFile(t, test.lines...); !strings.Contains(err.Error(), test.want) {
				t.Errorf("refusal = %v, want a message carrying %q", err, test.want)
			}
		})
	}
}

func TestPasswordFileReadsAroundNothing(t *testing.T) {
	t.Parallel()

	store := writeFile(t,
		"# the operator's note",
		"",
		"   ",
		"  admin:"+testHashes["bcrypt"]+"  ",
		"#reader:"+testHashes["apr1"],
	)

	users, err := store.Users(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 || users[0].String() != "admin" {
		t.Fatalf("Users() = %v, want admin alone", users)
	}
	user, err := store.Authenticate(context.Background(), "admin", testPassword)
	if err != nil || user == nil {
		t.Fatalf("Authenticate() = %v, %v", user, err)
	}
}

func TestPasswordFileUsers(t *testing.T) {
	t.Parallel()

	store := writeFile(t,
		"reader:"+testHashes["apr1"],
		"admin:"+testHashes["bcrypt"],
		"zoe:"+testHashes["sha"],
	)

	users, err := store.Users(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 3 {
		t.Fatalf("Users() = %v, want three", users)
	}
	for i, want := range []string{"admin", "reader", "zoe"} {
		if users[i].String() != want {
			t.Errorf("Users()[%d] = %q, want %q", i, users[i].String(), want)
		}
		if users[i].GetID() != crypto.ULIDFrom(want) {
			t.Errorf("Users()[%d].GetID() = %q, want the id computed from %q", i, users[i].GetID(), want)
		}
	}
}

func TestPasswordFileExists(t *testing.T) {
	t.Parallel()

	store := writeFile(t, "admin:"+testHashes["bcrypt"])
	exists, err := store.Exists()
	if err != nil || !exists {
		t.Errorf("Exists() = %v, %v, want true", exists, err)
	}

	dir := t.TempDir()
	absent, err := pkg.NewPasswordFile(filepath.Join(dir, "nothing-here"))
	if err != nil {
		t.Fatalf("pkg.NewPasswordFile() on a missing file = %v, want a store", err)
	}
	exists, err = absent.Exists()
	if err != nil || exists {
		t.Errorf("Exists() = %v, %v, want false and no error", exists, err)
	}

	if _, err := absent.Authenticate(context.Background(), "admin", testPassword); err == nil {
		t.Error("Authenticate() against a missing file = nil, want an error naming the file")
	}
	users, err := absent.Users(context.Background())
	if err != nil || len(users) != 0 {
		t.Errorf("Users() = %v, %v, want none and no error", users, err)
	}

	if store, err := pkg.NewPasswordFile(dir); err == nil {
		t.Errorf("pkg.NewPasswordFile(%q) = %+v, want a refusal", dir, store)
	}
}

func TestPasswordFileExistsNeedsAnAccount(t *testing.T) {
	t.Parallel()

	for name, store := range map[string]*pkg.PasswordFile{
		"comments alone": writeFile(t, "# the operator's note", "", "# another note"),
		"an empty file":  writeFile(t),
	} {
		exists, err := store.Exists()
		if err != nil {
			t.Fatalf("%s: Exists() = %v", name, err)
		}
		if exists {
			t.Errorf("%s: Exists() = true, want false for a file holding no accounts", name)
		}

		users, err := store.Users(context.Background())
		if err != nil || len(users) != 0 {
			t.Errorf("%s: Users() = %v, %v, want none and no error", name, users, err)
		}
	}
}

func TestPasswordFileExistsOnADirectory(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), ".htpasswd")
	if err := os.WriteFile(path, []byte("admin:"+testHashes["bcrypt"]+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := pkg.NewPasswordFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}

	exists, err := store.Exists()
	if err == nil {
		t.Error("Exists() on a directory = nil, want an error")
	}
	if exists {
		t.Error("Exists() on a directory = true")
	}
}

func TestPasswordFileEmptyPath(t *testing.T) {
	t.Parallel()

	if store, err := pkg.NewPasswordFile(""); err == nil {
		t.Errorf("pkg.NewPasswordFile(\"\") = %+v, want an error", store)
	}
}

func TestNewPasswordFileRoot(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, pkg.DefaultPasswordFile), []byte("admin:"+testHashes["bcrypt"]+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	store, err := pkg.NewPasswordFileRoot(rt, root)
	if err != nil {
		t.Fatalf("pkg.NewPasswordFileRoot(%q) = %v", root, err)
	}
	if exists, err := store.Exists(); err != nil || !exists {
		t.Fatalf("Exists() = %v, %v, want the default file", exists, err)
	}
	user, err := store.Authenticate(context.Background(), "admin", testPassword)
	if err != nil || user == nil {
		t.Fatalf("Authenticate() = %v, %v", user, err)
	}

	named, err := pkg.NewPasswordFileRoot(rt, root, "config/users")
	if err != nil {
		t.Fatalf("NewPasswordFileRoot with a named path = %v", err)
	}
	if exists, err := named.Exists(); err != nil || exists {
		t.Errorf("Exists() = %v, %v, want false for a path with no file", exists, err)
	}
}

func TestDefaultPasswordFileRoot(t *testing.T) {
	t.Parallel()

	rt := testutil.Runtime(t, io.Discard, runner.Options{})

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, pkg.DefaultPasswordFile), []byte("admin:"+testHashes["bcrypt"]+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := pkg.DefaultPasswordFileRoot(rt, root)
	if err != nil {
		t.Fatalf("pkg.DefaultPasswordFileRoot(%q) = %v", root, err)
	}
	if user, err := store.Authenticate(context.Background(), "admin", testPassword); err != nil || user == nil {
		t.Fatalf("Authenticate() = %v, %v", user, err)
	}

	broken := t.TempDir()
	lines := "admin:" + testHashes["bcrypt"] + "\nreader:plaintext\n"
	if err := os.WriteFile(filepath.Join(broken, pkg.DefaultPasswordFile), []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err = pkg.DefaultPasswordFileRoot(rt, broken)
	if err != nil {
		t.Fatalf("pkg.DefaultPasswordFileRoot over a broken file = %v, want a store", err)
	}
	if _, err := store.Authenticate(context.Background(), "admin", testPassword); err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("Authenticate() = %v, want the refusal naming line 2", err)
	}
	if _, err := store.Users(context.Background()); err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("Users() = %v, want the refusal naming line 2", err)
	}

	absent, err := pkg.DefaultPasswordFileRoot(rt, t.TempDir())
	if err != nil {
		t.Fatalf("pkg.DefaultPasswordFileRoot with no file = %v, want a store", err)
	}
	if exists, err := absent.Exists(); err != nil || exists {
		t.Errorf("Exists() = %v, %v, want false and no error", exists, err)
	}

	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, pkg.DefaultPasswordFile), 0o700); err != nil {
		t.Fatal(err)
	}
	if store, err := pkg.DefaultPasswordFileRoot(rt, dir); err == nil {
		t.Errorf("pkg.DefaultPasswordFileRoot over a directory = %+v, want a refusal", store)
	}
}

func TestPasswordFileRereadsTheFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), ".htpasswd")
	if err := os.WriteFile(path, []byte("admin:"+testHashes["bcrypt"]+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := pkg.NewPasswordFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if user, _ := store.Authenticate(context.Background(), "reader", testPassword); user != nil {
		t.Fatal("a user the file does not carry authenticated")
	}

	appended := "admin:" + testHashes["bcrypt"] + "\nreader:" + testHashes["apr1"] + "\n"
	if err := os.WriteFile(path, []byte(appended), 0o600); err != nil {
		t.Fatal(err)
	}

	user, err := store.Authenticate(context.Background(), "reader", testPassword)
	if err != nil {
		t.Fatal(err)
	}
	if user == nil {
		t.Error("a user added to the file did not authenticate, so the parse is cached")
	}
}

func TestPasswordFileCancelledContext(t *testing.T) {
	t.Parallel()

	store := writeFile(t, "admin:"+testHashes["bcrypt"])
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := store.Authenticate(ctx, "admin", testPassword); err == nil {
		t.Error("Authenticate() on a cancelled context = nil, want the context error")
	}
	if _, err := store.Users(ctx); err == nil {
		t.Error("Users() on a cancelled context = nil, want the context error")
	}
}
