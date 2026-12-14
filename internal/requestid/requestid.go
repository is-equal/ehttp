// Package requestid holds the rule for a request id that comes from outside
// the server. The RequestId middleware and the request logger of ehttp both
// apply it.
package requestid

// Valid reports whether an incoming id may be kept: 1 to 128 characters, all
// in [A-Za-z0-9._-]. Any other id is untrusted input for logs and headers.
func Valid(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}

	for i := 0; i < len(id); i++ {
		c := id[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '_' || c == '-' {
			continue
		}

		return false
	}

	return true
}
