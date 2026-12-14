package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/is-equal/ehttp"
	"github.com/is-equal/ehttp/internal/hook"
	"github.com/is-equal/ehttp/internal/requestid"
)

// RequestIdOption changes the behavior of RequestId.
type RequestIdOption func(*requestIdConfig)

type requestIdConfig struct {
	header string // the header of a trusted proxy; "" trusts no incoming id
}

// RequestIdFromProxy keeps the id that a trusted proxy (ehttp.WithTrustedProxies)
// sends in the header name, for example "X-Request-Id". The id from any other
// peer is ignored with a debug log. Without WithTrustedProxies no peer is
// trusted, so the id is always new, and Development logs a warning. The proxy
// must overwrite the header of the client: a proxy that passes it through
// lets the client choose its id.
// For "X-Cloud-Trace-Context" (Google Cloud load balancers), the value is
// "TRACE_ID/SPAN_ID;o=OPTIONS", and the id is TRACE_ID: 32 hexadecimal
// characters, not all zero. An invalid name panics at boot.
func RequestIdFromProxy(name string) RequestIdOption {
	if !validHeaderName(name) {
		hook.BootPanic("RequestIdFromProxy", "header name "+strconv.Quote(name), "a header name is a token (RFC 9110 §5.1)",
			`pass a header name such as "X-Request-Id" or "X-Cloud-Trace-Context"`)
	}

	return func(cfg *requestIdConfig) { cfg.header = http.CanonicalHeaderKey(name) }
}

// RequestId gives each request an id. It sets the X-Request-Id header of the
// request, which the request logger (req.Logger) reads, and of the response.
//
// By default it makes a new id (a UUIDv4) for each request and ignores an
// X-Request-Id from the client, because a client can choose the id of its
// requests in the logs. RequestIdFromProxy keeps the id of a trusted proxy. An
// incoming id is kept only when it has 1 to 128 characters, all in
// [A-Za-z0-9._-]; else a new id replaces it.
func RequestId(opts ...RequestIdOption) ehttp.MiddlewareHandlerFunc {
	var cfg requestIdConfig

	for _, apply := range opts {
		apply(&cfg)
	}

	return func(next ehttp.Handler) ehttp.HandlerFunc {
		return func(res *ehttp.ResponseWriter, req *ehttp.Request) {
			rid := cfg.incomingID(req)
			if rid == "" {
				rid = uuid.New().String()
			}

			// The logger of the request (req.Logger) reads the id from here.
			req.Request.Header.Set(ehttp.HeaderXRequestID, rid)
			res.Own(ehttp.HeaderXRequestID, rid)

			next.ServeHTTP(res, req)
		}
	}
}

// incomingID returns the valid id that a trusted proxy sent, or "".
func (cfg requestIdConfig) incomingID(req *ehttp.Request) string {
	if cfg.header == "" {
		return ""
	}

	v := req.Header(cfg.header)
	if v == "" {
		return ""
	}

	if !hook.TrustedPeer(req) {
		hook.LogIgnoredProxyID(req, cfg.header)

		return ""
	}

	if cfg.header == ehttp.HeaderXCloudTraceContext {
		v = cloudTraceID(v)
	}

	if !requestid.Valid(v) {
		return ""
	}

	return v
}

// cloudTraceID returns the TRACE_ID of an X-Cloud-Trace-Context value
// "TRACE_ID/SPAN_ID;o=OPTIONS", or "" when it is not 32 hexadecimal
// characters or is all zero (an invalid trace ID, W3C Trace Context §3.2.2.3).
func cloudTraceID(v string) string {
	id, _, _ := strings.Cut(v, "/")
	id, _, _ = strings.Cut(id, ";")

	if len(id) != 32 || strings.Trim(id, "0") == "" {
		return ""
	}

	for i := 0; i < len(id); i++ {
		c := id[i]
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' {
			continue
		}

		return ""
	}

	return id
}

// validHeaderName reports whether name is a token (RFC 9110 §5.6.2).
func validHeaderName(name string) bool {
	if name == "" {
		return false
	}

	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0 {
			continue
		}

		return false
	}

	return true
}
