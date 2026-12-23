package applog

import (
	"net/url"
	"strings"
)

var sensitiveQueryKeys = map[string]bool{
	"token":                true,
	"access_token":         true,
	"refresh_token":        true,
	"id_token":             true,
	"api_key":              true,
	"apikey":               true,
	"key":                  true,
	"secret":               true,
	"password":             true,
	"passwd":               true,
	"signature":            true,
	"sig":                  true,
	"jwt":                  true,
	"ticket":               true,
	"session":              true,
	"auth":                 true,
	"code":                 true,
	"state":                true,
	"client_secret":        true,
	"x-amz-signature":      true,
	"x-amz-credential":     true,
	"x-amz-security-token": true,
	"x-goog-signature":     true,
	"x-goog-credential":    true,
	"access_key_id":        true,
}

// RedactRequestURI removes credentials carried in query strings before a
// request URI is persisted or returned by the log APIs.
func RedactRequestURI(raw string) string {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		// Fail closed: if the URI cannot be parsed safely, do not persist any
		// query value that might contain credentials.
		if i := strings.IndexByte(raw, '?'); i >= 0 {
			return raw[:i+1] + "<redacted>"
		}
		return raw
	}
	q := u.Query()
	changed := false
	for key := range q {
		if sensitiveQueryKeys[strings.ToLower(key)] {
			q.Set(key, "<redacted>")
			changed = true
		}
	}
	if !changed {
		return raw
	}
	u.RawQuery = q.Encode()
	return u.RequestURI()
}
