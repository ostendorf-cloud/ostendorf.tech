// SPDX-License-Identifier: Apache-2.0

package pow_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/pow"
)

var key = []byte("0123456789abcdef0123456789abcdef")

type fixture struct {
	now time.Time
	svc *pow.Service
}

func newFixture(t *testing.T, maxUsed int) *fixture {
	t.Helper()
	f := &fixture{now: time.Unix(1_800_000_000, 0)}
	svc, err := pow.New(pow.Config{Audience: "example.test", Key: key, MaxUsed: maxUsed, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatal(err)
	}
	f.svc = svc
	return f
}

// solve finds the number of a challenge the way the browser does.
func solve(t *testing.T, c pow.Challenge) pow.Solution {
	t.Helper()
	for n := int64(0); n <= c.MaxNumber; n++ {
		if pow.Hash(c.Salt, n) == c.Challenge {
			return pow.Solution{Algorithm: c.Algorithm, Challenge: c.Challenge, Number: n, Salt: c.Salt, Signature: c.Signature}
		}
	}
	t.Fatal("no solution found")
	return pow.Solution{}
}

func TestCreateAndVerify(t *testing.T) {
	t.Parallel()
	f := newFixture(t, 0)
	c, err := f.svc.Create()
	if err != nil {
		t.Fatal(err)
	}
	if c.Algorithm != "SHA-256" || c.MaxNumber != 300000 || !strings.HasSuffix(c.Salt, "&") || !strings.Contains(c.Salt, "?expires=") {
		t.Fatalf("challenge = %+v", c)
	}
	sol := solve(t, c)
	f.now = f.now.Add(5 * time.Second)
	if err := f.svc.Verify(sol); err != nil {
		t.Fatalf("Verify = %v", err)
	}
	if err := f.svc.Verify(sol); !errors.Is(err, pow.ErrReplay) {
		t.Errorf("second Verify = %v, want replay", err)
	}
}

func TestVerifyFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		age    time.Duration
		mutate func(s *pow.Solution)
		want   error
	}{
		{"too fast", 2 * time.Second, nil, pow.ErrTooFast},
		{"exactly the minimum age", 3 * time.Second, nil, nil},
		{"expired", 10 * time.Minute, nil, pow.ErrExpired},
		{"just before expiry", 10*time.Minute - time.Second, nil, nil},
		{"wrong signature", 5 * time.Second, func(s *pow.Solution) { s.Signature = strings.Repeat("a", 64) }, pow.ErrSignature},
		{"wrong number", 5 * time.Second, func(s *pow.Solution) { s.Number++ }, pow.ErrWrong},
		{"number above max", 5 * time.Second, func(s *pow.Solution) { s.Number = 300001 }, pow.ErrMalformed},
		{"negative number", 5 * time.Second, func(s *pow.Solution) { s.Number = -1 }, pow.ErrMalformed},
		{"wrong algorithm", 5 * time.Second, func(s *pow.Solution) { s.Algorithm = "SHA-1" }, pow.ErrMalformed},
		{"empty salt", 5 * time.Second, func(s *pow.Solution) { s.Salt = "" }, pow.ErrMalformed},
		{"short challenge", 5 * time.Second, func(s *pow.Solution) { s.Challenge = "abc" }, pow.ErrMalformed},
		{"upper case signature", 5 * time.Second, func(s *pow.Solution) { s.Signature = strings.ToUpper(s.Signature) }, pow.ErrMalformed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, 0)
			c, err := f.svc.Create()
			if err != nil {
				t.Fatal(err)
			}
			sol := solve(t, c)
			if tt.mutate != nil {
				tt.mutate(&sol)
			}
			f.now = f.now.Add(tt.age)
			got := f.svc.Verify(sol)
			if tt.want == nil && got != nil || tt.want != nil && !errors.Is(got, tt.want) {
				t.Errorf("Verify = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSaltWithoutTrailingAmpersandIsRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t, 0)
	c, err := f.svc.Create()
	if err != nil {
		t.Fatal(err)
	}
	// A server that signs a salt without the final "&" would let digits move between salt and number.
	salt := strings.TrimSuffix(c.Salt, "&")
	hash := pow.Hash(salt, 7)
	forged := pow.Solution{Algorithm: c.Algorithm, Challenge: hash, Number: 7, Salt: salt}
	forged.Signature = signedBy(t, f, hash)
	f.now = f.now.Add(5 * time.Second)
	if err := f.svc.Verify(forged); !errors.Is(err, pow.ErrMalformed) {
		t.Errorf("Verify = %v, want malformed", err)
	}
}

// signedBy gets a valid signature for any challenge text by asking the service to sign a
// challenge it created; the HMAC covers the challenge only, so the test builds its own.
func signedBy(t *testing.T, f *fixture, challenge string) string {
	t.Helper()
	return pow.SignForTest(f.svc, challenge)
}

func TestSignatureBindsTheAudience(t *testing.T) {
	t.Parallel()
	f := newFixture(t, 0)
	c, err := f.svc.Create()
	if err != nil {
		t.Fatal(err)
	}
	other, err := pow.New(pow.Config{Audience: "other.test", Key: key, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(5 * time.Second)
	if err := other.Verify(solve(t, c)); !errors.Is(err, pow.ErrSignature) {
		t.Errorf("Verify = %v, want signature", err)
	}
}

func TestFullSetRefusesAndExpiredEntriesFree(t *testing.T) {
	t.Parallel()
	f := newFixture(t, 2)
	var sols []pow.Solution
	for range 3 {
		c, err := f.svc.Create()
		if err != nil {
			t.Fatal(err)
		}
		sols = append(sols, solve(t, c))
	}
	f.now = f.now.Add(5 * time.Second)
	for i := range 2 {
		if err := f.svc.Verify(sols[i]); err != nil {
			t.Fatalf("Verify %d = %v", i, err)
		}
	}
	if err := f.svc.Verify(sols[2]); !errors.Is(err, pow.ErrBusy) {
		t.Fatalf("Verify = %v, want busy", err)
	}
	// An unexpired entry is never forgotten: replay is still refused while the set is full.
	if err := f.svc.Verify(sols[0]); !errors.Is(err, pow.ErrReplay) {
		t.Errorf("replay = %v", err)
	}
	// A new challenge made after the old ones expired is accepted: the old entries are dropped.
	f.now = f.now.Add(11 * time.Minute)
	c, err := f.svc.Create()
	if err != nil {
		t.Fatal(err)
	}
	sol := solve(t, c)
	f.now = f.now.Add(5 * time.Second)
	if err := f.svc.Verify(sol); err != nil {
		t.Errorf("Verify after expiry = %v", err)
	}
}

func TestNewRefusesBadConfig(t *testing.T) {
	t.Parallel()
	if _, err := pow.New(pow.Config{Audience: "", Key: key}); err == nil {
		t.Error("empty audience accepted")
	}
	if _, err := pow.New(pow.Config{Audience: "a", Key: key[:31]}); err == nil {
		t.Error("short key accepted")
	}
}
