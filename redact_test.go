package ilert

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Fake keys in the formats of ilert: of alert sources and metrics, of alert sources that were
// created before 2020, and the last part of the key of an event flow, which is its secret.
const (
	fakeKey        = "il1hbt12260123456789abcdef0123456789abcdef0123456789"
	fakeOldKey     = "01234567-89ab-cdef-0123-456789abcdef"
	fakeFlowKeyEnd = "0123456789abcdef0123456789abcdef01234567"
)

// captureStderr returns what f, and the clients it creates, write to stderr.
func captureStderr(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr := os.Stderr
	os.Stderr = w
	log.SetOutput(w)
	defer func() {
		os.Stderr = stderr
		log.SetOutput(stderr)
	}()

	output := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		output <- string(b)
	}()
	f()
	_ = w.Close()
	return <-output
}

// closedServerURL returns the URL of a server that refuses connections.
func closedServerURL() string {
	srv := httptest.NewServer(nil)
	srv.Close()
	return srv.URL
}

func pingWithKey(c *Client, key string) error {
	_, err := c.PingHeartbeat(&PingHeartbeatInput{APIKey: String(key), Method: String(HeartbeatMethods.GET)})
	return err
}

type failingTransport struct{ err error }

func (t failingTransport) RoundTrip(*http.Request) (*http.Response, error) { return nil, t.err }

func createEventAt(c *Client, apiKey, url string) error {
	_, err := c.CreateEvent(&CreateEventInput{
		Event: &Event{APIKey: apiKey, EventType: EventTypes.Alert, Summary: "test"},
		URL:   &url,
	})
	return err
}

// TestIntegrationKeysStayOutOfErrorsAndLogs verifies for all operations that send an
// integration key in the URL that the key reaches the server, but neither the returned
// error nor the log, whatever goes wrong.
func TestIntegrationKeysStayOutOfErrorsAndLogs(t *testing.T) {
	operations := map[string]func(c *Client, baseURL string) error{
		"PingHeartbeat": func(c *Client, _ string) error {
			return pingWithKey(c, fakeKey)
		},
		"CreateEvent": func(c *Client, baseURL string) error {
			return createEventAt(c, fakeKey, baseURL+"/api/v1/events/api/"+fakeKey)
		},
		"CreateSingleSeries": func(c *Client, _ string) error {
			return c.CreateSingleSeries(&CreateSingleSeriesInput{MetricKey: String(fakeKey), Series: &SingleSeries{Value: 1}})
		},
		"CreateMultipleSeries": func(c *Client, _ string) error {
			return c.CreateMultipleSeries(&CreateMultipleSeriesInput{
				MetricKey: String(fakeKey),
				Series:    &MultipleSeries{Series: []SingleSeries{{Value: 1}}},
			})
		},
	}
	failures := map[string]http.HandlerFunc{
		"closed connection": func(http.ResponseWriter, *http.Request) {
			panic(http.ErrAbortHandler)
		},
		"error page with the URL": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.Header().Set("X-Request-Id", r.URL.Path)
			w.WriteHeader(http.StatusBadGateway)
			_, _ = fmt.Fprintf(w, "<html>Cannot reach %s</html>", r.URL.Path)
		},
		"JSON error with the key": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = fmt.Fprintf(w, `{"status":404,"code":"NOT_FOUND %[1]s","message":"nothing at %[1]s"}`, r.URL.Path)
		},
		"redirect to a broken URL with the key": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", "http://["+r.URL.Path)
			w.WriteHeader(http.StatusFound)
		},
	}

	for operation, call := range operations {
		for failure, handler := range failures {
			for _, debug := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s, %s, debug=%t", operation, failure, debug), func(t *testing.T) {
					srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if !strings.HasSuffix(r.URL.Path, "/"+fakeKey) {
							t.Errorf("the server got %s, without the key", r.URL.Path)
						}
						handler(w, r)
					}))
					defer srv.Close()

					var err error
					logged := captureStderr(t, func() {
						err = call(NewClient(WithAPIEndpoint(srv.URL), WithDebug(debug), WithRetry(1, time.Millisecond, time.Millisecond)), srv.URL)
					})
					if err == nil {
						t.Fatal("expected an error")
					}
					for where, text := range map[string]string{"error": err.Error(), "log": logged} {
						if strings.Contains(text, fakeKey[:4]) {
							t.Errorf("the %s has the key: %s", where, text)
						}
					}
					if !strings.Contains(err.Error(), redacted) {
						t.Errorf("the error does not show that a key was redacted: %v", err)
					}
				})
			}
		}
	}
}

