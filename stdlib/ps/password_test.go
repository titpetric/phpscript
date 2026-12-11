package ps_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

const benchPassword = "correct horse battery staple"

func passwordRuntime(tb testing.TB) *runner.Runtime {
	tb.Helper()

	rt := testutil.Runtime(tb, io.Discard, runner.Options{})
	pkg.RegisterCrypto(rt)
	return rt
}

func hashPassword(tb testing.TB, password string, opts ...any) string {
	tb.Helper()

	rt := passwordRuntime(tb)
	value, err := rt.InvokeNamed("password_hash", append([]any{password}, opts...)...)
	if err != nil {
		tb.Fatalf("password_hash(%v): %v", opts, err)
	}
	hash, ok := value.(string)
	if !ok {
		tb.Fatalf("password_hash() returned %T, want a string", value)
	}
	return hash
}

func hashFunc(tb testing.TB) func(string, ...any) (string, error) {
	tb.Helper()

	value, ok := passwordRuntime(tb).LookupFunc("password_hash")
	if !ok {
		tb.Fatal("password_hash() is not registered")
	}
	hash, ok := value.(func(string, ...any) (string, error))
	if !ok {
		tb.Fatalf("password_hash is registered as %T", value)
	}
	return hash
}

func TestPasswordHashOptions(t *testing.T) {
	t.Parallel()

	opts := func(pairs ...any) map[string]any {
		out := map[string]any{}
		for i := 0; i+1 < len(pairs); i += 2 {
			out[pairs[i].(string)] = pairs[i+1]
		}
		return out
	}
	argon2Defaults := "$argon2id$v=19$m=65536,t=4,p=1$"
	argon2iDefaults := "$argon2i$v=19$m=65536,t=4,p=1$"

	accepted := []struct {
		name   string
		opts   []any
		prefix string
	}{
		{"no tail", nil, "$2y$12$"},
		{"null algo", []any{nil}, "$2y$12$"},
		{"bcrypt", []any{"2y"}, "$2y$12$"},
		{"bcrypt by name", []any{"bcrypt"}, "$2y$12$"},
		{"bcrypt cost", []any{"2y", opts("cost", int64(4))}, "$2y$04$"},
		{"cost as a string", []any{opts("cost", "5")}, "$2y$05$"},
		{"php 7 integer bcrypt", []any{int64(1)}, "$2y$12$"},
		{"php 7 integer argon2i", []any{int64(2)}, argon2iDefaults},
		{"php 7 integer argon2id", []any{int64(3)}, argon2Defaults},
		{"argon2id defaults", []any{"argon2id"}, argon2Defaults},
		{"argon2i defaults", []any{"argon2i"}, argon2iDefaults},
		{
			"argon2id tuned",
			[]any{"argon2id", opts("memory_cost", int64(19456), "time_cost", int64(2), "threads", int64(1))},
			"$argon2id$v=19$m=19456,t=2,p=1$",
		},
		{
			"argon2id partial options keep the defaults",
			[]any{"argon2id", opts("time_cost", int64(2))},
			"$argon2id$v=19$m=65536,t=2,p=1$",
		},
		{
			"a bcrypt cost is not an argon2 option",
			[]any{"argon2id", opts("cost", int64(4))},
			argon2Defaults,
		},
		{
			"options a binding returned",
			[]any{map[string]any{"cost": int64(4)}},
			"$2y$04$",
		},
		{
			"an algorithm beside options a binding returned",
			[]any{"argon2id", map[string]any{"time_cost": int64(2)}},
			"$argon2id$v=19$m=65536,t=2,p=1$",
		},
	}

	for _, tc := range accepted {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := hashPassword(t, "pw", tc.opts...); len(got) < len(tc.prefix) || got[:len(tc.prefix)] != tc.prefix {
				t.Errorf("password_hash(%v) = %q, want a hash starting %q", tc.opts, got, tc.prefix)
			}
		})
	}

	refused := []struct {
		name string
		opts []any
	}{
		{"unknown algorithm", []any{"scrypt"}},
		{"cost below bcrypt's minimum", []any{opts("cost", int64(3))}},
		{"cost above bcrypt's maximum", []any{opts("cost", int64(32))}},
		{"cost is not a number", []any{opts("cost", "cheap")}},
		{"zero passes", []any{"argon2id", opts("time_cost", int64(0))}},
		{"zero threads", []any{"argon2id", opts("threads", int64(0))}},
		{"memory below one lane", []any{"argon2id", opts("memory_cost", int64(4))}},
		{"more lanes than memory", []any{"argon2id", opts("memory_cost", int64(16), "threads", int64(3))}},
		{"more lanes than the encoding carries", []any{"argon2id", opts("threads", int64(256))}},
		{"an argument that is neither", []any{true}},
		{"an unusable cost in a map a binding returned", []any{map[string]any{"cost": "cheap"}}},
	}

	rt := passwordRuntime(t)
	for _, tc := range refused {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if value, err := rt.InvokeNamed("password_hash", append([]any{"pw"}, tc.opts...)...); err == nil {
				t.Errorf("password_hash(%v) = %v, want an error", tc.opts, value)
			}
		})
	}
}

