package main

import (
	"bytes"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/go-playground/form/v4"
	"github.com/lmittmann/tint"
	"letsgo.rumi/internal/models/mocks"
)

// newTestApplication() creates dummy application struct.
func newTestApplication(t *testing.T) *application {
	var options applicationOptions
	options.populate()

	// Running go test, changes cwd to the package level,
	// so ui.Files points to non-existent "ui" folder in package directory.
	// Disabling devMode means ui.EmbedFiles will be used which was embed
	// using the actual "ui" folder.
	options.devMode = false

	// Template cache.
	templateCache, err := newTemplateCache()
	if err != nil {
		t.Fatal(err)
	}
	// Form decoder.
	formDecoder := form.NewDecoder()
	// Session Mananger.
	sessionManager := scs.New()
	sessionManager.Lifetime = 12 * time.Hour
	sessionManager.Cookie.Secure = options.cookieSecure

	return &application{
		options: options,
		logger: slog.New(tint.NewTextHandler(os.Stdout, &tint.Options{
			Level: slog.LevelWarn,
		})),
		snippets:       &mocks.SnippetModel{},
		users:          &mocks.UserModel{},
		templateCache:  templateCache,
		formDecoder:    formDecoder,
		sessionManager: sessionManager,
	}
}

type testServer struct {
	*httptest.Server
}

// newTestServer() creates dummy server.
func newTestServer(t *testing.T, h http.Handler) *testServer {
	ts := httptest.NewServer(h)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}

	client := ts.Client()
	client.Jar = jar
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	return &testServer{ts}
}

// get() makes a GET request to url using testServer client.
func (ts *testServer) get(t *testing.T, url string) (int, http.Header, string) {
	rs, err := ts.Client().Get(ts.URL + url)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	body, err := io.ReadAll(rs.Body)
	body = bytes.TrimSpace(body)
	return rs.StatusCode, rs.Header, string(body)
}

// postForm() makes a POST request to url with form using testServer client.
func (ts *testServer) postForm(t *testing.T, url string, form url.Values) (int, http.Header, string) {
	req, err := http.NewRequest(http.MethodPost, ts.URL+url, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	defer req.Body.Close()

	// Content-Type required for the body to be treated as form.
	// Sec-Fetch-Site required for nosurf to work
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")

	rs, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Body.Close()

	body, err := io.ReadAll(rs.Body)
	if err != nil {
		t.Fatal(err)
	}
	body = bytes.TrimSpace(body)

	return rs.StatusCode, rs.Header, string(body)
}

var csrfTokenRX = regexp.MustCompile(`<input type="hidden" name="csrf_token" value="(.+)">`)

// extractCSRFToken() extracts csrf token from body.
func extractCSRFToken(t *testing.T, body string) string {
	matches := csrfTokenRX.FindStringSubmatch(body)
	if len(matches) < 2 {
		t.Fatal("no csrf token found in body")
	}
	return html.UnescapeString(matches[1])
}