// TestRedactedErrorsKeepTheirChain verifies that callers can still tell with errors.Is and
// errors.As why a request failed, and that nothing but the key is missing in the message.
func TestRedactedErrorsKeepTheirChain(t *testing.T) {
	baseURL := closedServerURL()
	c := NewClient(WithAPIEndpoint(baseURL), WithRetry(0, 0, 0))
	var err error
	captureStderr(t, func() { err = pingWithKey(c, fakeKey) })
	var urlErr *url.Error
	if !errors.As(err, &urlErr) || urlErr.Op != "Get" || urlErr.URL != baseURL+"/api/heartbeats/[REDACTED]" {
		t.Errorf("expected the *url.Error of the request, got %#v", err)
	}
	var opErr *net.OpError
	if !errors.As(err, &opErr) || opErr.Op != "dial" || !errors.Is(err, opErr.Err) {
		t.Errorf("expected a refused connection, got %#v", err)
	}
	if want := fmt.Sprintf("Get %q: %v", urlErr.URL, opErr); err.Error() != want {
		t.Errorf("got the message %q, want %q", err, want)
	}

	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-done }))
	defer srv.Close()
	defer close(done)
	WithAPIEndpoint(srv.URL)(c)
	c.httpClient.SetTimeout(20 * time.Millisecond)

	captureStderr(t, func() { err = pingWithKey(c, fakeKey) })
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected a timeout, got %#v", err)
	}
}

// TestErrorsWithWordsOfTheKey verifies that errors and log lines keep their text when a word in
// them is the start of a key, and that errors keep their types even if it is the whole key.
func TestErrorsWithWordsOfTheKey(t *testing.T) {
	const host = "alert-ingestion-1.example.com"
	cause := &net.DNSError{Err: "i/o timeout", Name: host, IsTimeout: true}
	for _, tt := range []struct{ apiKey, path, want string }{
		{"", "/alert-ingestion-1-prod", `Post "https://alert-ingestion-1.example.com/[REDACTED]": lookup alert-ingestion-1.example.com: i/o timeout`},
		{"", "/alert-ingestion-1", `Post "https://[REDACTED].example.com/[REDACTED]": lookup [REDACTED].example.com: i/o timeout`},
		{"timeout", "/events", `Post "https://alert-ingestion-1.example.com/events": lookup alert-ingestion-1.example.com: i/o [REDACTED]`},
	} {
		var err error
		logged := captureStderr(t, func() {
			c := NewClient(WithRetry(1, time.Millisecond, time.Millisecond))
			c.httpClient.SetTransport(failingTransport{cause})
			err = createEventAt(c, tt.apiKey, "https://"+host+tt.path)
		})
		if err == nil || err.Error() != tt.want || !strings.Contains(logged, "WARN RESTY "+tt.want) || !strings.Contains(logged, "ERROR RESTY "+tt.want) {
			t.Errorf("%s: got the error %v and the log %q, want %q in both", tt.path, err, logged, tt.want)
		}
		// A *url.Error asks the error in it whether it is a timeout.
		var urlErr *url.Error
		var dnsErr *net.DNSError
		if !errors.As(err, &urlErr) || !urlErr.Timeout() || !urlErr.Temporary() || !errors.As(err, &dnsErr) || !errors.Is(err, cause) {
			t.Errorf("%s: expected the timeout of the transport, got %#v", tt.path, err)
		}
	}
}

// TestResponsesWithWordsOfTheKey verifies that the response in an error stays as it is when words
// in it are the start of parts of the event URL, or of a wrong key.
func TestResponsesWithWordsOfTheKey(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Server", "nginx")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()
	c := NewClient(WithRetry(0, 0, 0))
	const path = "/alert-ingestion-prod/service-integrations-eu/notifications-relay-1"

	body = `{"status":400,"code":"INVALID_API_KEY","message":"alert source not found"}`
	err := createEventAt(c, "INVALID_KEY", srv.URL+path)
	var badRequest *BadRequestAPIError
	if !errors.As(err, &badRequest) || badRequest.Code != "INVALID_API_KEY" || badRequest.Message != "alert source not found" {
		t.Errorf("expected the code and message of the response, got %#v", err)
	}

	body = `<html>no healthy service for notifications</html>`
	err = createEventAt(c, "INVALID_KEY", srv.URL+path)
	if err == nil || !strings.HasSuffix(err.Error(), fmt.Sprintf(`server="nginx" body=%q`, body)) {
		t.Errorf("expected the headers and the body of the response, got %v", err)
	}
}

