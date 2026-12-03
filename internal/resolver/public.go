/*
Copyright 2026 DarkCityLab.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package resolver

import (
	"net"
	"strings"
)

// reservedSuffixes are TLDs and domain suffixes that never resolve on the
// public internet: RFC 6761/6762/8375 special-use names, overlay-network
// pseudo-TLDs, and the pseudo-TLDs commonly used for private/home networks.
// A host equal to one of these, or ending in "."+suffix, is not reachable from
// UptimeRobot's public vantage point.
var reservedSuffixes = []string{
	"localhost",
	"local",
	"localdomain",
	"home.arpa",
	"lan",
	"home",
	"corp",
	"internal",
	"intranet",
	"private",
	"test",
	"example",
	"invalid",
	"onion",
	"i2p",
}

// nonGlobalCIDRs are IANA special-purpose IPv4 ranges that are NOT globally
// reachable yet are reported as global-unicast and non-private by the net
// package, so IsGlobalUnicast()/IsPrivate() alone would wrongly accept them:
// shared CGNAT space (RFC 6598), benchmarking (RFC 2544), and the TEST-NET
// documentation ranges (RFC 5737).
var nonGlobalCIDRs = func() []*net.IPNet {
	nets := make([]*net.IPNet, 0, 5)
	for _, cidr := range []string{
		"100.64.0.0/10",   // RFC 6598 shared address space (CGNAT)
		"198.18.0.0/15",   // RFC 2544 benchmarking
		"192.0.2.0/24",    // RFC 5737 TEST-NET-1
		"198.51.100.0/24", // RFC 5737 TEST-NET-2
		"203.0.113.0/24",  // RFC 5737 TEST-NET-3
	} {
		if _, n, err := net.ParseCIDR(cidr); err == nil {
			nets = append(nets, n)
		}
	}
	return nets
}()

// IsPubliclyRoutable reports whether host could be reached from the public
// internet, and therefore is worth handing to UptimeRobot. It is a static,
// network-free classifier: a live DNS lookup is deliberately avoided because
// the operator runs in-cluster where split-horizon DNS gives misleading answers
// and non-deterministic results would make monitors flap between reconciles.
//
// A host is treated as NOT publicly routable when it is empty, a wildcard, a
// single-label name, "localhost", an IP literal in a private/loopback/
// link-local/unspecified/multicast or IANA special-purpose (CGNAT,
// benchmarking, documentation) range, or ends in a reserved suffix (e.g.
// .lan, .local, .internal, .home.arpa).
func IsPubliclyRoutable(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	h = strings.TrimSuffix(h, ".") // drop the FQDN root dot, if any
	if h == "" {
		return false
	}

	// Wildcards cannot form a concrete, monitorable URL.
	if strings.Contains(h, "*") {
		return false
	}

	// IP literals: only globally routable unicast addresses qualify. The net
	// predicates still accept IANA special-purpose ranges that are not globally
	// reachable, so those are rejected explicitly.
	if ip := net.ParseIP(h); ip != nil {
		if !ip.IsGlobalUnicast() || ip.IsPrivate() {
			return false
		}
		for _, n := range nonGlobalCIDRs {
			if n.Contains(ip) {
				return false
			}
		}
		return true
	}

	// A single-label name (no dot) is never a public FQDN.
	if !strings.Contains(h, ".") {
		return false
	}

	for _, suffix := range reservedSuffixes {
		if h == suffix || strings.HasSuffix(h, "."+suffix) {
			return false
		}
	}

	return true
}
