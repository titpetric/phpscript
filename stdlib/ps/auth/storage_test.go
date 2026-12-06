package auth_test

import (
	"context"
	"errors"
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/ps/auth"
)

// stubStorage is a store of one user, without a derivation, the substitute for
// the driver a host writes for a host table. It proves a driver can skip
// this package's file. The interface is the whole surface Session\Manager
// calls.
type stubStorage struct {
	username string
	secret   string
	user     pkg.User
	absent   bool
	broken   error
}

func (s stubStorage) Authenticate(_ context.Context, key, secret string) (pkg.User, error) {
	if s.broken != nil {
		return nil, s.broken
	}
	if key != s.username || secret != s.secret {
		return nil, nil
	}
	return s.user, nil
}

func (s stubStorage) Exists() (bool, error) {
	if s.broken != nil {
		return false, s.broken
	}
	return !s.absent, nil
}

var _ pkg.Storage = stubStorage{}

// TestStorageContract covers three answers the interface distinguishes: a
// user, a refusal that is not an error, or an error that is not a refusal. A
// caller branches on them.
func TestStorageContract(t *testing.T) {
	t.Parallel()

	store := stubStorage{username: "admin", secret: testPassword, user: authenticate(t, "admin")}

	user, err := store.Authenticate(context.Background(), "admin", testPassword)
	if err != nil || user == nil {
		t.Fatalf("Authenticate() = %v, %v, want the user", user, err)
	}
	if user.String() != "admin" {
		t.Errorf("String() = %q", user.String())
	}

	user, err = store.Authenticate(context.Background(), "admin", "wrong")
	if err != nil {
		t.Errorf("a wrong password returned the error %v, want a nil user", err)
	}
	if user != nil {
		t.Errorf("a wrong password returned %v, want no user", user)
	}

	unreadable := stubStorage{broken: errors.New("no such store")}
	if _, err := unreadable.Authenticate(context.Background(), "admin", testPassword); err == nil {
		t.Error("an unreadable store returned no error")
	}
	if exists, err := unreadable.Exists(); exists || err == nil {
		t.Errorf("Exists() = %v, %v, want false and the error", exists, err)
	}
}

// TestPasswordFileImplementsStorage covers the assignment in Session\Manager:
// the manager accepts the registered class.
func TestPasswordFileImplementsStorage(t *testing.T) {
	t.Parallel()

	var store pkg.Storage = writeFile(t, "admin:"+testHashes["bcrypt"])
	if exists, err := store.Exists(); err != nil || !exists {
		t.Errorf("Exists() = %v, %v", exists, err)
	}
}
