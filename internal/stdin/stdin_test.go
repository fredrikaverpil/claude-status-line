package stdin

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// rateLimit is a single rate limit entry from Claude Code's stdin JSON.
// ResetsAt is any because Claude Code sends it as a Unix timestamp (number).
type rateLimit struct {
	UsedPercentage *float64 `json:"used_percentage"`
	ResetsAt       any      `json:"resets_at"`
}

// payload is the complete JSON schema received from Claude Code via stdin.
// This struct documents every known field and is used in tests with
// DisallowUnknownFields to detect when Claude Code adds new fields.
// Update this struct and testdata/*.json when the payload changes.
type payload struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	Cwd            string `json:"cwd"`
	Model          struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	} `json:"model"`
	Workspace struct {
		CurrentDir string   `json:"current_dir"`
		ProjectDir string   `json:"project_dir"`
		AddedDirs  []string `json:"added_dirs"`
		Repo       *struct {
			Host  string `json:"host"`
			Name  string `json:"name"`
			Owner string `json:"owner"`
		} `json:"repo"`
	} `json:"workspace"`
	Version     string `json:"version"`
	OutputStyle struct {
		Name string `json:"name"`
	} `json:"output_style"`
	Cost struct {
		TotalCostUSD       float64 `json:"total_cost_usd"`
		TotalDurationMs    int64   `json:"total_duration_ms"`
		TotalAPIDurationMs int64   `json:"total_api_duration_ms"`
		TotalLinesAdded    int     `json:"total_lines_added"`
		TotalLinesRemoved  int     `json:"total_lines_removed"`
	} `json:"cost"`
	ContextWindow struct {
		TotalInputTokens  int `json:"total_input_tokens"`
		TotalOutputTokens int `json:"total_output_tokens"`
		ContextWindowSize int `json:"context_window_size"`
		CurrentUsage      *struct {
			InputTokens              int `json:"input_tokens"`
			OutputTokens             int `json:"output_tokens"`
			CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
			CacheReadInputTokens     int `json:"cache_read_input_tokens"`
		} `json:"current_usage"`
		UsedPercentage      *float64 `json:"used_percentage"`
		RemainingPercentage *float64 `json:"remaining_percentage"`
	} `json:"context_window"`
	Exceeds200kTokens bool `json:"exceeds_200k_tokens"`
	FastMode          bool `json:"fast_mode"`
	Effort            *struct {
		Level string `json:"level"`
	} `json:"effort"`
	Thinking *struct {
		Enabled bool `json:"enabled"`
	} `json:"thinking"`
	SessionName string `json:"session_name"`
	RateLimits  *struct {
		FiveHour *rateLimit `json:"five_hour"`
		SevenDay *rateLimit `json:"seven_day"`
	} `json:"rate_limits"`
	PR *struct {
		Number      int    `json:"number"`
		ReviewState string `json:"review_state"`
		URL         string `json:"url"`
	} `json:"pr"`
	PromptCache *struct {
		CacheWriteTokens int      `json:"cache_write_tokens"`
		CachingObserved  bool     `json:"caching_observed"`
		ExpectedRebuilds int      `json:"expected_rebuilds"`
		ExpiresAt        *int64   `json:"expires_at"`
		HitRatio         *float64 `json:"hit_ratio"`
		LastMissAt       *int64   `json:"last_miss_at"`
		LastMissCause    *struct {
			// Causes is a closed set, e.g. "tools_changed", "ttl_expired_1h", "unknown".
			Causes          []string `json:"causes"`
			ToolsAdded      int      `json:"tools_added"`
			ToolsRemoved    int      `json:"tools_removed"`
			SystemCharDelta int      `json:"system_char_delta"`
		} `json:"last_miss_cause"`
		MissCauses          map[string]int `json:"miss_causes"`
		MissRecacheTokens   int            `json:"miss_recache_tokens"`
		Misses              int            `json:"misses"`
		RecacheTokensIfCold *int           `json:"recache_tokens_if_cold"`
		Requests            int            `json:"requests"`
		TTL                 string         `json:"ttl"`
		Warm                bool           `json:"warm"`
	} `json:"prompt_cache"`
	PromptID      string `json:"prompt_id"`
	ScratchpadDir string `json:"scratchpad_dir"`
}

