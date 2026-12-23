// SPDX-License-Identifier: Apache-2.0

// Package clientip finds the address of the client of a request. The TCP peer is the
// client, unless the peer is a trusted proxy: then the right-most entry of X-Forwarded-For
// that is not a trusted proxy is. A header from any other peer is ignored, so a client
// cannot forge its address.
package clientip

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// maxHops bounds how many X-Forwarded-For entries are read.
const maxHops = 32

// Resolver finds client addresses.
type Resolver struct {
	trusted []netip.Prefix
}

// NewResolver returns a resolver that trusts the given proxies.
func NewResolver(trusted []netip.Prefix) *Resolver {
	return &Resolver{trusted: trusted}
}

// Resolve returns the address of the client. It is the zero Addr when the peer address is unreadable.
func (r *Resolver) Resolve(req *http.Request) netip.Addr {
	peer, ok := parseHostAddr(req.RemoteAddr)
	if !ok || !r.trusts(peer) {
		return peer
	}
	var entries []string
	for _, line := range req.Header.Values("X-Forwarded-For") {
		entries = append(entries, strings.Split(line, ",")...)
	}
	client := peer
	for i, hops := len(entries)-1, 0; i >= 0 && hops < maxHops; i, hops = i-1, hops+1 {
		addr, ok := parseHostAddr(entries[i])
		if !ok {
			break
		}
		client = addr
		if !r.trusts(addr) {
			break
		}
	}
	return client
}

func (r *Resolver) trusts(addr netip.Addr) bool {
	for _, p := range r.trusted {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

func parseHostAddr(s string) (netip.Addr, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return netip.Addr{}, false
	}
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return normalize(ap.Addr()), true
	}
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}
	addr, err := netip.ParseAddr(strings.Trim(s, "[]"))
	if err != nil {
		return netip.Addr{}, false
	}
	return normalize(addr), true
}

func normalize(a netip.Addr) netip.Addr { return a.Unmap().WithZone("") }

// ParseCIDRs reads a comma separated list of addresses and CIDR prefixes. An entry with a
// prefix length of 0 is refused, because it would trust every address. No error quotes the value.
func ParseCIDRs(raw string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	position := 0
	for entry := range strings.SplitSeq(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		position++
		if strings.Contains(entry, "/") {
			p, err := netip.ParsePrefix(entry)
			if err != nil {
				return nil, fmt.Errorf("clientip: trusted proxy entry %d is not a CIDR prefix such as 10.0.0.0/8 (the value is not shown)", position)
			}
			if p.Bits() == 0 {
				return nil, errors.New("clientip: trusted proxy entry " + fmt.Sprint(position) + " covers every address, list the proxies only (the value is not shown)")
			}
			out = append(out, p.Masked())
			continue
		}
		a, err := netip.ParseAddr(entry)
		if err != nil {
			return nil, fmt.Errorf("clientip: trusted proxy entry %d is not an IP address such as 10.0.0.1 (the value is not shown)", position)
		}
		a = normalize(a)
		out = append(out, netip.PrefixFrom(a, a.BitLen()))
	}
	return out, nil
}

// Key is the rate limit key of an address: the address, or for IPv6 its /64.
func Key(a netip.Addr) string {
	a = a.Unmap()
	if !a.IsValid() {
		return "invalid"
	}
	if a.Is6() {
		p, err := a.Prefix(64)
		if err != nil {
			return "invalid"
		}
		return p.String()
	}
	return a.String()
}
