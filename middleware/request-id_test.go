package middleware_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/is-equal/ehttp"
	"github.com/is-equal/ehttp/internal/ehttptest"
	"github.com/is-equal/ehttp/internal/fixtures"
	"github.com/is-equal/ehttp/middleware"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

var bUUIDv4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestRequestId(t *testing.T) {
	t.Parallel()

	t.Run("generates a UUIDv4 when absent", func(t *testing.T) {
		t.Parallel()

		rec := ehttptest.Do(fixtures.Handler(fixtures.OK, middleware.RequestId()), fixtures.Req("GET", "/x"))
		id := rec.Header().Get("X-Request-Id")

		ehttptest.Eq(t, "middleware contract", rec.Code, 200)
		ehttptest.True(t, "RFC 9562 §5.4", bUUIDv4.MatchString(id), "generated id %q is not a UUIDv4", id)
	})

	t.Run("each request gets its own id", func(t *testing.T) {
		t.Parallel()

		h := fixtures.Handler(fixtures.OK, middleware.RequestId())
		a := ehttptest.Do(h, fixtures.Req("GET", "/x")).Header().Get("X-Request-Id")
		b := ehttptest.Do(h, fixtures.Req("GET", "/x")).Header().Get("X-Request-Id")

		ehttptest.True(t, "middleware contract", a != "" && a != b, "ids %q and %q", a, b)
	})

	t.Run("ignores the id of the client", func(t *testing.T) {
		t.Parallel()

		var seen string
		h := fixtures.Handler(func(res *ehttp.ResponseWriter, req *ehttp.Request) {
			seen = req.Header("X-Request-Id")
			res.String("ok")
		}, middleware.RequestId())

		rec := ehttptest.Do(h, fixtures.Req("GET", "/x", "X-Request-Id", "trace-123_abc.4"))
		id := rec.Header().Get("X-Request-Id")

		ehttptest.True(t, "a client cannot choose the id of its request", bUUIDv4.MatchString(id), "response id %q", id)
		ehttptest.Eq(t, "the request carries the new id for req.Logger", seen, id)
	})

	t.Run("calls next and keeps its response", func(t *testing.T) {
		t.Parallel()

		rec := ehttptest.Do(fixtures.Handler(fixtures.Status(201, "made"), middleware.RequestId()), fixtures.Req("GET", "/x"))

		ehttptest.Eq(t, "middleware contract", rec.Code, 201)
		ehttptest.Eq(t, "middleware contract", rec.Body.String(), "made")
		ehttptest.True(t, "middleware contract", rec.Header().Get("X-Request-Id") != "", "no id on a 201")
	})

	t.Run("handler running after it can see the id on the response", func(t *testing.T) {
		t.Parallel()

		var seen string
		h := fixtures.Handler(func(res *ehttp.ResponseWriter, req *ehttp.Request) {
			seen = res.Header().Get("X-Request-Id")
			res.String("ok")
		}, middleware.RequestId())

		rec := ehttptest.Do(h, fixtures.Req("GET", "/x"))

		ehttptest.True(t, "middleware order", seen != "" && seen == rec.Header().Get("X-Request-Id"), "seen %q", seen)
	})
}

// bProxyIP is the peer address of fixtures.Req (httptest.NewRequest).
const bProxyIP = "192.0.2.1"

// bProxyHandler serves fixtures.OK on GET /x with RequestId, on a server that
// trusts the proxies.
func bProxyHandler(header string, proxies ...string) http.Handler {
	s := ehttp.NewServer(ehttp.WithTrustedProxies(proxies...))
	s.GET("/x", fixtures.OK, middleware.RequestId(middleware.RequestIdFromProxy(header)))

	return s
}

