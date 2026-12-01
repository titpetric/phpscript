package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"io"
	"strconv"
	"testing"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/runner"
)

// benchPassword is the input every derivation below runs on. Its length
// matters to neither algorithm: both consume a fixed-size block of key
// material whatever the call passes.
const benchPassword = "correct horse battery staple"

// TestParamsFrom covers the ($algo, $options) tail both hashing functions
// take. The algorithm decides which option keys apply and the fallback for an
// absent key. paramsFrom cannot read the two independently.
func TestParamsFrom(t *testing.T) {
	t.Parallel()
	options := func(pairs ...any) *model.Array {
		out := model.NewArray()
		for i := 0; i+1 < len(pairs); i += 2 {
			out.Set(pairs[i].(string), pairs[i+1])
		}
		return out
	}

	cases := []struct {
		name string
		opts []any
		want params
	}{
		{"no tail", nil, params{algo: algoBcrypt, cost: defaultCost}},
		{"null algo", []any{nil}, params{algo: algoBcrypt, cost: defaultCost}},
		{"bcrypt", []any{algoBcrypt}, params{algo: algoBcrypt, cost: defaultCost}},
		{"bcrypt by name", []any{"bcrypt"}, params{algo: algoBcrypt, cost: defaultCost}},
		{"bcrypt cost", []any{algoBcrypt, options("cost", int64(4))}, params{algo: algoBcrypt, cost: 4}},
		{"cost as a string", []any{options("cost", "5")}, params{algo: algoBcrypt, cost: 5}},
		{"php 7 integer bcrypt", []any{int64(1)}, params{algo: algoBcrypt, cost: defaultCost}},
		{"php 7 integer argon2i", []any{int64(2)}, defaultParams(algoArgon2i)},
		{"php 7 integer argon2id", []any{int64(3)}, defaultParams(algoArgon2id)},
		{"argon2id defaults", []any{algoArgon2id}, defaultParams(algoArgon2id)},
		{"argon2i defaults", []any{algoArgon2i}, defaultParams(algoArgon2i)},
		{
			"argon2id tuned",
			[]any{algoArgon2id, options("memory_cost", int64(19456), "time_cost", int64(2), "threads", int64(1))},
			params{algo: algoArgon2id, memory: 19456, time: 2, lanes: 1},
		},
		{
			"argon2id partial options keep the defaults",
			[]any{algoArgon2id, options("time_cost", int64(2))},
			params{algo: algoArgon2id, memory: argon2DefaultMemory, time: 2, lanes: argon2DefaultLanes},
		},
		{
			"a bcrypt cost is not an argon2 option",
			[]any{algoArgon2id, options("cost", int64(4))},
			defaultParams(algoArgon2id),
		},
		// The options bag is whatever collection a script passed: the array a
		// literal writes, and the map another binding returned.
		{
			"options a binding returned",
			[]any{map[string]any{"cost": int64(4)}},
			params{algo: algoBcrypt, cost: 4},
		},
		{
			"an algorithm beside options a binding returned",
			[]any{algoArgon2id, map[string]any{"time_cost": int64(2)}},
			params{algo: algoArgon2id, memory: argon2DefaultMemory, time: 2, lanes: argon2DefaultLanes},
		},
	}

	for _, tc := range cases {
		got, err := paramsFrom(tc.opts)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s: paramsFrom = %+v, want %+v", tc.name, got, tc.want)
		}
	}

	refused := []struct {
		name string
		opts []any
	}{
		{"unknown algorithm", []any{"scrypt"}},
		{"cost below bcrypt's minimum", []any{options("cost", int64(3))}},
		{"cost above bcrypt's maximum", []any{options("cost", int64(32))}},
		{"cost is not a number", []any{options("cost", "cheap")}},
		{"zero passes", []any{algoArgon2id, options("time_cost", int64(0))}},
		{"zero threads", []any{algoArgon2id, options("threads", int64(0))}},
		{"memory below one lane", []any{algoArgon2id, options("memory_cost", int64(4))}},
		{"more lanes than memory", []any{algoArgon2id, options("memory_cost", int64(16), "threads", int64(3))}},
		{"more lanes than the encoding carries", []any{algoArgon2id, options("threads", int64(256))}},
		{"an argument that is neither", []any{true}},
		{"an unusable cost in a map a binding returned", []any{map[string]any{"cost": "cheap"}}},
	}

	for _, tc := range refused {
		if got, err := paramsFrom(tc.opts); err == nil {
			t.Errorf("%s: paramsFrom = %+v, want an error", tc.name, got)
		}
	}
}

// TestBcryptParamsOf pins the fields password_get_info reads back from a
// bcrypt hash, in both the revision php writes and the revision x/crypto
// writes.
func TestBcryptParamsOf(t *testing.T) {
	t.Parallel()
	hash, err := derive("pw", params{algo: algoBcrypt, cost: 4})
	if err != nil {
		t.Fatal(err)
	}
	if hash[:4] != phpPrefix {
		t.Errorf("derive wrote %q", hash[:4])
	}

	for _, stored := range []string{hash, goPrefix + hash[len(phpPrefix):]} {
		got, ok := paramsOf(stored)
		if !ok {
			t.Fatalf("paramsOf(%q) failed", stored)
		}
		if want := (params{algo: algoBcrypt, cost: 4}); got != want {
			t.Errorf("paramsOf(%q) = %+v, want %+v", stored, got, want)
		}
	}

	if _, ok := paramsOf("not-a-hash"); ok {
		t.Error("paramsOf read a non-hash")
	}
}