// TestPayloadDiff compares all testdata files and reports which fields
// differ across them. Run with -v to see the full diff table.
func TestPayloadDiff(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("testdata/stdin_*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 2 {
		t.Skip("need at least two testdata files to compare")
	}

	// Load all files into flat key→value maps.
	type fileData struct {
		name   string
		fields map[string]any
	}
	payloads := make([]fileData, 0, len(files))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		payloads = append(payloads, fileData{
			name:   filepath.Base(f),
			fields: flattenJSON("", m),
		})
	}

	// Collect all unique field paths.
	allKeys := map[string]struct{}{}
	for _, p := range payloads {
		for k := range p.fields {
			allKeys[k] = struct{}{}
		}
	}

	// For each field, check if the value differs across any files.
	for key := range allKeys {
		values := make([]string, len(payloads))
		for i, p := range payloads {
			v, ok := p.fields[key]
			switch {
			case !ok:
				values[i] = "<missing>"
			case v == nil:
				values[i] = "<null>"
			default:
				b, err := json.Marshal(v)
				if err != nil {
					t.Fatalf("marshal %s: %v", key, err)
				}
				s := string(b)
				if len(s) > 60 {
					s = s[:57] + "..."
				}
				values[i] = s
			}
		}
		// Check if all values are the same.
		allSame := true
		for _, v := range values[1:] {
			if v != values[0] {
				allSame = false
				break
			}
		}
		if !allSame {
			t.Logf("DIFF %s:", key)
			for i, p := range payloads {
				t.Logf("  %-50s %s", p.name, values[i])
			}
		}
	}
}

// flattenJSON recursively flattens a nested map into dot-separated key paths.
func flattenJSON(prefix string, m map[string]any) map[string]any {
	result := map[string]any{}
	for k, v := range m {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}
		if nested, ok := v.(map[string]any); ok {
			maps.Copy(result, flattenJSON(key, nested))
		} else {
			result[key] = v
		}
	}
	return result
}

