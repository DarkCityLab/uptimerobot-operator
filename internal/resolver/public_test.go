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

import "testing"

func TestIsPubliclyRoutable(t *testing.T) {
	cases := []struct {
		host string
		want bool
	}{
		// Public FQDNs.
		{"grafana.ogizhelev.com", true},
		{"example.com", true},
		{"a.b.c.example.org", true},
		{"grafana.ogizhelev.com.", true}, // trailing root dot
		{"Grafana.Example.COM", true},    // case-insensitive
		{"  example.com  ", true},        // trimmed

		// Reserved / private suffixes.
		{"grafana.lan", false},
		{"svc.local", false},
		{"app.internal", false},
		{"db.intranet", false},
		{"thing.corp", false},
		{"nas.home", false},
		{"printer.home.arpa", false},
		{"box.localdomain", false},
		{"x.private", false},
		{"foo.test", false},
		{"foo.invalid", false},
		{"foo.example", false},
		{"abcd.onion", false},

		// Single-label and localhost.
		{"localhost", false},
		{"my-svc", false},
		{"", false},
		{"   ", false},

		// Wildcards.
		{"*.example.com", false},
		{"*", false},

		// IP literals.
		{"8.8.8.8", true},              // public IPv4
		{"1.1.1.1", true},              // public IPv4
		{"10.0.0.5", false},            // RFC1918
		{"192.168.1.20", false},        // RFC1918
		{"172.16.0.1", false},          // RFC1918
		{"127.0.0.1", false},           // loopback
		{"169.254.1.1", false},         // link-local
		{"0.0.0.0", false},             // unspecified
		{"100.64.0.1", false},          // RFC6598 CGNAT shared space
		{"198.18.0.1", false},          // RFC2544 benchmarking
		{"192.0.2.1", false},           // RFC5737 TEST-NET-1 (documentation)
		{"198.51.100.1", false},        // RFC5737 TEST-NET-2 (documentation)
		{"203.0.113.9", false},         // RFC5737 TEST-NET-3 (documentation)
		{"2606:4700:4700::1111", true}, // public IPv6
		{"::1", false},                 // loopback IPv6
		{"fd00::1", false},             // IPv6 ULA (private)
		{"fe80::1", false},             // IPv6 link-local
	}

	for _, tc := range cases {
		if got := IsPubliclyRoutable(tc.host); got != tc.want {
			t.Errorf("IsPubliclyRoutable(%q) = %v, want %v", tc.host, got, tc.want)
		}
	}
}
