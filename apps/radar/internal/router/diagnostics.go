package router

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"strings"
	"syscall"

	"github.com/avatar-workshop/radar/internal/mikrotik"
)

// ConnectivityDiagnosis turns a connection error into an operator-facing explanation.
// Stage is one of tcp, tls, auth, rest, routeros, unknown.
type ConnectivityDiagnosis struct {
	Stage    string `json:"stage"`
	Summary  string `json:"summary"`
	Guidance string `json:"guidance"`
}

// Diagnose classifies a router connection error. It performs no network I/O and never
// proposes write operations: every guidance string is a read-only next step.
func Diagnose(err error) ConnectivityDiagnosis {
	if err == nil {
		return ConnectivityDiagnosis{Stage: "unknown", Summary: "no error"}
	}

	var statusErr *mikrotik.HTTPStatusError
	if errors.As(err, &statusErr) {
		return diagnoseHTTPStatus(statusErr)
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return ConnectivityDiagnosis{
			Stage:    "tcp",
			Summary:  "connection timed out",
			Guidance: "The router did not answer in time. Verify the IP/port, that the router's input firewall accepts this host, and that a route to the router exists.",
		}
	}
	if errors.Is(err, syscall.ECONNREFUSED) || strings.Contains(strings.ToLower(err.Error()), "actively refused") || strings.Contains(strings.ToLower(err.Error()), "connection refused") {
		return ConnectivityDiagnosis{
			Stage:    "tcp",
			Summary:  "connection refused",
			Guidance: "The host is reachable but nothing is listening on this port. Enable RouterOS /ip/service www (HTTP) or www-ssl (HTTPS), or correct the port.",
		}
	}

	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return ConnectivityDiagnosis{
			Stage:    "tcp",
			Summary:  fmt.Sprintf("host %q could not be resolved", dnsErr.Name),
			Guidance: "Use the router's IP address, or fix DNS resolution on the RADAR host.",
		}
	}

	var unknownAuthority x509.UnknownAuthorityError
	if errors.As(err, &unknownAuthority) {
		return ConnectivityDiagnosis{
			Stage:    "tls",
			Summary:  "TLS certificate is not trusted",
			Guidance: "RouterOS uses a self-signed certificate by default. Import a trusted certificate on the router, or connect over HTTP on a trusted management network.",
		}
	}
	var hostnameErr x509.HostnameError
	if errors.As(err, &hostnameErr) {
		return ConnectivityDiagnosis{
			Stage:    "tls",
			Summary:  "TLS certificate does not match the router host",
			Guidance: "Reach the router through the name on its certificate, or reissue the certificate with this address as a subject alternative name.",
		}
	}
	var recordErr tls.RecordHeaderError
	if errors.As(err, &recordErr) {
		return ConnectivityDiagnosis{
			Stage:    "tls",
			Summary:  "the server answered TLS with a non-TLS response",
			Guidance: "The configured protocol does not match the router service. Use http for the www service and https for www-ssl.",
		}
	}

	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return ConnectivityDiagnosis{
			Stage:    "tcp",
			Summary:  "connection timed out",
			Guidance: "Check the router's address, management network, and input firewall rules.",
		}
	}

	return ConnectivityDiagnosis{
		Stage:    "unknown",
		Summary:  err.Error(),
		Guidance: "Check RADAR's router logs and verify the router's REST API service settings.",
	}
}

func diagnoseHTTPStatus(statusErr *mikrotik.HTTPStatusError) ConnectivityDiagnosis {
	switch statusErr.StatusCode {
	case 401:
		return ConnectivityDiagnosis{
			Stage:    "auth",
			Summary:  "RouterOS rejected the username or password (HTTP 401)",
			Guidance: "Re-enter the router username and password. The account must be enabled and allowed to use the HTTP/HTTPS service.",
		}
	case 403:
		return ConnectivityDiagnosis{
			Stage:    "auth",
			Summary:  "the router account is authenticated but not permitted (HTTP 403)",
			Guidance: "Assign the router user a group with read access to /ip/dhcp-server/lease and /ip/dns/cache. RADAR performs read-only requests.",
		}
	case 404:
		return ConnectivityDiagnosis{
			Stage:    "rest",
			Summary:  "REST endpoint not found (HTTP 404)",
			Guidance: "The RouterOS REST API exists in RouterOS v7 and later and requires the HTTP/HTTPS service. Confirm the firmware version in /system/resource/print on the router.",
		}
	}
	if statusErr.StatusCode >= 500 {
		return ConnectivityDiagnosis{
			Stage:    "routeros",
			Summary:  fmt.Sprintf("the router reported an internal error (HTTP %d)", statusErr.StatusCode),
			Guidance: "Inspect the router's log for the failing REST request; RADAR made no configuration change.",
		}
	}
	return ConnectivityDiagnosis{
		Stage:    "rest",
		Summary:  fmt.Sprintf("RouterOS returned HTTP %d", statusErr.StatusCode),
		Guidance: "Verify the router's HTTP/HTTPS service configuration and the configured protocol/port pair.",
	}
}