func TestParse(t *testing.T) {
	t.Parallel()

	pct := 42.5

	tests := []struct {
		name    string
		input   string
		want    Data
		wantErr bool
	}{
		{
			name: "valid with all fields",
			input: `{"cwd":"/home/user","model":{"display_name":"Opus"},` +
				`"context_window":{"context_window_size":1000000,"used_percentage":42.5}}`,
			want: Data{
				Cwd: "/home/user",
				Model: struct {
					DisplayName string `json:"display_name"`
				}{DisplayName: "Opus"},
				ContextWindow: struct {
					ContextWindowSize int      `json:"context_window_size"`
					UsedPercentage    *float64 `json:"used_percentage"`
					CurrentUsage      *struct {
						InputTokens              int `json:"input_tokens"`
						CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
						CacheReadInputTokens     int `json:"cache_read_input_tokens"`
					} `json:"current_usage"`
				}{ContextWindowSize: 1000000, UsedPercentage: &pct},
			},
		},
		{
			name:  "used_percentage absent yields nil pointer",
			input: `{"cwd":"/tmp","model":{"display_name":"Sonnet"},"context_window":{}}`,
			want: Data{
				Cwd: "/tmp",
				Model: struct {
					DisplayName string `json:"display_name"`
				}{DisplayName: "Sonnet"},
			},
		},
		{
			name:  "exceeds_200k_tokens true",
			input: `{"cwd":"/tmp","model":{"display_name":"Opus"},"context_window":{},"exceeds_200k_tokens":true}`,
			want: Data{
				Cwd: "/tmp",
				Model: struct {
					DisplayName string `json:"display_name"`
				}{DisplayName: "Opus"},
				Exceeds200kTokens: true,
			},
		},
		{
			name:  "extra unknown fields ignored",
			input: `{"cwd":"/tmp","model":{"display_name":"Opus","id":"claude-opus-4"},"version":"2.0","unknown_field":true}`,
			want: Data{
				Cwd: "/tmp",
				Model: struct {
					DisplayName string `json:"display_name"`
				}{DisplayName: "Opus"},
			},
		},
		{
			name: "rate_limits parsed",
			input: `{"cwd":"/tmp","model":{"display_name":"Opus"},"context_window":{},` +
				`"rate_limits":{"five_hour":{"used_percentage":59,"resets_at":1774656000},` +
				`"seven_day":{"used_percentage":58,"resets_at":1774771200}}}`,
			want: Data{
				Cwd: "/tmp",
				Model: struct {
					DisplayName string `json:"display_name"`
				}{DisplayName: "Opus"},
				RateLimits: &struct {
					FiveHour *RateLimit `json:"five_hour"`
					SevenDay *RateLimit `json:"seven_day"`
				}{
					FiveHour: &RateLimit{UsedPercentage: new(59.0), ResetsAt: new(1774656000.0)},
					SevenDay: &RateLimit{UsedPercentage: new(58.0), ResetsAt: new(1774771200.0)},
				},
			},
		},
		{
			name: "current_usage with cache tokens",
			input: `{"cwd":"/tmp","model":{"display_name":"Opus"},` +
				`"context_window":{"used_percentage":42.5,` +
				`"current_usage":{"cache_creation_input_tokens":422,` +
				`"cache_read_input_tokens":123067}}}`,
			want: Data{
				Cwd: "/tmp",
				Model: struct {
					DisplayName string `json:"display_name"`
				}{DisplayName: "Opus"},
				ContextWindow: struct {
					ContextWindowSize int      `json:"context_window_size"`
					UsedPercentage    *float64 `json:"used_percentage"`
					CurrentUsage      *struct {
						InputTokens              int `json:"input_tokens"`
						CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
						CacheReadInputTokens     int `json:"cache_read_input_tokens"`
					} `json:"current_usage"`
				}{
					UsedPercentage: &pct,
					CurrentUsage: &struct {
						InputTokens              int `json:"input_tokens"`
						CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
						CacheReadInputTokens     int `json:"cache_read_input_tokens"`
					}{
						CacheCreationInputTokens: 422,
						CacheReadInputTokens:     123067,
					},
				},
			},
		},
		{
			name:  "current_usage null",
			input: `{"cwd":"/tmp","model":{"display_name":"Opus"},"context_window":{"current_usage":null}}`,
			want: Data{
				Cwd: "/tmp",
				Model: struct {
					DisplayName string `json:"display_name"`
				}{DisplayName: "Opus"},
			},
		},
		{
			name:  "rate_limits null",
			input: `{"cwd":"/tmp","model":{"display_name":"Opus"},"context_window":{},"rate_limits":null}`,
			want: Data{
				Cwd: "/tmp",
				Model: struct {
					DisplayName string `json:"display_name"`
				}{DisplayName: "Opus"},
			},
		},
		{
			name:    "invalid JSON",
			input:   `{not json}`,
			wantErr: true,
		},
		{
			name:    "empty input",
			input:   ``,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := Parse([]byte(tt.input))
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Cwd != tt.want.Cwd {
				t.Errorf("Cwd = %q, want %q", got.Cwd, tt.want.Cwd)
			}
			if got.Model.DisplayName != tt.want.Model.DisplayName {
				t.Errorf("Model.DisplayName = %q, want %q", got.Model.DisplayName, tt.want.Model.DisplayName)
			}
			if got.ContextWindow.ContextWindowSize != tt.want.ContextWindow.ContextWindowSize {
				t.Errorf(
					"ContextWindowSize = %d, want %d",
					got.ContextWindow.ContextWindowSize,
					tt.want.ContextWindow.ContextWindowSize,
				)
			}
			if tt.want.ContextWindow.UsedPercentage == nil {
				if got.ContextWindow.UsedPercentage != nil {
					t.Errorf("UsedPercentage = %v, want nil", *got.ContextWindow.UsedPercentage)
				}
			} else {
				if got.ContextWindow.UsedPercentage == nil {
					t.Fatal("UsedPercentage is nil, want non-nil")
				}
				if *got.ContextWindow.UsedPercentage != *tt.want.ContextWindow.UsedPercentage {
					t.Errorf(
						"UsedPercentage = %v, want %v",
						*got.ContextWindow.UsedPercentage,
						*tt.want.ContextWindow.UsedPercentage,
					)
				}
			}
			if tt.want.ContextWindow.CurrentUsage == nil {
				if got.ContextWindow.CurrentUsage != nil {
					t.Errorf("CurrentUsage = %+v, want nil", got.ContextWindow.CurrentUsage)
				}
			} else {
				if got.ContextWindow.CurrentUsage == nil {
					t.Fatal("CurrentUsage is nil, want non-nil")
				}
				gotCU := got.ContextWindow.CurrentUsage
				wantCU := tt.want.ContextWindow.CurrentUsage
				if gotCU.CacheCreationInputTokens != wantCU.CacheCreationInputTokens {
					t.Errorf("CacheCreationInputTokens = %d, want %d",
						gotCU.CacheCreationInputTokens,
						wantCU.CacheCreationInputTokens)
				}
				if gotCU.CacheReadInputTokens != wantCU.CacheReadInputTokens {
					t.Errorf("CacheReadInputTokens = %d, want %d",
						gotCU.CacheReadInputTokens,
						wantCU.CacheReadInputTokens)
				}
			}
			if got.Exceeds200kTokens != tt.want.Exceeds200kTokens {
				t.Errorf("Exceeds200kTokens = %v, want %v", got.Exceeds200kTokens, tt.want.Exceeds200kTokens)
			}
			assertRateLimits(t, got.RateLimits, tt.want.RateLimits)
		})
	}
}

