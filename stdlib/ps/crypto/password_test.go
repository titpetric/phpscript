package crypto_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"io"
	"strconv"
	"testing"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	pkg "github.com/titpetric/phpscript/stdlib/ps/crypto"
)

// benchPassword is the input every derivation below runs on. Its length
// matters to neither algorithm: both consume a fixed-size block of key
// material whatever the call passes.
const benchPassword = "correct horse battery staple"

// passwordRuntime returns a runtime with the password bindings installed.
func passwordRuntime(tb testing.TB) *runner.Runtime {
	tb.Helper()

	rt := testutil.Runtime(tb, io.Discard, runner.Options{})
	pkg.Register(rt)
	return rt
}

// hashPassword derives one hash through the registered password_hash().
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

// hashFunc returns the registered password_hash() as a callable.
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

// TestPasswordHashOptions covers the ($algo, $options) tail password_hash()
// takes: the algorithm decides which option keys apply and the fallback for an
// absent key.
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
		// The options bag is whatever collection a script passed: the array a
		// literal writes, and the map another binding returned.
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

// TestBcryptParams pins the parameters password_get_info reads back from a
// bcrypt hash, in both the revision php writes and the revision x/crypto
// writes, through password_needs_rehash.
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

// TestIsPasswordHash covers the stricter question a user database asks:
// whether a value could ever match. The derivation that would run matters
// less. The two answers differ on a hash whose prefix and cost parse and whose
// body does not. password_verify answers false; a parse refuses the line.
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
		bcryptHash[:59],                     // one byte short of the format
		bcryptHash[:57] + "!!!",             // the body is not bcrypt's base64
		"$2y$xx$" + bcryptHash[7:],          // the cost is not digits
		"$2$" + bcryptHash[4:],              // 1997 bcrypt, no minor revision; php's crypt answers "*0"
		"$2c$" + bcryptHash[4:],             // a revision php's crypt never wrote
		"$argon2id$m=8,t=1,p=1$YWJj$YWJjZA", // argon2 1.0, a different derivation
		"$argon2id$v=19$m=8,t=1,p=1$YWJj$",  // no tag
		"$apr1$Zx1kLm9q$BwLItAYS8lPw/bCsIXHax1",
	} {
		if pkg.IsPasswordHash(hash) {
			t.Errorf("IsPasswordHash(%q) = true, want false", hash)
		}
	}
}

// refusedHashes are the spellings password_verify answers by shape. No
// derivation can turn any of them into a match. The first three hold no salt
// or tag. The fourth is bcrypt's 1997 spelling without a revision marker, and
// php's crypt refuses that spelling. The last is argon2 1.0: it derives a different
// tag from the same parameters, and the parse refuses it as unreadable.
var refusedHashes = []struct{ name, hash string }{
	{"empty", ""},
	{"not-a-hash", "not-a-hash"},
	{"bcrypt/truncated", "$2y$12$Lw1SjMDYJ.x6mKLVCqTfke"},
	{"bcrypt/no-revision", "$2$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEbQGW"},
	{"argon2id/version=16", "$argon2id$v=16$m=65536,t=4,p=1$c29tZXNhbHRzb21lc2FsdA$RdescudvJCsgt3ub+b+dWRWJTmaaJObG"},
}

// TestPasswordVerifyRefusesWithoutDeriving bounds the time a refusal takes.
// Every return value below is false.
//
// A decoy derivation ahead of the refusal costs 214 ms of one core for
// password_verify("x", ""), where php returns in 31 ns. 4000 refusals measure
// 804 us. One derivation at cost 4, the cheapest bcrypt accepts, is 898 us. A
// 200 ms ceiling fails on a decoy at any cost and leaves two orders of
// headroom over the measurement.
//
// It runs through the registered function. PasswordVerify is never called; a
// decoy belongs in the registration.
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

// BenchmarkPasswordHash prices one derivation, which is the whole of
// password_hash(): the encoding around it costs a few string writes.
//
// Every argon2 row runs one lane. A row with more would spread over
// goroutines, and the pinned benchmark job narrows the affinity mask to one
// CPU. That would report a parallel derivation as a serial one.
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

	// php's default, then two recommended RFC 9106 sets: the same resistance
	// for less memory and more passes.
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

// BenchmarkPasswordVerify prices password_verify() on a stored hash. The
// derivation mirrors password_hash, at the work factors the hash records. A
// login costs the same as the registration. Lowering the cost leaves every
// stored hash at the cost it records.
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

// BenchmarkPasswordVerifyRefuse prices the path taken by a stored value that
// is not a hash. This benchmark covers the only row here that is no derivation: the cost is
// the length check and the prefix compare, and the allocation count is zero
// because nothing copies into a []byte.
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

// BenchmarkPasswordVerifyThroughput answers how many logins a host serves. One
// derivation divided into the core count answers nothing.
//
// A bcrypt derivation holds a core and 5 KiB. Two derivations double the rate.
// An argon2id derivation holds its whole memory_cost and streams
// it. Two such derivations contend for memory bandwidth, and the rate falls
// short of twice. Dividing BenchmarkPasswordVerify's sec/op into the core
// count reports the bcrypt case correctly and overstates argon2. This row
// measures the rate instead: under RunParallel, sec/op is wall clock per
// completed derivation across the cores in play, and logins per second is the
// reciprocal.
//
// `-cpu 1,2,4` reports the scaling. RunParallel spawns GOMAXPROCS goroutines,
// and -cpu sets GOMAXPROCS. One row per core count, named by the core count.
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

// BenchmarkTokenDigest prices the per-request half of an authentication flow:
// a digest of a high-entropy bearer token, and the keyed digest that checks a
// signed session cookie. Both are the same order as the rest of a request,
// which is the measured reason a session is not re-derived from the password
// on every call.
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
