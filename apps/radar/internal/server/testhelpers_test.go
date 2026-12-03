package server

import (
	"io"
	"net/http"
	"net/http/httptest"
)

// localRequest builds a request that looks like a direct connection from the operator's
// machine. Before setup the daemon only allows unauthenticated access in this context.
func localRequest(method, target string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, target, body)
	req.RemoteAddr = "127.0.0.1:12345"
	return req
}

// proxiedRequest builds a request that arrived through a reverse proxy from a remote
// client. The daemon must not treat it as a local operator.
func proxiedRequest(method, target string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, target, body)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("X-Forwarded-For", "203.0.113.7")
	return req
}

// remoteRequest builds a request that arrived directly from a non-loopback address.
func remoteRequest(method, target string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, target, body)
	req.RemoteAddr = "198.51.100.9:40000"
	return req
}