func assertRateLimit(t *testing.T, prefix string, got, want *RateLimit) {
	t.Helper()
	if want == nil {
		if got != nil {
			t.Errorf("%s: got non-nil, want nil", prefix)
		}
		return
	}
	if got == nil {
		t.Fatalf("%s: got nil, want non-nil", prefix)
	}
	if want.UsedPercentage == nil {
		if got.UsedPercentage != nil {
			t.Errorf("%s.UsedPercentage = %v, want nil", prefix, *got.UsedPercentage)
		}
	} else {
		if got.UsedPercentage == nil {
			t.Fatalf("%s.UsedPercentage is nil, want %v", prefix, *want.UsedPercentage)
		}
		if *got.UsedPercentage != *want.UsedPercentage {
			t.Errorf("%s.UsedPercentage = %v, want %v", prefix, *got.UsedPercentage, *want.UsedPercentage)
		}
	}
	if want.ResetsAt == nil {
		if got.ResetsAt != nil {
			t.Errorf("%s.ResetsAt = %v, want nil", prefix, *got.ResetsAt)
		}
	} else {
		if got.ResetsAt == nil {
			t.Fatalf("%s.ResetsAt is nil, want %v", prefix, *want.ResetsAt)
		}
		if *got.ResetsAt != *want.ResetsAt {
			t.Errorf("%s.ResetsAt = %v, want %v", prefix, *got.ResetsAt, *want.ResetsAt)
		}
	}
}

func assertRateLimits(t *testing.T, got, want *struct {
	FiveHour *RateLimit `json:"five_hour"`
	SevenDay *RateLimit `json:"seven_day"`
},
) {
	t.Helper()
	if want == nil {
		if got != nil {
			t.Errorf("RateLimits: got non-nil, want nil")
		}
		return
	}
	if got == nil {
		t.Fatalf("RateLimits: got nil, want non-nil")
	}
	assertRateLimit(t, "RateLimits.FiveHour", got.FiveHour, want.FiveHour)
	assertRateLimit(t, "RateLimits.SevenDay", got.SevenDay, want.SevenDay)
}

func TestPayloadSchema(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("testdata/stdin_*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no testdata/stdin_*.json files found")
	}

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			t.Parallel()

			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}

			// Strict unmarshal: fails if Claude Code added fields we haven't mapped.
			var p payload
			dec := json.NewDecoder(strings.NewReader(string(data)))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&p); err != nil {
				t.Fatalf(
					"unknown or changed fields in stdin payload: %v\nUpdate payload struct and testdata to match the new schema.",
					err,
				)
			}

			// Sanity checks on required fields.
			if p.Cwd == "" {
				t.Error("cwd is empty")
			}
			if p.Model.DisplayName == "" {
				t.Error("model.display_name is empty")
			}
			if p.Version == "" {
				t.Error("version is empty")
			}
			if p.ContextWindow.ContextWindowSize == 0 {
				t.Error("context_window.context_window_size is 0")
			}
		})
	}
}

