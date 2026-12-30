package redact

import "testing"

func TestString_patterns(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"api key first", "https://x/1/apps?api_key=abc", "https://x/1/apps?api_key=[hidden]"},
		{"api key later", "https://x/a?b=1&api_key=abc&c=2", "https://x/a?b=1&api_key=[hidden]&c=2"},
		{"app in path", "https://x/1/apps/abc/versions/3", "https://x/1/apps/[hidden]/versions/3"},
		{"s3 url", "https://s3/k?partNumber=1&X-Amz-Credential=a%2Fb&X-Amz-Signature=c",
			"https://s3/k?partNumber=1&X-Amz-Credential=[hidden]&X-Amz-Signature=[hidden]"},
		{"json escaped s3 url", `{"url":"https://s3/k?a=1\u0026X-Amz-Signature=c"}`,
			`{"url":"https://s3/k?a=1\u0026X-Amz-Signature=[hidden]"}`},
		{"json secrets", `{"secret": "abc","parent_group":{"secret":"def"},"key":"ghi"}`,
			`{"secret": "[hidden]","parent_group":{"secret":"[hidden]"},"key":"[hidden]"}`},
		{"local path with apps", "cannot access file /srv/apps/MyGame/build.zip", "cannot access file /srv/apps/MyGame/build.zip"},
		{"ordinary text", "Uploading files to version v3 (12 MB)", "Uploading files to version v3 (12 MB)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := String(tt.in); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestString_registered(t *testing.T) {
	Register("registered/secret+1", "short")

	if got, want := String("a registered/secret+1 b registered%2Fsecret%2B1"), "a [hidden] b [hidden]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got := String("a short text"); got != "a short text" {
		t.Errorf("short values must not be replaced, got %q", got)
	}
}
