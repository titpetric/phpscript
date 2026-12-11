package ps_test

import (
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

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
