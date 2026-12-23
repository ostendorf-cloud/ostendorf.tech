// SPDX-License-Identifier: Apache-2.0

package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestVersionNeedsNoConfiguration(t *testing.T) {
	t.Parallel()
	for _, arg := range []string{"version", "--version"} {
		out, err := exec.CommandContext(t.Context(), "go", "run", ".", arg).Output()
		if err != nil {
			t.Fatalf("go run . %s: %v", arg, err)
		}
		if got := string(out); !strings.HasPrefix(got, "api dev (") {
			t.Errorf("%s printed %q", arg, got)
		}
	}
}

func TestStartFailsWithoutConfiguration(t *testing.T) {
	t.Parallel()
	cmd := exec.CommandContext(t.Context(), "go", "run", ".")
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "GOCACHE=" + os.Getenv("GOCACHE")}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("started without OPERATOR_NAME: %s", out)
	}
	if !strings.Contains(string(out), "OPERATOR_NAME") {
		t.Errorf("error does not name the variable: %s", out)
	}
}

func TestHealthcheck(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	if err := healthcheck(":" + port); err != nil {
		t.Errorf("healthcheck of a live server: %v", err)
	}
	srv.Close()
	if err := healthcheck(":" + port); err == nil {
		t.Error("healthcheck of a closed port passed")
	}
	if err := healthcheck("nonsense"); err == nil {
		t.Error("healthcheck of a bad address passed")
	}
}