// TestIsPasswordHash covers the stricter question a user database asks:
// whether a value could ever match. The derivation that would run matters
// less. The two answers differ on a hash whose prefix and cost parse and whose
// body does not. password_verify answers false; a parse refuses the line.
func TestIsPasswordHash(t *testing.T) {
	t.Parallel()

	bcryptHash, err := derive("pw", params{algo: algoBcrypt, cost: 4})
	if err != nil {
		t.Fatal(err)
	}
	argon2Hash, err := derive("pw", params{algo: algoArgon2id, memory: 8, time: 1, lanes: 1})
	if err != nil {
		t.Fatal(err)
	}

	for _, stored := range []string{bcryptHash, goPrefix + bcryptHash[len(phpPrefix):], argon2Hash} {
		if !IsPasswordHash(stored) {
			t.Errorf("IsPasswordHash(%q) = false, want true", stored)
		}
	}

	for _, stored := range []string{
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
		if IsPasswordHash(stored) {
			t.Errorf("IsPasswordHash(%q) = true, want false", stored)
		}
	}
}

// BenchmarkPasswordHash prices one derivation, which is the whole of
// password_hash(): the encoding around it costs a few string writes.
//
// Every argon2 row runs one lane. A row with more would spread over
// goroutines, and the pinned benchmark job narrows the affinity mask to one
// CPU. That would report a parallel derivation as a serial one.
func BenchmarkPasswordHash(b *testing.B) {
	for _, cost := range []int{4, 8, 10, 11, 12, 13} {
		b.Run("bcrypt/cost="+strconv.Itoa(cost), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := derive(benchPassword, params{algo: algoBcrypt, cost: cost}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}

	// php's default, then two recommended RFC 9106 sets: the same resistance
	// for less memory and more passes.
	sets := []params{
		{algo: algoArgon2id, memory: argon2DefaultMemory, time: argon2DefaultTime, lanes: 1},
		{algo: algoArgon2id, memory: 19456, time: 2, lanes: 1},
		{algo: algoArgon2id, memory: 9216, time: 4, lanes: 1},
	}
	for _, p := range sets {
		name := "argon2id/m=" + strconv.Itoa(int(p.memory)) + ",t=" + strconv.Itoa(int(p.time)) + ",p=1"
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := argon2Hash(benchPassword, p); err != nil {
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
	stored := []params{
		{algo: algoBcrypt, cost: 10},
		{algo: algoBcrypt, cost: defaultCost},
		{algo: algoArgon2id, memory: 19456, time: 2, lanes: 1},
	}

	for _, p := range stored {
		hash, err := derive(benchPassword, p)
		if err != nil {
			b.Fatal(err)
		}
		name := p.algo
		if p.algo == algoBcrypt {
			name = "bcrypt/cost=" + strconv.Itoa(p.cost)
		} else {
			name += "/m=" + strconv.Itoa(int(p.memory)) + ",t=" + strconv.Itoa(int(p.time)) + ",p=1"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if isArgon2(hash) {
					if !argon2Verify(benchPassword, hash) {
						b.Fatal("verify failed")
					}
					continue
				}
				if !bcryptVerify(benchPassword, hash) {
					b.Fatal("verify failed")
				}
			}
		})
	}
}

// refusedHashes are the spellings password_verify answers by shape. No
// derivation can turn any of them into a match. The first three hold no salt
// or tag. The fourth is bcrypt's 1997 spelling without a revision marker, and
// php's crypt refuses that spelling. The last is argon2 1.0: it derives a different
// tag from the same parameters, and argon2Decode refuses it as unreadable.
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
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	Register(rt)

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

// BenchmarkPasswordVerifyRefuse prices the path taken by a stored value that
// is not a hash. This benchmark covers the only row here that is no derivation: the cost is
// the length check and the prefix compare, and the allocation count is zero
// because nothing copies into a []byte.
func BenchmarkPasswordVerifyRefuse(b *testing.B) {
	for _, tt := range refusedHashes {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if PasswordVerify(benchPassword, tt.hash) {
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
	stored := []params{
		{algo: algoBcrypt, cost: defaultCost},
		{algo: algoArgon2id, memory: 19456, time: 2, lanes: 1},
	}

	for _, p := range stored {
		name := "bcrypt/cost=" + strconv.Itoa(p.cost)
		if p.algo != algoBcrypt {
			name = "argon2id/m=" + strconv.Itoa(int(p.memory)) +
				",t=" + strconv.Itoa(int(p.time)) + ",p=1"
		}
		hash, err := derive(benchPassword, p)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					if !PasswordVerify(benchPassword, hash) {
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
