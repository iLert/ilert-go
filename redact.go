package ilert

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strings"

	"github.com/go-resty/resty/v2"
)

const redacted = "[REDACTED]"

const (
	// minKeyLength is the length from which a part of an event URL is treated as an
	// integration key. The keys of ilert are longer, and most words are shorter.
	minKeyLength = 16

	// minPartLength is the minimum for the parts of a key that has no longer one, like a wrong
	// key, and for the start of a key that is cut off, as in an error page that shortens a URL.
	minPartLength = 4
)

// integrationKeys are the secrets of a request. ilert expects them in the URL of heartbeats,
// metric series and some events, so everything that quotes the URL would quote them.
type integrationKeys []string

// keySeparators are the characters that do not belong to a key, plain or encoded in a URL.
var keySeparators = regexp.MustCompile(`%[0-9A-Fa-f]{2}|[^\w.~-]`)

func keyParts(s string, minLength int) integrationKeys {
	var keys integrationKeys
	for _, part := range keySeparators.Split(s, -1) {
		if len(part) >= minLength {
			keys = append(keys, part)
		}
	}
	return keys
}

// newIntegrationKeys returns what to redact for the key that a caller passed in. It can have
// more around it, like "Bearer " or the quotes and the line break from a file, and a URL and
// an error page do not encode that in the same way.
func newIntegrationKeys(key string) integrationKeys {
	if keys := keyParts(key, minKeyLength); len(keys) > 0 {
		return keys
	}
	return keyParts(key, minPartLength)
}

// eventKeys returns what to redact for an event: its API key, and every part of its URL after
// the host that is long enough for a key.
func eventKeys(apiKey, rawURL string) integrationKeys {
	if u, err := url.Parse(rawURL); err == nil {
		rawURL = strings.Replace(rawURL, u.Host, "", 1)
	}
	return append(newIntegrationKeys(apiKey), keyParts(rawURL, minKeyLength)...)
}

func (keys integrationKeys) redact(s string) string { return keys.replace(s, false) }

// redactCut also replaces the start of a key, for text in which a key can be cut off.
func (keys integrationKeys) redactCut(s string) string { return keys.replace(s, true) }

func (keys integrationKeys) replace(s string, cut bool) string {
	longest := 0
	for _, key := range keys {
		longest = max(longest, len(key))
	}
	// The longest first, as one key can be the start of another.
	for n := longest; n >= minPartLength; n-- {
		for _, key := range keys {
			// The start of a key has a digit in it, ordinary words do not.
			if n == len(key) || cut && n < len(key) && strings.ContainsAny(key[:n], "0123456789") {
				s = strings.ReplaceAll(s, key[:n], redacted)
			}
		}
	}
	return s
}

// redactError removes the keys from the messages in err's chain. errors.Is and errors.As find
// the same in it as in err, but a *url.Error without the keys in its URL.
func (keys integrationKeys) redactError(err error) error {
	if err == nil || keys.redact(err.Error()) == err.Error() {
		return err
	}
	if urlErr, ok := err.(*url.Error); ok {
		return &url.Error{Op: urlErr.Op, URL: keys.redact(urlErr.URL), Err: keys.redactError(urlErr.Err)}
	}
	replaced := &redactedError{
		message:  keys.redact(err.Error()),
		next:     keys.redactError(errors.Unwrap(err)),
		original: err,
	}
	if netErr, ok := err.(netError); ok {
		return &redactedNetError{replaced, netErr}
	}
	return replaced
}

// redactedError replaces an error whose own message has a key.
type redactedError struct {
	message  string
	next     error // the rest of the chain, without keys
	original error
}

func (e *redactedError) Error() string        { return e.message }
func (e *redactedError) Unwrap() error        { return e.next }
func (e *redactedError) Is(target error) bool { return errors.Is(e.original, target) }

func (e *redactedError) As(target interface{}) bool {
	return errors.As(e.next, target) || errors.As(e.original, target)
}

// netError has the methods that a *url.Error calls on the error in it, if that has them.
type netError interface {
	Timeout() bool
	Temporary() bool
}

// redactedNetError is a redactedError for an error with these methods, like those of package net.
type redactedNetError struct {
	*redactedError
	netError
}

type integrationKeysContext struct{}

func integrationKeysOf(req *resty.Request) integrationKeys {
	if req == nil {
		return nil
	}
	keys, _ := req.Context().Value(integrationKeysContext{}).(integrationKeys)
	return keys
}

// sendWithKeys sends a request that carries integration keys, and keeps them out of the log
// lines, the debug output and the returned error. getGenericAPIError does so for the response.
func (c *Client) sendWithKeys(method, url string, body interface{}, keys integrationKeys) (*resty.Response, error) {
	resp, err := c.httpClient.R().
		SetContext(context.WithValue(context.Background(), integrationKeysContext{}, keys)).
		SetLogger(logger{c.stderr, keys}).
		SetBody(body).
		Execute(method, url)
	return resp, keys.redactError(err)
}

// logger writes the same lines as resty's default logger, which resty does not export, but
// without the integration keys.
type logger struct {
	out  *log.Logger
	keys integrationKeys
}

func (l logger) Errorf(format string, v ...interface{}) {
	l.out.Print("ERROR RESTY ", l.keys.redact(fmt.Sprintf(format, v...)))
}

func (l logger) Warnf(format string, v ...interface{}) {
	l.out.Print("WARN RESTY ", l.keys.redact(fmt.Sprintf(format, v...)))
}

// Debugf gets whole requests and responses.
func (l logger) Debugf(format string, v ...interface{}) {
	l.out.Print("DEBUG RESTY ", l.keys.redactCut(fmt.Sprintf(format, v...)))
}
