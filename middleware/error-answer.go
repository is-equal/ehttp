package middleware

import "github.com/is-equal/ehttp"

// staleHeaders describe the body of a handler that failed (RFC 9110 §8). The
// error answer has another body or none, so these headers are wrong on it: a
// stale Content-Length or Content-Encoding breaks the framing or the decoding
// of the error body.
var staleHeaders = [...]string{
	ehttp.HeaderContentType,
	ehttp.HeaderContentLength,
	ehttp.HeaderContentEncoding,
	ehttp.HeaderEtag,
	ehttp.HeaderLastModified,
}

// removeStaleHeaders removes from res the headers that describe the body of a
// handler that failed, before an error answer replaces that body.
func removeStaleHeaders(res *ehttp.ResponseWriter) {
	for _, name := range staleHeaders {
		res.Remove(name)
	}
}
