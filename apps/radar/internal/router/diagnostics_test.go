package router

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/mikrotik"
	"github.com/avatar-workshop/radar/internal/model"
)

// AV-016 — connection failures must say what failed and what the operator can do, without
// implying RADAR made a configuration change.

func diagnoseServer(t *testing.T, status int, body string) ConnectivityDiagnosis {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	client, err := mikrotik.NewClient(mikrotik.ClientConfig{BaseURL: srv.URL, Username: "u", Password: "p", Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	_, err = client.FetchDHCPLeases(context.Background())
	if err == nil {
		t.Fatalf("expected an error for HTTP %d", status)
	}
	return Diagnose(err)
}

func TestDiagnoseHTTPStatusCodes(t *testing.T) {
	cases := []struct {
		status int
		stage  string
		want   string
	}{
		{401, "auth", "rejected the username or password"},
		{403, "auth", "not permitted"},
		{404, "rest", "not found"},
		{500, "routeros", "internal error"},
	}
	for _, tc := range cases {
		diag := diagnoseServer(t, tc.status, "denied")
		if diag.Stage != tc.stage {
			t.Errorf("HTTP %d stage = %q, want %q (summary %q)", tc.status, diag.Stage, tc.stage, diag.Summary)
		}
		if !strings.Contains(diag.Summary, tc.want) {
			t.Errorf("HTTP %d summary = %q, want it to contain %q", tc.status, diag.Summary, tc.want)
		}
		if diag.Guidance == "" {
			t.Errorf("HTTP %d produced no guidance", tc.status)
		}
	}
}

func TestDiagnoseHTMLInsteadOfJSON(t *testing.T) {
	diag := diagnoseServer(t, 200, "<html><body>RouterOS</body></html>")
	if !strings.Contains(diag.Summary, "non-JSON") {
		t.Fatalf("summary = %q, want a non-JSON explanation", diag.Summary)
	}
	if diag.Guidance == "" {
		t.Fatal("no guidance for a non-JSON response")
	}
}

func TestDiagnoseConnectionRefused(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()

	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err == nil {
		conn.Close()
		t.Skip("port remained open after close; cannot provoke a refusal")
	}
	diag := Diagnose(err)
	if diag.Stage != "tcp" || !strings.Contains(diag.Summary, "refused") {
		t.Fatalf("diagnosis = %+v, want a refused connection", diag)
	}
	if !strings.Contains(diag.Guidance, "www") {
		t.Fatalf("guidance = %q, want it to mention the RouterOS www service", diag.Guidance)
	}
}

func collectorForServer(t *testing.T, srv *httptest.Server) Collector {
	t.Helper()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	port, _ := strconv.Atoi(u.Port())
	collector, err := NewCollector(model.RouterProfile{
		Name:            "lab",
		Vendor:          "mikrotik",
		Host:            u.Hostname(),
		Protocol:        "http",
		Port:            port,
		Username:        "operator",
		PollIntervalSec: 60,
	}, "secret")
	if err != nil {
		t.Fatalf("new collector: %v", err)
	}
	return collector
}

func TestCollectorTestConnectionReportsAuthFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	result := collectorForServer(t, srv).TestConnection(context.Background())
	if result.OK || !result.Reachable {
		t.Fatalf("result = %+v, want reachable but not OK", result)
	}
	if result.Stage != "auth" || result.Guidance == "" {
		t.Fatalf("result = %+v, want auth stage with guidance", result)
	}
}

func TestCollectorTestConnectionReportsUnreachable(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()

	collector, err := NewCollector(model.RouterProfile{
		Name:            "offline",
		Vendor:          "mikrotik",
		Host:            "127.0.0.1",
		Protocol:        "http",
		Port:            port,
		PollIntervalSec: 60,
	}, "")
	if err != nil {
		t.Fatalf("new collector: %v", err)
	}
	result := collector.TestConnection(context.Background())
	if result.OK || result.Reachable {
		t.Fatalf("result = %+v, want unreachable", result)
	}
	if result.Stage == "" || result.Guidance == "" {
		t.Fatalf("result = %+v, want stage and guidance", result)
	}
}
