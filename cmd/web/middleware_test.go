package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"letsgo.rumi/internal/assert"
)

func TestCommonHeader(t *testing.T) {
	app := application{}

	rr := httptest.NewRecorder()

	r, err := http.NewRequest(http.MethodGet, "/ping", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Ping request with middleware.
	next := http.HandlerFunc(app.ping)
	commonHeaders(next).ServeHTTP(rr, r)

	rs := rr.Result()
	defer rs.Body.Close()

	body, err := io.ReadAll(rs.Body)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{
			name:  "StatusCode",
			value: strconv.Itoa(rs.StatusCode),
			want:  "200",
		},
		{
			name:  "BodyContent",
			value: string(body),
			want:  "OK",
		},
		{
			name:  "Content-Security-Policy",
			value: rs.Header.Get("Content-Security-Policy"),
			want:  "default-src 'self'; style-src 'self' fonts.googleapis.com; font-src fonts.gstatic.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.value, tt.want)
		})
	}
}