// bValidID is the rule for an incoming id: it is kept only when
// it has 1 to 128 characters, all in [A-Za-z0-9._-].
var bValidID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// The id of a trusted proxy is echoed back, so its length and charset are
// limited too. An id that breaks the rule is replaced by a generated one that
// follows the same rule.
func TestRequestIdFromProxyChecksTheId(t *testing.T) {
	t.Parallel()

	h := bProxyHandler("X-Request-Id", bProxyIP)

	t.Run("a valid 128-character id is kept", func(t *testing.T) {
		t.Parallel()

		id := strings.Repeat("aZ09._-", 19)[:128]
		rec := ehttptest.Do(h, fixtures.Req("GET", "/x", "X-Request-Id", id))

		ehttptest.Eq(t, "a valid id (1 to 128 characters of [A-Za-z0-9._-]) is kept", rec.Header().Get("X-Request-Id"), id)
	})

	t.Run("replaces an empty id", func(t *testing.T) {
		t.Parallel()

		rec := ehttptest.Do(h, fixtures.Req("GET", "/x", "X-Request-Id", ""))
		got := rec.Header().Get("X-Request-Id")

		ehttptest.True(t, "the response id has 1 to 128 characters", bValidID.MatchString(got), "response id %q breaks the rule", got)
	})

	tests := []struct{ name, id string }{
		{"129 characters", strings.Repeat("a", 129)},
		{"1000 characters", strings.Repeat("a", 1000)},
		{"100000 characters", strings.Repeat("a", 100_000)},
		{"space", "a b"},
		{"slash", "a/b"},
		{"colon", "a:b"},
		{"percent", "a%20b"},
		{"markup", "<script>alert(1)</script>"},
		{"carriage return", "a\rb"},
		{"line feed", "a\nb"},
		{"non-ASCII", "id-é世"},
	}

	for _, tt := range tests {
		t.Run("replaces "+tt.name, func(t *testing.T) {
			t.Parallel()

			rec := ehttptest.Do(h, fixtures.Req("GET", "/x", "X-Request-Id", tt.id))
			got := rec.Header().Get("X-Request-Id")

			ehttptest.True(t, "an invalid id is replaced", got != tt.id, "invalid id echoed back unchanged (len %d)", len(got))
			ehttptest.True(t, "the new id follows the same rule", bValidID.MatchString(got), "response id %q breaks the rule", got)
		})
	}
}

// Only the peer decides whether the header is trusted: any client can send it.
func TestRequestIdFromProxyIgnoresAnUntrustedPeer(t *testing.T) {
	t.Parallel()

	for name, h := range map[string]http.Handler{
		"another proxy is trusted": bProxyHandler("X-Request-Id", "10.0.0.1"),
		"no proxy is trusted":      bProxyHandler("X-Request-Id"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			rec := ehttptest.Do(h, fixtures.Req("GET", "/x", "X-Request-Id", "forged-id"))
			id := rec.Header().Get("X-Request-Id")

			ehttptest.True(t, "the id of an untrusted peer is replaced", bUUIDv4.MatchString(id), "response id %q", id)
		})
	}
}

func TestRequestIdFromProxyUsesTheConfiguredHeader(t *testing.T) {
	t.Parallel()

	rec := ehttptest.Do(bProxyHandler("x-correlation-id", bProxyIP), fixtures.Req("GET", "/x", "X-Correlation-Id", "lb-42", "X-Request-Id", "other"))

	ehttptest.Eq(t, "the id comes from the configured header", rec.Header().Get("X-Request-Id"), "lb-42")
}

// Google Cloud load balancers send "X-Cloud-Trace-Context: TRACE_ID/SPAN_ID;o=1".
// The id is TRACE_ID, 32 hexadecimal characters that are not all zero.
func TestRequestIdFromProxyTakesTheCloudTraceID(t *testing.T) {
	t.Parallel()

	const trace = "105445aa7843bc8bf206b12000100000"

	h := bProxyHandler("X-Cloud-Trace-Context", bProxyIP)

	for _, value := range []string{trace + "/1;o=1", trace + "/0", trace + ";o=0", trace} {
		t.Run("keeps the trace ID of "+value, func(t *testing.T) {
			t.Parallel()

			rec := ehttptest.Do(h, fixtures.Req("GET", "/x", "X-Cloud-Trace-Context", value))

			ehttptest.Eq(t, "Google Cloud trace context: the id is TRACE_ID", rec.Header().Get("X-Request-Id"), trace)
		})
	}

	for name, value := range map[string]string{
		"a short trace ID":    trace[:31] + "/1;o=1",
		"a long trace ID":     trace + "0/1;o=1",
		"a non-hex trace ID":  strings.Repeat("g", 32) + "/1;o=1",
		"an all-zero ID":      strings.Repeat("0", 32) + "/1;o=1",
		"an empty trace ID":   "/1;o=1",
		"a request id format": "abc-123",
	} {
		t.Run("replaces "+name, func(t *testing.T) {
			t.Parallel()

			rec := ehttptest.Do(h, fixtures.Req("GET", "/x", "X-Cloud-Trace-Context", value))
			id := rec.Header().Get("X-Request-Id")

			ehttptest.True(t, "an invalid trace ID is replaced", bUUIDv4.MatchString(id), "response id %q", id)
		})
	}
}