// TestRedactError verifies that an error without a key is returned as it is, and one with a
// key at any depth keeps the types around it.
func TestRedactError(t *testing.T) {
	keys := newIntegrationKeys(fakeKey)
	if err := keys.redactError(nil); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
	other := errors.New("other")
	if err := keys.redactError(other); err != other {
		t.Errorf("expected the error without a key to stay the same, got %#v", err)
	}

	inner := fmt.Errorf("redirect to %s: %w", fakeKey, io.ErrUnexpectedEOF)
	err := keys.redactError(fmt.Errorf("sending: %w", &url.Error{Op: "Get", URL: "/" + fakeKey, Err: inner}))
	var urlErr *url.Error
	if !errors.As(err, &urlErr) || urlErr.URL != "/[REDACTED]" || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected the types to stay in the chain, got %#v", err)
	}
	var netErr net.Error
	if errors.As(urlErr.Err, &netErr) {
		t.Errorf("expected no net.Error in the *url.Error, got %#v", netErr)
	}
	const want = `sending: Get "/[REDACTED]": redirect to [REDACTED]: unexpected EOF`
	for ; err != nil; err = errors.Unwrap(err) {
		if !strings.HasSuffix(want, err.Error()) {
			t.Errorf("got %q, want the end of %q", err, want)
		}
	}
}

// TestKeysCutOffInResponses verifies that at most 3 characters of a key are left when a response
// is shortened, by the client after maxErrorBodySnippet bytes or by the server that sent it.
func TestKeysCutOffInResponses(t *testing.T) {
	const path = "/api/heartbeats/"
	var status int
	var contentType, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()

	logged := captureStderr(t, func() {
		c := NewClient(WithAPIEndpoint(srv.URL), WithDebug(true), WithRetry(0, 0, 0))
		// One status for each error type, and for the message of a blocked request.
		for _, status = range []int{400, 401, 403, 404, 500} {
			for kept := 0; kept <= len(fakeKey); kept++ {
				for _, response := range [][2]string{
					{"text/html", strings.Repeat("x", maxErrorBodySnippet-len(path)-kept) + path + fakeKey},
					{"text/html", path + fakeKey[:kept]},
					{"application/json", fmt.Sprintf(`{"message":"%s"}`, path+fakeKey[:kept])},
				} {
					contentType, body = response[0], response[1]
					want := path + "[REDACTED]"
					if kept < 4 {
						want = path + fakeKey[:kept]
					}
					err := pingWithKey(c, fakeKey)
					if err == nil || !strings.Contains(err.Error(), fmt.Sprint(status)) || !strings.Contains(err.Error(), want) {
						t.Fatalf("status %d, %s after %d characters: expected an error with %s, got %v", status, contentType, kept, want, err)
					}
					if strings.Contains(err.Error(), fakeKey[:4]) {
						t.Errorf("status %d, %s after %d characters: the error has the key: %v", status, contentType, kept, err)
					}
				}
			}
		}
	})
	if !strings.Contains(logged, path) || strings.Contains(logged, fakeKey[:4]) {
		t.Error("the debug output does not have the requests, or it has the key")
	}
}

