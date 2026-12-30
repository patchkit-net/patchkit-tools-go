package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	leakAPIKey    = "leakapikey0123456789"
	leakAppSecret = "leakappsecret0123456789"
	leakSignature = "leaksignature0123456789"
)

func assertClean(t *testing.T, text string) {
	t.Helper()
	for _, secret := range []string{leakAPIKey, leakAppSecret, leakSignature} {
		if strings.Contains(text, secret) {
			t.Errorf("text contains %q: %s", secret, text)
		}
	}
}

// newUnreachableClient returns a client whose server refuses connections.
func newUnreachableClient(t *testing.T) (*Client, *strings.Builder) {
	t.Helper()
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	var log strings.Builder
	client := NewClient(server.URL, leakAPIKey)
	client.MaxRetries = 1
	client.RetryPause = time.Millisecond
	client.Debug = true
	client.DebugLog = func(msg string) { log.WriteString(msg + "\n") }
	return client, &log
}

func TestNetworkErrorsHideSecrets(t *testing.T) {
	client, log := newUnreachableClient(t)
	ctx := context.Background()
	presigned := client.BaseURL + "/chunk?partNumber=1&X-Amz-Signature=" + leakSignature

	calls := map[string]func() error{
		"get":  func() error { _, err := client.GetApp(ctx, leakAppSecret); return err },
		"post": func() error { _, err := client.CreateVersion(ctx, leakAppSecret, "x"); return err },
		"put multi": func() error {
			_, err := client.UploadDiffMulti(ctx, leakAppSecret, 1, []string{"1"}, "{}", "")
			return err
		},
		"chunk url": func() error { _, err := client.GenChunkURL(ctx, "1", ""); return err },
		"s3 put": func() error {
			return client.PutRawBody(ctx, presigned, strings.NewReader("x"), 1, nil)
		},
		"stream": func() error {
			return client.GetStream(ctx, presigned, nil, &strings.Builder{}, nil)
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			err := call()
			if err == nil {
				t.Fatal("expected a network error")
			}
			assertClean(t, err.Error())
		})
	}
	if log.Len() == 0 {
		t.Fatal("expected debug messages")
	}
	assertClean(t, log.String())
}

func TestAPIErrorWithoutMessageHidesSecrets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_, err := NewClient(server.URL, leakAPIKey).GetApp(context.Background(), leakAppSecret)
	if err == nil {
		t.Fatal("expected an API error")
	}
	assertClean(t, err.Error())
}

func TestUndecodableResponseHidesSecrets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"secret":"` + leakAppSecret + `","id":"not a number"}`))
	}))
	defer server.Close()

	_, err := NewClient(server.URL, leakAPIKey).GetApp(context.Background(), "other")
	if err == nil {
		t.Fatal("expected a decoding error")
	}
	assertClean(t, err.Error())
}