func TestBcryptParams(t *testing.T) {
	t.Parallel()

	hash := hashPassword(t, "pw", "2y", map[string]any{"cost": int64(4)})
	if hash[:4] != "$2y$" {
		t.Errorf("password_hash wrote %q", hash[:4])
	}

	rt := passwordRuntime(t)
	needs, ok := rt.LookupFunc("password_needs_rehash")
	if !ok {
		t.Fatal("password_needs_rehash() is not registered")
	}
	check := needs.(func(string, ...any) (bool, error))

	for _, stored := range []string{hash, "$2a$" + hash[4:]} {
		got, err := check(stored, "2y", map[string]any{"cost": int64(4)})
		if err != nil {
			t.Fatalf("password_needs_rehash(%q): %v", stored, err)
		}
		if got {
			t.Errorf("password_needs_rehash(%q) = true, want the same cost read back", stored)
		}
	}

	if got, _ := check("not-a-hash", "2y", map[string]any{"cost": int64(4)}); !got {
		t.Error("password_needs_rehash read a non-hash as current")
	}
}

func TestIsPasswordHash(t *testing.T) {
	t.Parallel()

	bcryptHash := phpBcryptHash
	stored := []string{
		bcryptHash,
		"$2a$" + bcryptHash[4:],
		"$argon2id$v=19$m=8,t=1,p=1$cy9CN0dXU2gvYnVVemZmRw$bJcfAH11Sej7T96VdH4lBTbzdCH4FhajmuGb8ZYGRh0",
	}
	for _, hash := range stored {
		if !pkg.IsPasswordHash(hash) {
			t.Errorf("IsPasswordHash(%q) = false, want true", hash)
		}
	}

	for _, hash := range []string{
		"",
		"not-a-hash",
		bcryptHash[:59],
		bcryptHash[:57] + "!!!",
		"$2y$xx$" + bcryptHash[7:],
		"$2$" + bcryptHash[4:],
		"$2c$" + bcryptHash[4:],
		"$argon2id$m=8,t=1,p=1$YWJj$YWJjZA",
		"$argon2id$v=19$m=8,t=1,p=1$YWJj$",
		"$apr1$Zx1kLm9q$BwLItAYS8lPw/bCsIXHax1",
	} {
		if pkg.IsPasswordHash(hash) {
			t.Errorf("IsPasswordHash(%q) = true, want false", hash)
		}
	}
}

var refusedHashes = []struct{ name, hash string }{
	{"empty", ""},
	{"not-a-hash", "not-a-hash"},
	{"bcrypt/truncated", "$2y$12$Lw1SjMDYJ.x6mKLVCqTfke"},
	{"bcrypt/no-revision", "$2$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEbQGW"},
	{"argon2id/version=16", "$argon2id$v=16$m=65536,t=4,p=1$c29tZXNhbHRzb21lc2FsdA$RdescudvJCsgt3ub+b+dWRWJTmaaJObG"},
}

