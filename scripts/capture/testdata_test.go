package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	uuidPattern  = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	hexPattern   = regexp.MustCompile(`(?i)[0-9a-f]{16,}`)
	emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	tokenPattern = regexp.MustCompile(`sk-ant-|ya29\.|eyJ[A-Za-z0-9_-]{10,}`)
	urlPattern   = regexp.MustCompile(`https?://[^\s"')]+`)
)

// publicHosts are hosts that identify no user.
var publicHosts = []string{
	"localhost",
	"sanitized.example.com",
	"status.claude.com",
	"support.claude.com",
}

// TestTestdataLeaks scans captured testdata for identifiers that sanitization missed.
func TestTestdataLeaks(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob(filepath.Join("..", "..", "internal", "*", "testdata", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no testdata files found")
	}

	got := make([]string, 0, len(files))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		rel, err := filepath.Rel(filepath.Join("..", ".."), f)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, leaks(filepath.ToSlash(rel), "", v)...)
	}

	// BUG: want no leaks; prompt_id is not sanitized.
	want := []string{
		"internal/stdin/testdata/stdin_api_sonnet.json:.prompt_id",
		"internal/stdin/testdata/stdin_enterprise_opus.json:.prompt_id",
		"internal/stdin/testdata/stdin_enterprise_sonnet.json:.prompt_id",
		"internal/stdin/testdata/stdin_pro_opus.json:.prompt_id",
		"internal/stdin/testdata/stdin_pro_sonnet.json:.prompt_id",
		"internal/stdin/testdata/stdin_vertex_sonnet.json:.prompt_id",
	}
	if !slices.Equal(got, want) {
		t.Errorf("testdata leaks:\ngot:  %q\nwant: %q", got, want)
	}
}

// leaks returns "file:path" for every key or string value in v that looks like an identifier.
func leaks(file, path string, v any) []string {
	var out []string
	switch v := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			p := path + "." + k
			if leaky(k) {
				out = append(out, fmt.Sprintf("%s:%s (key)", file, p))
			}
			out = append(out, leaks(file, p, v[k])...)
		}
	case []any:
		for i, e := range v {
			out = append(out, leaks(file, fmt.Sprintf("%s[%d]", path, i), e)...)
		}
	case string:
		if leaky(v) {
			out = append(out, fmt.Sprintf("%s:%s", file, path))
		}
	}
	return out
}

// leaky reports whether s looks like an identifier, secret, email, non-public URL or local path.
func leaky(s string) bool {
	if uuidPattern.MatchString(s) || hexPattern.MatchString(s) ||
		emailPattern.MatchString(s) || tokenPattern.MatchString(s) {
		return true
	}
	if strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "/sanitized/") {
		return true
	}
	for _, raw := range urlPattern.FindAllString(s, -1) {
		u, err := url.Parse(raw)
		if err != nil || !slices.Contains(publicHosts, u.Hostname()) {
			return true
		}
	}
	return false
}
