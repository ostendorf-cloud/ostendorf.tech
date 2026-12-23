// SPDX-License-Identifier: Apache-2.0

// Package pow is a proof of work challenge in the ALTCHA shape with SHA-256. The server
// signs a challenge with HMAC; the browser finds the number that hashes to it; the server
// accepts each solution once.
//
// The record of used solutions lives in memory, so the process must run as one replica.
package pow

import (
	"container/heap"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Algorithm is the only hash.
const Algorithm = "SHA-256"

// MinKeyLen is the shortest HMAC key.
const MinKeyLen = 32

// The limits of a challenge.
const (
	MaxNumber = 300_000
	TTL       = 10 * time.Minute
	MinAge    = 3 * time.Second
	MaxUsed   = 100_000
)

// domain separates the signature from any other use of the key.
const domain = "ostendorf.tech/pow\x00v1\x00"

const (
	maxSaltLen = 128
	nonceLen   = 12
)

// The ways a solution fails.
var (
	ErrInvalid   = errors.New("pow: invalid solution")
	ErrMalformed = fmt.Errorf("%w: malformed", ErrInvalid)
	ErrSignature = fmt.Errorf("%w: bad signature", ErrInvalid)
	ErrWrong     = fmt.Errorf("%w: wrong number", ErrInvalid)
	ErrExpired   = errors.New("pow: challenge expired")
	ErrTooFast   = errors.New("pow: submitted too fast")
	ErrReplay    = errors.New("pow: solution already used")
	ErrBusy      = errors.New("pow: too many solutions in flight")
)

// Challenge is what the browser receives.
type Challenge struct {
	Algorithm string
	Challenge string
	MaxNumber int64
	Salt      string
	Signature string
}

// Solution is what the browser sends back.
type Solution struct {
	Algorithm string
	Challenge string
	Number    int64
	Salt      string
	Signature string
}

// Config configures a Service.
type Config struct {
	// Audience is the host of the site. It binds a challenge to this site.
	Audience string
	// Key is the HMAC key, at least MinKeyLen bytes.
	Key []byte
	// MaxUsed bounds the record of used solutions. Zero means the package default.
	MaxUsed int
	// Now and Rand are for tests. They default to the wall clock and crypto/rand.
	Now  func() time.Time
	Rand io.Reader
}

// Service creates and verifies challenges.
type Service struct {
	audience string
	key      []byte
	seen     *seenSet
	now      func() time.Time
	rand     io.Reader
}

// New returns a service.
func New(cfg Config) (*Service, error) {
	if cfg.Audience == "" || strings.ContainsRune(cfg.Audience, 0) {
		return nil, errors.New("pow: audience must be a non empty host without NUL")
	}
	if len(cfg.Key) < MinKeyLen {
		return nil, fmt.Errorf("pow: key has %d bytes, need at least %d", len(cfg.Key), MinKeyLen)
	}
	s := &Service{audience: cfg.Audience, key: append([]byte(nil), cfg.Key...), now: cfg.Now, rand: cfg.Rand}
	maxUsed := cfg.MaxUsed
	if maxUsed < 1 {
		maxUsed = MaxUsed
	}
	s.seen = &seenSet{max: maxUsed, used: map[string]time.Time{}}
	if s.now == nil {
		s.now = time.Now
	}
	if s.rand == nil {
		s.rand = rand.Reader
	}
	return s, nil
}

// Hash is the hex SHA-256 of salt followed by the decimal number.
func Hash(salt string, number int64) string {
	sum := sha256.Sum256([]byte(salt + strconv.FormatInt(number, 10)))
	return hex.EncodeToString(sum[:])
}

func (s *Service) sign(challenge string) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(domain))
	mac.Write([]byte(s.audience))
	mac.Write([]byte{0})
	mac.Write([]byte(challenge))
	return hex.EncodeToString(mac.Sum(nil))
}