func TestRequestIdFromProxyInvalidHeaderName(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"", "X Request Id", "X-Request-Id:", "X-Id\r\n"} {
		msg := bootMessage(func() { middleware.RequestIdFromProxy(name) })

		ehttptest.True(t, "RFC 9110 §5.1: a field name is a token", strings.HasPrefix(msg, "ehttp: header name "), "message %q", msg)
		ehttptest.True(t, "DX message: fix part", strings.Contains(msg, ". Fix: "), "message %q has no Fix part", msg)
	}
}

// A server with no trusted proxy never keeps the id of RequestIdFromProxy.
// That is a configuration mistake, so Development warns with the fix.
func TestRequestIdFromProxyWarnsWithoutTrustedProxiesInDevelopment(t *testing.T) {
	t.Parallel()

	const msg = "ehttp: RequestIdFromProxy ignored the header, because the server has no trusted proxy"

	serve := func(mode ehttp.Mode, proxies ...string) *observer.ObservedLogs {
		logger, logs := fixtures.ObservedLogger()
		s := ehttp.NewServer(ehttp.WithLogger(logger), ehttp.WithMode(mode), ehttp.WithTrustedProxies(proxies...))
		s.GET("/x", fixtures.OK, middleware.RequestId(middleware.RequestIdFromProxy("X-Request-Id")))

		ehttptest.Do(s, fixtures.Req("GET", "/x", "X-Request-Id", "lb-42"))

		return logs
	}

	t.Run("Development with no trusted proxy warns", func(t *testing.T) {
		t.Parallel()

		got := serve(ehttp.Development).FilterMessage(msg).FilterLevelExact(zap.WarnLevel).All()
		if len(got) != 1 {
			t.Fatalf("[Development warns about RequestIdFromProxy without WithTrustedProxies] got %d warnings, want 1", len(got))
		}

		ehttptest.Eq(t, "the warning names the header", got[0].ContextMap()["header"], any("X-Request-Id"))
		ehttptest.True(t, "the warning gives the fix", strings.Contains(got[0].ContextMap()["fix"].(string), "WithTrustedProxies"), "fix = %v", got[0].ContextMap()["fix"])
	})

	t.Run("Development with a trusted proxy and another peer does not warn", func(t *testing.T) {
		t.Parallel()

		logs := serve(ehttp.Development, "10.0.0.0/8")
		ehttptest.Eq(t, "an untrusted peer is normal traffic", logs.FilterMessage(msg).Len(), 0)
		ehttptest.Eq(t, "the debug log stays", logs.FilterMessage("ehttp: ignored forwarded header").Len(), 1)
	})

	t.Run("Production with no trusted proxy does not warn", func(t *testing.T) {
		t.Parallel()

		ehttptest.Eq(t, "no warning", serve(ehttp.Production).FilterMessage(msg).Len(), 0)
	})
}

// Without WithTrustedProxies no peer is trusted, so the header is always
// ignored. The debug log of an ignored X-Forwarded-* header shows it.
func TestRequestIdFromProxyLogsAnIgnoredHeader(t *testing.T) {
	t.Parallel()

	logger, logs := fixtures.ObservedLogger()
	s := ehttp.NewServer(ehttp.WithLogger(logger))
	s.GET("/x", fixtures.OK, middleware.RequestId(middleware.RequestIdFromProxy("X-Request-Id")))

	ehttptest.Do(s, fixtures.Req("GET", "/x", "X-Request-Id", "lb-42"))

	got := logs.FilterMessage("ehttp: ignored forwarded header").
		FilterField(zap.String("header", "X-Request-Id")).
		FilterField(zap.String("reason", "untrusted peer"))
	ehttptest.Eq(t, "one log entry names the header and the reason", got.Len(), 1)
}