// TestKeysInEventURLs verifies which parts of an event URL are redacted.
func TestKeysInEventURLs(t *testing.T) {
	tests := []struct{ apiKey, path, want string }{
		{"", "/api/v1/events/kubernetes/" + fakeKey, "/api/v1/events/kubernetes/[REDACTED]"},
		{"", "/api/events/api/" + fakeOldKey + "?debug=true", "/api/events/api/[REDACTED]?debug=true"},
		{"", "/events/flow/ief1:api:12:0123456789ab:" + fakeFlowKeyEnd, "/events/flow/ief1:api:12:0123456789ab:[REDACTED]"},
		{"", "?key=" + fakeKey, "?key=[REDACTED]"},
		{"", "/mail10/team/" + fakeOldKey + "#top", "/mail10/team/[REDACTED]#top"},
		{"", "/hook/%22" + fakeOldKey + "%22?to=https://x.example.com/abc", "/hook/%22[REDACTED]%22?to=https://x.example.com/abc"},
		{fakeOldKey, "/hook/" + fakeKey, "/hook/[REDACTED]"},
		{fakeKey[:20], "/hook/" + fakeKey, "/hook/[REDACTED]"},
		{"", "/hook/0123456789abcdef", "/hook/[REDACTED]"},
		{"", "/hook/0123456789abcde", "/hook/0123456789abcde"},
		{"test", "/hook/test", "/hook/[REDACTED]"},
		{"api", "/api/events", "/api/events"},
		{fakeKey, "/api/events", "/api/events"},
	}
	baseURL := closedServerURL()
	c := NewClient(WithAPIEndpoint(baseURL), WithRetry(0, 0, 0))
	for _, tt := range tests {
		var err error
		captureStderr(t, func() { err = createEventAt(c, tt.apiKey, baseURL+tt.path) })
		var urlErr *url.Error
		if !errors.As(err, &urlErr) || urlErr.URL != baseURL+tt.want {
			t.Errorf("%s: got %v, want an error for %s", tt.path, err, tt.want)
		}
		if !strings.HasPrefix(tt.path, "/") {
			continue
		}
		captureStderr(t, func() { err = createEventAt(c, tt.apiKey, tt.path) })
		if !errors.As(err, &urlErr) || urlErr.URL != baseURL+tt.want {
			t.Errorf("%s, relative: got %v, want an error for %s", tt.path, err, tt.want)
		}
	}

	host := "https://a-host-with-a-long-name.example.com"
	if got := eventKeys("", host+"/hook/"+fakeKey); len(got) != 1 || got[0] != fakeKey {
		t.Errorf("got %q as the keys, want only the one in the path", got)
	}
}

// TestKeysWithExtraCharacters verifies that a key is redacted that was read with more around
// it, as from a file, and that the rest stays readable.
func TestKeysWithExtraCharacters(t *testing.T) {
	c := NewClient(WithAPIEndpoint(closedServerURL()), WithRetry(0, 0, 0))
	for format, want := range map[string]string{
		"%s\n":       "[REDACTED]\n",
		"\t%s\r\n":   "\t[REDACTED]\r\n",
		" %s ":       "%20[REDACTED]%20",
		"%q":         "%22[REDACTED]%22",
		"'%s'":       "'[REDACTED]'",
		"Bearer %s":  "Bearer%20[REDACTED]",
		"https://%s": "https://[REDACTED]",
	} {
		for _, key := range []string{fakeKey, fakeOldKey} {
			var err error
			captureStderr(t, func() { err = pingWithKey(c, fmt.Sprintf(format, key)) })
			var urlErr *url.Error
			if !errors.As(err, &urlErr) || !strings.HasSuffix(urlErr.URL, "/heartbeats/"+want) || strings.Contains(err.Error(), key) {
				t.Errorf("format %q: got %v, want the URL to end with %q", format, err, want)
			}
		}
	}
}

// TestLogOfRequestsWithKeys verifies that requests with a key are logged like all others,
// which resty's own logger does.
func TestLogOfRequestsWithKeys(t *testing.T) {
	endpoint := closedServerURL() + "/100%25"
	logOf := func(call func(c *Client)) string {
		return captureStderr(t, func() {
			call(NewClient(WithAPIEndpoint(endpoint), WithDebug(true), WithRetry(1, time.Millisecond, time.Millisecond)))
		})
	}
	got := logOf(func(c *Client) { _ = pingWithKey(c, fakeKey) })
	want := logOf(func(c *Client) {
		_, _ = c.GetEscalationPolicy(&GetEscalationPolicyInput{EscalationPolicyID: Int64(1)})
	})
	want = strings.ReplaceAll(want, "/api/escalation-policies/1", "/api/heartbeats/[REDACTED]")

	times := regexp.MustCompile(`\d|(RECEIVED AT  |TIME DURATION): .*`)
	got, want = times.ReplaceAllString(got, "0"), times.ReplaceAllString(want, "0")
	if got != want || !strings.Contains(got, "/00/00 00:00:00.000000 WARN RESTY Get ") {
		t.Errorf("got the log:\n%s\nwant:\n%s", got, want)
	}

	// Both go to what os.Stderr was when the client was created.
	var c *Client
	captureStderr(t, func() {
		c = NewClient(WithAPIEndpoint(endpoint), WithRetry(1, time.Millisecond, time.Millisecond))
	})
	if got := captureStderr(t, func() { _ = pingWithKey(c, fakeKey) }); got != "" {
		t.Errorf("got the log in a later os.Stderr:\n%s", got)
	}
}