func TestPasswordVerifyRefusesWithoutDeriving(t *testing.T) {
	rt := passwordRuntime(t)

	const rounds = 1000
	start := time.Now()
	for range rounds {
		for _, tt := range refusedHashes {
			got, err := rt.InvokeNamed("password_verify", benchPassword, tt.hash)
			if err != nil {
				t.Fatalf("%s: %v", tt.name, err)
			}
			if got != false {
				t.Fatalf("%s: password_verify returned %v, want false", tt.name, got)
			}
		}
	}

	elapsed := time.Since(start)
	t.Logf("%d refusals in %v", rounds*len(refusedHashes), elapsed)
	if elapsed > 200*time.Millisecond {
		t.Errorf("%d refusals took %v, want under 200ms: a derivation is being spent on a hash that cannot match", rounds*len(refusedHashes), elapsed)
	}
}

func BenchmarkPasswordHash(b *testing.B) {
	hash := hashFunc(b)

	for _, cost := range []int{4, 8, 10, 11, 12, 13} {
		b.Run("bcrypt/cost="+strconv.Itoa(cost), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := hash(benchPassword, "2y", map[string]any{"cost": int64(cost)}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}

	sets := []struct {
		memory, time int64
	}{
		{65536, 4},
		{19456, 2},
		{9216, 4},
	}
	for _, p := range sets {
		name := "argon2id/m=" + strconv.FormatInt(p.memory, 10) + ",t=" + strconv.FormatInt(p.time, 10) + ",p=1"
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := hash(benchPassword, "argon2id", map[string]any{
					"memory_cost": p.memory,
					"time_cost":   p.time,
					"threads":     int64(1),
				}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkPasswordVerify(b *testing.B) {
	hash := hashFunc(b)

	stored := []struct {
		name string
		opts []any
	}{
		{"bcrypt/cost=10", []any{"2y", map[string]any{"cost": int64(10)}}},
		{"bcrypt/cost=12", []any{"2y", map[string]any{"cost": int64(12)}}},
		{"argon2id/m=19456,t=2,p=1", []any{"argon2id", map[string]any{"memory_cost": int64(19456), "time_cost": int64(2), "threads": int64(1)}}},
	}

	for _, p := range stored {
		value, err := hash(benchPassword, p.opts...)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(p.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if !pkg.PasswordVerify(benchPassword, value) {
					b.Fatal("verify failed")
				}
			}
		})
	}
}

func BenchmarkPasswordVerifyRefuse(b *testing.B) {
	for _, tt := range refusedHashes {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if pkg.PasswordVerify(benchPassword, tt.hash) {
					b.Fatal("verify accepted a hash it cannot read")
				}
			}
		})
	}
}

func BenchmarkPasswordVerifyThroughput(b *testing.B) {
	hash := hashFunc(b)

	stored := []struct {
		name string
		opts []any
	}{
		{"bcrypt/cost=12", []any{"2y", map[string]any{"cost": int64(12)}}},
		{"argon2id/m=19456,t=2,p=1", []any{"argon2id", map[string]any{"memory_cost": int64(19456), "time_cost": int64(2), "threads": int64(1)}}},
	}

	for _, p := range stored {
		value, err := hash(benchPassword, p.opts...)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(p.name, func(b *testing.B) {
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					if !pkg.PasswordVerify(benchPassword, value) {
						b.Error("verify failed")
						return
					}
				}
			})
		})
	}
}

func BenchmarkTokenDigest(b *testing.B) {
	token := []byte("01K6Y3Q7VT8ZC4N2M9XJ5B7D6F")
	key := []byte("a-32-byte-signing-key-for-hmac!!")

	b.Run("sha256", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = sha256.Sum256(token)
		}
	})
	b.Run("hmac-sha256", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			mac := hmac.New(sha256.New, key)
			mac.Write(token)
			_ = mac.Sum(nil)
		}
	})
}

func TestInitContributesEveryInstaller(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	for _, install := range runner.BindingsFor(runner.ProfileSecure) {
		install(rt)
	}

	for _, test := range []struct {
		installer string
		name      string
	}{
		{installer: "RegisterAuth", name: "password_hash"},
		{installer: "RegisterRandom", name: "random_bytes"},
		{installer: "RegisterHash", name: "hash"},
		{installer: "RegisterIdentifiers", name: "ulid"},
	} {
		t.Run(test.installer, func(t *testing.T) {
			if _, ok := rt.LookupFunc(test.name); !ok {
				t.Errorf("%s() is undefined, so %s was not contributed", test.name, test.installer)
			}
		})
	}
}

func TestRegisterIdentifiers(t *testing.T) {
	t.Parallel()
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
}
