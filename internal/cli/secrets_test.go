package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

const (
	testAPIKey        = "apikey0123456789abcdef"
	testAppSecret     = "appsecret0123456789abcdef"
	testGroupSecret   = "groupsecret0123456789abcdef"
	testUnknownSecret = "unknownsecret0123456789abcdef"
)

var allTestSecrets = []string{testAPIKey, testAppSecret, testGroupSecret, testUnknownSecret}

// chdir keeps a developer's own .pkt config out of the test.
func chdir(t *testing.T, dir string) {
	t.Helper()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(orig) })
}

// runPkt executes the CLI in-process and returns everything it printed.
func runPkt(t *testing.T, apiURL string, args ...string) string {
	t.Helper()
	return runPktForApp(t, apiURL, testAppSecret, args...)
}

func runPktForApp(t *testing.T, apiURL, appSecret string, args ...string) string {
	t.Helper()

	chdir(t, t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATCHKIT_API_KEY", testAPIKey)
	t.Setenv("PATCHKIT_API_URL", apiURL)
	t.Setenv("PATCHKIT_APP", appSecret)
	viper.Reset()
	t.Cleanup(viper.Reset)

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	origOut, origErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = w, w
	defer func() { os.Stdout, os.Stderr = origOut, origErr }()

	printed := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(r)
		printed <- string(data)
	}()

	cmd := NewRootCommand()
	cmd.SetArgs(args)
	_ = cmd.Execute()
	w.Close()
	return <-printed
}

func assertNoSecrets(t *testing.T, printed string) {
	t.Helper()
	for _, secret := range allTestSecrets {
		if strings.Contains(printed, secret) {
			t.Errorf("output contains %q:\n%s", secret, printed)
		}
	}
}

func newAppServer(t *testing.T) *httptest.Server {
	t.Helper()
	const app = `{"id":1,"name":"Game","secret":"` + testAppSecret + `","is_channel":true,` +
		`"parent_group":{"secret":"` + testGroupSecret + `","name":"Group"}}`
	const otherApp = `{"id":2,"name":"Other","secret":"` + testUnknownSecret + `"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/1/apps" {
			io.WriteString(w, "["+app+","+otherApp+"]")
			return
		}
		io.WriteString(w, app)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestCommandsDoNotPrintSecrets(t *testing.T) {
	server := newAppServer(t)

	tests := []struct {
		name string
		args []string
		want string // proves that the command got as far as printing
	}{
		{"app info debug", []string{"app", "info", "--debug"}, "[DEBUG]"},
		{"app list debug", []string{"app", "list", "--debug"}, "[DEBUG]"},
		{"config show", []string{"config", "show"}, "app:"},
		{"config show json", []string{"config", "show", "--format", "json"}, `"app"`},
		{"version create dry run", []string{"version", "create", "--label", "x", "--dry-run"}, "[Dry run]"},
		{"version import dry run", []string{"version", "import", "--from-app", testGroupSecret,
			"--from-version", "1", "--label", "x", "--dry-run"}, "[Dry run]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			printed := runPkt(t, server.URL, tt.args...)
			if !strings.Contains(printed, tt.want) {
				t.Fatalf("output does not contain %q:\n%s", tt.want, printed)
			}
			assertNoSecrets(t, printed)
		})
	}
}

func TestAPIErrorsDoNotPrintSecrets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `{"message":"no access to `+testAppSecret+`"}`)
	}))
	defer server.Close()

	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			printed := runPkt(t, server.URL, "app", "info", "--debug", "--format", format)
			if !strings.Contains(printed, "API error 403") {
				t.Fatalf("expected an API error, got:\n%s", printed)
			}
			assertNoSecrets(t, printed)
		})
	}
}

func TestBuildSignaturesDebugDoesNotPrintAppSecret(t *testing.T) {
	// Used only here, so that no other test has registered it.
	const secret = "signaturessecret0123456789"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `{"message":"no access to `+secret+`"}`)
	}))
	defer server.Close()

	printed := runPktForApp(t, server.URL, secret, "build", "signatures", "--version", "1", "--output", "out", "--debug")
	if !strings.Contains(printed, "no access to") {
		t.Fatalf("expected the API response in debug output, got:\n%s", printed)
	}
	if strings.Contains(printed, secret) {
		t.Errorf("output contains the app secret:\n%s", printed)
	}
}

// The JSON of these commands is data the user asked for, and scripts read secrets from it.
func TestAppCommands_jsonKeepsSecrets(t *testing.T) {
	server := newAppServer(t)

	const app = `{
  "id": 1,
  "name": "Game",
  "secret": "` + testAppSecret + `",
  "platform": "",
  "is_channel": true,
  "allow_channel_direct_publish": false,
  "diff_algorithm": "",
  "processing_version": false,
  "publishing_version": false,
  "parent_group": {
    "secret": "` + testGroupSecret + `",
    "name": "Group"
  },
  "published_versions_count": 0,
  "draft_versions_count": 0
}`
	if got := runPkt(t, server.URL, "app", "info", "--format", "json"); got != app+"\n" {
		t.Errorf("app info JSON changed:\n%s", got)
	}

	list := runPkt(t, server.URL, "app", "list", "--format", "json")
	for _, secret := range []string{testAppSecret, testGroupSecret, testUnknownSecret} {
		if !strings.Contains(list, `"secret": "`+secret+`"`) {
			t.Errorf("app list JSON lacks %q:\n%s", secret, list)
		}
	}
}