// Create returns a new signed challenge. The salt ends in "&" so that no digit of the salt
// can move into the number (CVE-2025-68113).
func (s *Service) Create() (Challenge, error) {
	var nonce [nonceLen]byte
	if _, err := io.ReadFull(s.rand, nonce[:]); err != nil {
		return Challenge{}, fmt.Errorf("pow: nonce: %w", err)
	}
	n, err := rand.Int(s.rand, big.NewInt(MaxNumber+1))
	if err != nil {
		return Challenge{}, fmt.Errorf("pow: number: %w", err)
	}
	now := s.now()
	salt := fmt.Sprintf("%x?expires=%d&issued=%d&", nonce[:], now.Add(TTL).Unix(), now.Unix())
	challenge := Hash(salt, n.Int64())
	return Challenge{Algorithm: Algorithm, Challenge: challenge, MaxNumber: MaxNumber, Salt: salt, Signature: s.sign(challenge)}, nil
}

func parseSalt(salt string) (expires, issued time.Time, err error) {
	nonce, query, ok := strings.Cut(salt, "?")
	if !ok || len(nonce) != 2*nonceLen || !isLowerHex(nonce) {
		return time.Time{}, time.Time{}, ErrMalformed
	}
	rest, ok := strings.CutPrefix(query, "expires=")
	if !ok {
		return time.Time{}, time.Time{}, ErrMalformed
	}
	expText, issText, ok := strings.Cut(rest, "&issued=")
	if !ok {
		return time.Time{}, time.Time{}, ErrMalformed
	}
	issText, ok = strings.CutSuffix(issText, "&")
	if !ok {
		return time.Time{}, time.Time{}, ErrMalformed
	}
	exp, err1 := strconv.ParseInt(expText, 10, 64)
	iss, err2 := strconv.ParseInt(issText, 10, 64)
	if err1 != nil || err2 != nil || strconv.FormatInt(exp, 10) != expText || strconv.FormatInt(iss, 10) != issText || exp < 0 || iss < 0 {
		return time.Time{}, time.Time{}, ErrMalformed
	}
	return time.Unix(exp, 0), time.Unix(iss, 0), nil
}

func isLowerHex(s string) bool {
	for i := range len(s) {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func isHex64(s string) bool { return len(s) == 64 && isLowerHex(s) }

// Verify checks a solution and records it as used. It reports the first failure of: the
// fields, the signature, the hash, the salt, expiry, minimum age, single use.
func (s *Service) Verify(sol Solution) error {
	if sol.Algorithm != Algorithm || !isHex64(sol.Challenge) || !isHex64(sol.Signature) ||
		sol.Salt == "" || len(sol.Salt) > maxSaltLen || sol.Number < 0 || sol.Number > MaxNumber {
		return ErrMalformed
	}
	if !hmac.Equal([]byte(s.sign(sol.Challenge)), []byte(sol.Signature)) {
		return ErrSignature
	}
	if !hmac.Equal([]byte(Hash(sol.Salt, sol.Number)), []byte(sol.Challenge)) {
		return ErrWrong
	}
	expires, issued, err := parseSalt(sol.Salt)
	if err != nil {
		return err
	}
	now := s.now()
	if !now.Before(expires) {
		return ErrExpired
	}
	if now.Sub(issued) < MinAge {
		return ErrTooFast
	}
	return s.seen.use(sol.Challenge, expires, now)
}

// seenSet is the single use record: a map with a min-heap by expiry. A full set refuses and
// never forgets an unexpired entry.
type seenSet struct {
	mu    sync.Mutex
	max   int
	used  map[string]time.Time
	order expiryHeap
}

type seenEntry struct {
	id      string
	expires time.Time
}

type expiryHeap []seenEntry

func (h expiryHeap) Len() int           { return len(h) }
func (h expiryHeap) Less(i, j int) bool { return h[i].expires.Before(h[j].expires) }
func (h expiryHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *expiryHeap) Push(x any) {
	e, _ := x.(seenEntry) // only use pushes, always a seenEntry
	*h = append(*h, e)
}

func (h *expiryHeap) Pop() any {
	old := *h
	last := len(old) - 1
	e := old[last]
	old[last] = seenEntry{}
	*h = old[:last]
	return e
}

func (m *seenSet) use(id string, expires, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for len(m.order) > 0 && !now.Before(m.order[0].expires) {
		e, _ := heap.Pop(&m.order).(seenEntry) // the heap holds seenEntry only
		delete(m.used, e.id)
	}
	if _, ok := m.used[id]; ok {
		return ErrReplay
	}
	if len(m.used) >= m.max {
		return ErrBusy
	}
	m.used[id] = expires
	heap.Push(&m.order, seenEntry{id: id, expires: expires})
	return nil
}
