// Copyright IBM Corp. 2013, 2026
// SPDX-License-Identifier: MPL-2.0

package communicator

import (
	"net/http"
	"runtime"
	"testing"
)

func TestSetNoProxyBypassesProxy(t *testing.T) {
	tests := []struct {
		name  string
		lower string
		upper string
		// a host the environment already bypassed
		bypassed string
	}{
		{name: "neither set"},
		{name: "uppercase only", upper: "example.com", bypassed: "example.com"},
		{name: "lowercase only", lower: "example.com", bypassed: "example.com"},
		{name: "both set", lower: "example.com", upper: "example.org", bypassed: "example.com"},
		{name: "another address ends with the target", upper: "110.0.0.1:5986"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Windows environment names are case-insensitive.
			if runtime.GOOS == "windows" && tc.lower != "" && tc.upper != "" {
				t.Skip("no_proxy and NO_PROXY are one variable on Windows")
			}
			t.Setenv("REQUEST_METHOD", "")
			t.Setenv("http_proxy", "")
			t.Setenv("HTTP_PROXY", "http://proxy.invalid:3128")
			// Clear both first: on Windows, setting one sets the other.
			t.Setenv("no_proxy", "")
			t.Setenv("NO_PROXY", "")
			if tc.lower != "" {
				t.Setenv("no_proxy", tc.lower)
			}
			if tc.upper != "" {
				t.Setenv("NO_PROXY", tc.upper)
			}

			if err := setNoProxy("10.0.0.1", 5986); err != nil {
				t.Fatalf("setNoProxy: %s", err)
			}

			assertProxied(t, "http://10.0.0.1:5986/wsman", false)
			assertProxied(t, "http://10.0.0.2:5986/wsman", true)
			if tc.bypassed != "" {
				assertProxied(t, "http://"+tc.bypassed+"/", false)
			}
		})
	}
}

func assertProxied(t *testing.T, target string, want bool) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, target, nil)
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := RefreshProxyFromEnvironment(req)
	if err != nil {
		t.Fatal(err)
	}
	if got := proxy != nil; got != want {
		t.Errorf("%s: proxied = %t, want %t", target, got, want)
	}
}