func TestCacheMiss(t *testing.T) {
	t.Parallel()

	// payload builds stdin JSON with a 1h prompt cache whose last request was at 1000.
	payload := func(lastMissAt string, cacheRead, cacheCreation int) string {
		return fmt.Sprintf(`{"context_window":{"current_usage":{"input_tokens":2,`+
			`"cache_read_input_tokens":%d,"cache_creation_input_tokens":%d}},`+
			`"prompt_cache":{"ttl":"1h","expires_at":4600,"requests":5,"misses":1,`+
			`"last_miss_at":%s,"last_miss_cause":{"causes":["model_changed"]}}}`,
			cacheRead, cacheCreation, lastMissAt)
	}

	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "no prompt_cache", input: `{"context_window":{}}`, want: false},
		{name: "no miss", input: payload("null", 0, 50000), want: false},
		{name: "latest request missed", input: payload("1000", 10000, 50000), want: true},
		{name: "latest request missed, rounded apart", input: payload("999", 10000, 50000), want: true},
		{name: "miss on an earlier request", input: payload("998", 10000, 50000), want: false},
		{name: "latest request mostly read from cache", input: payload("999", 100000, 584), want: false},
		{name: "latest request wrote too little to miss", input: payload("1000", 0, 1500), want: false},
		{
			name: "expires_at null",
			input: `{"context_window":{"current_usage":{"cache_creation_input_tokens":50000}},` +
				`"prompt_cache":{"ttl":"1h","expires_at":null,"last_miss_at":1000}}`,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			data, err := Parse([]byte(tt.input))
			if err != nil {
				t.Fatal(err)
			}

			got := data.CacheMiss()

			if got != tt.want {
				t.Errorf("CacheMiss() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestContextPct(t *testing.T) {
	t.Parallel()

	// payload builds stdin JSON for a 1M context window.
	payload := func(cacheRead int, usedPct string) string {
		return fmt.Sprintf(`{"context_window":{"context_window_size":1000000,`+
			`"current_usage":{"input_tokens":2,"cache_creation_input_tokens":680,"cache_read_input_tokens":%d},`+
			`"used_percentage":%s}}`,
			cacheRead, usedPct)
	}
	pct := func(f float64) *float64 { return &f }

	tests := []struct {
		name  string
		input string
		want  *float64
	}{
		{name: "no usage yet", input: `{"context_window":{"context_window_size":1000000}}`, want: nil},
		{
			name: "no context window size",
			input: `{"context_window":{"current_usage":{"cache_read_input_tokens":56000},` +
				`"used_percentage":14}}`,
			want: nil,
		},
		{
			name:  "used_percentage of the full window",
			input: payload(159318, "16"),
			want:  pct(16),
		},
		{
			name:  "used_percentage of the auto-compact window",
			input: payload(54439, "14"),
			want:  pct(5.5121),
		},
		{
			name:  "Claude Code 2.1.337 payload",
			input: readTestdata(t, "stdin_pro_opus.json"),
			want:  pct(16.4419),
		},
		{
			name:  "Claude Code 2.1.337 payload against the auto-compact window",
			input: readTestdata(t, "stdin_pro_sonnet.json"),
			want:  pct(5.4746),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			data, err := Parse([]byte(tt.input))
			if err != nil {
				t.Fatal(err)
			}

			got := data.ContextPct()

			if (got == nil) != (tt.want == nil) || (got != nil && math.Abs(*got-*tt.want) > 1e-9) {
				t.Errorf("ContextPct() = %v, want %v", deref(got), deref(tt.want))
			}
		})
	}
}

func TestCompactWindow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "no usage yet", input: `{"context_window":{"context_window_size":1000000}}`, want: 0},
		{
			name: "used_percentage of the full window",
			input: `{"context_window":{"context_window_size":1000000,` +
				`"current_usage":{"cache_read_input_tokens":160000},"used_percentage":16}}`,
			want: 1000000,
		},
		{
			name: "used_percentage of the auto-compact window",
			input: `{"context_window":{"context_window_size":1000000,` +
				`"current_usage":{"cache_read_input_tokens":340000},"used_percentage":85}}`,
			want: 400000,
		},
		{
			name: "rounded used_percentage caps at the full window",
			input: `{"context_window":{"context_window_size":1000000,` +
				`"current_usage":{"cache_read_input_tokens":164000},"used_percentage":16}}`,
			want: 1000000,
		},
		{
			name: "no context window size",
			input: `{"context_window":{"current_usage":{"cache_read_input_tokens":160000},` +
				`"used_percentage":16}}`,
			want: 0,
		},
		{
			name: "zero used_percentage",
			input: `{"context_window":{"context_window_size":1000000,` +
				`"current_usage":{"cache_read_input_tokens":4000},"used_percentage":0}}`,
			want: 0,
		},
		{
			name:  "Claude Code 2.1.337 payload",
			input: readTestdata(t, "stdin_pro_opus.json"),
			want:  401022,
		},
		{
			name:  "Claude Code 2.1.337 payload against the auto-compact window",
			input: readTestdata(t, "stdin_pro_sonnet.json"),
			want:  391043,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			data, err := Parse([]byte(tt.input))
			if err != nil {
				t.Fatal(err)
			}

			got := data.CompactWindow()

			if got != tt.want {
				t.Errorf("CompactWindow() = %d, want %d", got, tt.want)
			}
		})
	}
}

// readTestdata returns the contents of a testdata file.
func readTestdata(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// deref formats a nullable percentage for test failure messages.
func deref(p *float64) string {
	if p == nil {
		return "nil"
	}
	return fmt.Sprint(*p)
}

func TestCacheMissTestdata(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("testdata/stdin_*.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			t.Parallel()
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			data, err := Parse(b)
			if err != nil {
				t.Fatal(err)
			}

			got := data.CacheMiss()

			// Every captured render followed a cache hit.
			if got {
				t.Errorf("CacheMiss() = true, want false")
			}
		})
	}
}
