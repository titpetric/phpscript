package ps_test

import (
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

func TestRegisterIdentifiers(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		rt := testutil.Runtime(t, io.Discard, runner.Options{})
		pkg.RegisterIdentifiers(rt)

		first, err := rt.InvokeNamed("ulid")
		if err != nil {
			t.Fatalf("ulid(): %v", err)
		}
		ulid, ok := first.(string)
		if !ok {
			t.Fatalf("ulid() returned %T, want a string", first)
		}
		if len(ulid) != 26 {
			t.Errorf("ulid() = %q, %d characters, want 26", ulid, len(ulid))
		}
		const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
		for i := range ulid {
			if !strings.ContainsRune(alphabet, rune(ulid[i])) {
				t.Fatalf("ulid() = %q holds %q, which is not Crockford base32", ulid, ulid[i])
			}
		}

		second, err := rt.InvokeNamed("uuid")
		if err != nil {
			t.Fatalf("uuid(): %v", err)
		}
		uuid, ok := second.(string)
		if !ok {
			t.Fatalf("uuid() returned %T, want a string", second)
		}
		if len(uuid) != 36 {
			t.Errorf("uuid() = %q, %d characters, want 36", uuid, len(uuid))
		}
		for _, at := range []int{8, 13, 18, 23} {
			if uuid[at] != '-' {
				t.Errorf("uuid() = %q, want a dash at %d", uuid, at)
			}
		}
		if uuid[14] != '7' {
			t.Errorf("uuid() = %q, want version 7 in the third group", uuid)
		}
		if !strings.ContainsRune("89ab", rune(uuid[19])) {
			t.Errorf("uuid() = %q, want the RFC 4122 variant bits in the fourth group", uuid)
		}

		time.Sleep(2 * time.Millisecond)
		later, err := rt.InvokeNamed("ulid")
		if err != nil {
			t.Fatal(err)
		}
		if later.(string) <= ulid {
			t.Errorf("ulid() = %q after %q, want ids to sort by creation time", later, ulid)
		}
	})
}

func TestULIDFrom(t *testing.T) {
	t.Parallel()

	for seed, want := range map[string]string{
		"admin":  "4CD5VEBDA10GAVVT88QN6YW5EZ",
		"reader": "1X150SCJN3XFEB036EYP5HQCWS",
		"a":      "6AJY0H5JGVQQ5FNGHHPED27Q2D",
		"":       "73P324567W3GA9NYZMS2CPZE94",
	} {
		if got := pkg.ULIDFrom(seed); got != want {
			t.Errorf("ULIDFrom(%q) = %q, want %q", seed, got, want)
		}
	}
}

func TestULIDFromShape(t *testing.T) {
	t.Parallel()

	const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	id := pkg.ULIDFrom("admin")
	if len(id) != 26 {
		t.Errorf("ULIDFrom(%q) = %q, want 26 characters", "admin", id)
	}
	if strings.ContainsAny(id, "ILOU") {
		t.Errorf("ULIDFrom(%q) = %q, which is not Crockford base32", "admin", id)
	}
	for _, c := range id {
		if !strings.ContainsRune(alphabet, c) {
			t.Errorf("ULIDFrom(%q) = %q, which carries %q", "admin", id, c)
		}
	}
	if again := pkg.ULIDFrom("admin"); again != id {
		t.Errorf("ULIDFrom(%q) = %q then %q, want one answer", "admin", id, again)
	}
	if other := pkg.ULIDFrom("admin2"); other == id {
		t.Errorf("ULIDFrom(%q) and ULIDFrom(%q) are both %q", "admin", "admin2", id)
	}
}
