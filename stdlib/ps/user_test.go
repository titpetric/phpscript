package ps_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/titpetric/phpscript/internal/phpval"
	crypto "github.com/titpetric/phpscript/stdlib/ps"
	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

func authenticate(t *testing.T, key string) pkg.User {
	t.Helper()

	store := writeFile(t, key+":"+testHashes["bcrypt"])
	user, err := store.Authenticate(context.Background(), key, testPassword)
	if err != nil || user == nil {
		t.Fatalf("Authenticate(%q) = %v, %v", key, user, err)
	}
	return user
}

func TestUser(t *testing.T) {
	t.Parallel()

	t.Run("identity", func(t *testing.T) {
		t.Parallel()
		admin := authenticate(t, "admin")
		if admin.String() != "admin" {
			t.Errorf("String() = %q, want the username", admin.String())
		}
		if want := crypto.ULIDFrom("admin"); admin.GetID() != want {
			t.Errorf("GetID() = %q, want %q", admin.GetID(), want)
		}
		if again := authenticate(t, "admin"); again.GetID() != admin.GetID() {
			t.Errorf("a second record for admin has id %q, want %q", again.GetID(), admin.GetID())
		}
	})

	t.Run("renders as its username", func(t *testing.T) {
		t.Parallel()
		var record pkg.User = authenticate(t, "admin")
		if _, ok := record.(fmt.Stringer); !ok {
			t.Fatal("a user is not a fmt.Stringer, so a string context renders nothing")
		}
		if got, ok := phpval.GoString(record); !ok || got != "admin" {
			t.Errorf("phpval.GoString(user) = %q, %v, want \"admin\"", got, ok)
		}
		if got := phpval.String(record); got != "admin" {
			t.Errorf("phpval.String(user) = %q, want \"admin\"", got)
		}
	})
}
