package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/go-playground/form/v4"
	"github.com/lmittmann/tint"
	"letsgo.rumi/internal/models/mocks"
)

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
		options:        options,
		logger:         slog.New(tint.NewTextHandler(os.Stdout, nil)),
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

func newTestServer(t *testing.T, h http.Handler) *testServer {
	ts := httptest.NewServer(h)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}

	ts.Client().Jar = jar
	ts.Client().CheckRedirect = func(req *http.Request, via []*http.Request) error {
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
