// Capture reads the latest stdin snapshot from a profile and saves it as a
// testdata file.
//
// The config-dir flag determines which profile to capture from:
//   - Default (~/.claude): stdin at /tmp/claudeline/stdin.json
//   - Custom (e.g. ~/.claude-work): stdin with a hash suffix,
//     e.g. /tmp/claudeline/stdin-fbb791ba.json
//
// For each profile, it:
//  1. Reads the stdin snapshot (written by claudeline -debug on each render)
//  2. Resolves the subscription plan from the profile's credentials (Keychain → file fallback)
//  3. Parses the model from the payload
//  4. Sanitizes sensitive fields (paths, cost)
//  5. Saves the payload as internal/stdin/testdata/stdin_<plan>_<model>.json
//
// Prerequisites: claudeline must be running with -debug enabled for the profile
// you want to capture.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	configDir := flag.String("config-dir", "~/.claude", "Claude config directory (e.g. ~/.claude-work)")
	flag.Parse()
	if err := capture(context.Background(), *configDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func capture(ctx context.Context, configDirFlag string) error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working dir: %w", err)
	}

	// Expand ~ in the config dir path.
	configDir := expandHome(configDirFlag)

	// Determine the file suffix. The default ~/.claude profile
	// has no CLAUDE_CONFIG_DIR set, so it uses no suffix.
	var suffix string
	defaultDir := filepath.Join(mustUserHomeDir(), ".claude")
	if configDir != defaultDir {
		h := sha256.Sum256([]byte(configDir))
		suffix = fmt.Sprintf("-%x", h[:4])
	}

	// Read the stdin snapshot written by claudeline -debug.
	stdinPath := filepath.Join(claudelineCacheDir(), "stdin"+suffix+".json")
	rawJSONBytes, err := os.ReadFile(stdinPath)
	if err != nil {
		return fmt.Errorf("read stdin snapshot %s: %w — run claudeline with -debug first", stdinPath, err)
	}
	rawJSON := string(rawJSONBytes)

	// Parse model.
	var payload struct {
		Model struct {
			ID string `json:"id"`
		} `json:"model"`
	}
	if err := json.Unmarshal([]byte(rawJSON), &payload); err != nil {
		return fmt.Errorf("parse stdin JSON: %w", err)
	}

	// Determine the name prefix: provider (if detected) or subscription plan.
	var namePrefix string
	if provider := detectProvider(); provider != "" {
		namePrefix = provider
	} else {
		plan, err := resolvePlanName(ctx, configDir)
		if err != nil {
			// No OAuth credentials found — likely API key usage without the
			// env var set in this shell. Fall back to "api" as the prefix.
			fmt.Printf("warning: could not resolve subscription plan: %v — assuming API/provider usage\n", err)
			namePrefix = "api"
		} else {
			namePrefix = plan
		}
	}

	// Sanitize and pretty-print.
	var m map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &m); err != nil {
		return fmt.Errorf("parse JSON: %w", err)
	}
	sanitizePayload(m)
	formatted, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("format JSON: %w", err)
	}

	model := modelShortName(payload.Model.ID)
	filename := fmt.Sprintf("stdin_%s_%s.json", namePrefix, model)
	stdinTestdata := filepath.Join(dir, "internal", "stdin", "testdata")
	outPath := filepath.Join(stdinTestdata, filename)
	if err := os.MkdirAll(stdinTestdata, 0o755); err != nil {
		return fmt.Errorf("create testdata dir: %w", err)
	}
	if err := os.WriteFile(outPath, append(formatted, '\n'), 0o644); err != nil {
		return fmt.Errorf("write testdata: %w", err)
	}

	fmt.Printf("saved %s\n", outPath)

	// Also capture sanitized credentials and extract access token for usage capture.
	var accessToken string
	credsJSON, credsErr := readCredentials(ctx, configDir)
	switch {
	case credsErr == nil:
		// Extract access token before sanitization replaces it.
		if oauth, ok := credsJSON["claudeAiOauth"].(map[string]any); ok {
			accessToken, _ = oauth["accessToken"].(string)
		}
		sanitizeCredentials(credsJSON)
		formattedCreds, err := json.MarshalIndent(credsJSON, "", "  ")
		if err != nil {
			return fmt.Errorf("format credentials JSON: %w", err)
		}
		credsFile := fmt.Sprintf("creds_%s.json", namePrefix)
		credsTestdata := filepath.Join(dir, "internal", "creds", "testdata")
		if err := os.MkdirAll(credsTestdata, 0o755); err != nil {
			return fmt.Errorf("create creds testdata dir: %w", err)
		}
		credsPath := filepath.Join(credsTestdata, credsFile)
		if err := os.WriteFile(credsPath, append(formattedCreds, '\n'), 0o644); err != nil {
			return fmt.Errorf("write credentials testdata: %w", err)
		}
		fmt.Printf("saved %s\n", credsPath)
	case detectProvider() != "":
		// Provider users (API key, Bedrock, Vertex, Foundry) have no OAuth credentials — expected, nothing to capture.
	default:
		fmt.Printf("skipping credentials capture: %v\n", credsErr)
	}

	// Also capture usage API response. API key users have no OAuth token for
	// the usage endpoint — skip silently.
	if accessToken != "" {
		usageJSON, usageErr := fetchUsageJSON(ctx, accessToken)
		if usageErr != nil {
			fmt.Printf("skipping usage capture: %v\n", usageErr)
		} else {
			formattedUsage, err := json.MarshalIndent(usageJSON, "", "  ")
			if err != nil {
				return fmt.Errorf("format usage JSON: %w", err)
			}
			usageTestdata := filepath.Join(dir, "internal", "usage", "testdata")
			if err := os.MkdirAll(usageTestdata, 0o755); err != nil {
				return fmt.Errorf("create usage testdata dir: %w", err)
			}
			usageFile := fmt.Sprintf("usage_%s.json", namePrefix)
			usagePath := filepath.Join(usageTestdata, usageFile)
			if err := os.WriteFile(usagePath, append(formattedUsage, '\n'), 0o644); err != nil {
				return fmt.Errorf("write usage testdata: %w", err)
			}
			fmt.Printf("saved %s\n", usagePath)
		}
	}

	// Also capture status API response.
	statusJSON, statusErr := fetchStatusJSON(ctx)
	if statusErr != nil {
		fmt.Printf("skipping status capture: %v\n", statusErr)
	} else {
		formattedStatus, err := json.MarshalIndent(statusJSON, "", "  ")
		if err != nil {
			return fmt.Errorf("format status JSON: %w", err)
		}
		statusTestdata := filepath.Join(dir, "internal", "status", "testdata")
		if err := os.MkdirAll(statusTestdata, 0o755); err != nil {
			return fmt.Errorf("create status testdata dir: %w", err)
		}
		statusPath := filepath.Join(statusTestdata, "status.json")
		if err := os.WriteFile(statusPath, append(formattedStatus, '\n'), 0o644); err != nil {
			return fmt.Errorf("write status testdata: %w", err)
		}
		fmt.Printf("saved %s\n", statusPath)
	}

	// Also capture GitHub release tag.
	releaseJSON, releaseErr := fetchReleaseJSON(ctx)
	if releaseErr != nil {
		fmt.Printf("skipping release capture: %v\n", releaseErr)
	} else {
		tagName, _ := releaseJSON["tag_name"].(string)
		if tagName == "" {
			fmt.Printf("skipping release capture: no tag_name in response\n")
		} else {
			minimal := map[string]string{"tag_name": tagName}
			formattedRelease, err := json.MarshalIndent(minimal, "", "  ")
			if err != nil {
				return fmt.Errorf("format release JSON: %w", err)
			}
			releaseTestdata := filepath.Join(dir, "internal", "update", "testdata")
			if err := os.MkdirAll(releaseTestdata, 0o755); err != nil {
				return fmt.Errorf("create release testdata dir: %w", err)
			}
			releasePath := filepath.Join(releaseTestdata, "release.json")
			if err := os.WriteFile(releasePath, append(formattedRelease, '\n'), 0o644); err != nil {
				return fmt.Errorf("write release testdata: %w", err)
			}
			fmt.Printf("saved %s\n", releasePath)
		}
	}

	return nil
}

// expandHome replaces a leading ~ with the user's home directory.
func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") || path == "~" {
		return filepath.Join(mustUserHomeDir(), path[1:])
	}
	return path
}

// mustUserHomeDir returns the user's home directory or panics.
func mustUserHomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		panic(fmt.Sprintf("get home dir: %v", err))
	}
	return home
}

// sanitizePayload removes or replaces sensitive fields in a stdin payload map
// before writing to testdata. Mutates the map in place.
func sanitizePayload(m map[string]any) {
	// Identity.
	setNestedString(m, "sanitized-session-id", "session_id")
	setNestedString(m, "sanitized-session-name", "session_name")
	setNestedString(m, "sanitized-prompt-id", "prompt_id")

	// Paths.
	setNestedString(m, "/sanitized/transcript.jsonl", "transcript_path")
	setNestedString(m, "/sanitized/project", "cwd")
	setNestedString(m, "/sanitized/scratchpad", "scratchpad_dir")
	if ws, ok := m["workspace"].(map[string]any); ok {
		setNestedString(ws, "/sanitized/project", "current_dir")
		setNestedString(ws, "/sanitized/project", "project_dir")
		if dirs, ok := ws["added_dirs"].([]any); ok {
			for i := range dirs {
				dirs[i] = "/sanitized/added_dir"
			}
		}
		if repo, ok := ws["repo"].(map[string]any); ok {
			setNestedString(repo, "sanitized", "owner")
			setNestedString(repo, "sanitized", "name")
		}
	}

	// Output style — user-specific.
	if style, ok := m["output_style"].(map[string]any); ok {
		setNestedString(style, "default", "name")
	}

	// PR — the URL reveals owner and repository name.
	if pr, ok := m["pr"].(map[string]any); ok {
		setNestedString(pr, "https://sanitized.example.com/pull", "url")
	}

	// Cost — cumulative spending and session timing.
	if cost, ok := m["cost"].(map[string]any); ok {
		cost["total_cost_usd"] = 0
		cost["total_duration_ms"] = 0
		cost["total_api_duration_ms"] = 0
		cost["total_lines_added"] = 0
		cost["total_lines_removed"] = 0
	}
}

// setNestedString sets a key in a map to the given string value.
func setNestedString(m map[string]any, value, key string) {
	if _, ok := m[key]; ok {
		m[key] = value
	}
}

// claudelineCacheDir mirrors claudeline's cacheDir() — /tmp/claudeline on non-Windows.
func claudelineCacheDir() string {
	base := "/tmp"
	if runtime.GOOS == "windows" {
		base = os.TempDir()
	}
	return filepath.Join(base, "claudeline")
}

// resolvePlanName reads credentials for a specific config dir and returns the
// lowercase plan name. It tries the macOS Keychain first, falling back to the
// credentials file on disk.
func resolvePlanName(ctx context.Context, configDir string) (string, error) {
	type creds struct {
		ClaudeAiOauth struct {
			SubscriptionType string `json:"subscriptionType"`
		} `json:"claudeAiOauth"`
	}

	// Compute the keychain suffix for this config dir.
	var keychainSuffix string
	defaultDir := filepath.Join(mustUserHomeDir(), ".claude")
	if configDir != defaultDir {
		h := sha256.Sum256([]byte(configDir))
		keychainSuffix = fmt.Sprintf("-%x", h[:4])
	}

	// Try macOS keychain first.
	if runtime.GOOS == "darwin" {
		serviceName := "Claude Code-credentials" + keychainSuffix
		ctx, cancel := context.WithTimeout(ctx, 5_000_000_000) // 5s
		defer cancel()
		out, err := exec.CommandContext(ctx,
			"/usr/bin/security", "find-generic-password",
			"-s", serviceName, "-w",
		).Output()
		if err == nil {
			var c creds
			if err := json.Unmarshal(out, &c); err == nil {
				if plan := planName(c.ClaudeAiOauth.SubscriptionType); plan != "" {
					return plan, nil
				}
			}
		}
	}

	// File fallback.
	data, err := os.ReadFile(filepath.Join(configDir, ".credentials.json"))
	if err != nil {
		return "", fmt.Errorf("read credentials: %w", err)
	}
	var c creds
	if err := json.Unmarshal(data, &c); err != nil {
		return "", fmt.Errorf("parse credentials: %w", err)
	}
	plan := planName(c.ClaudeAiOauth.SubscriptionType)
	if plan == "" {
		return "", fmt.Errorf("unknown subscription type: %q", c.ClaudeAiOauth.SubscriptionType)
	}
	return plan, nil
}

// planName mirrors claudeline's planName() but returns lowercase for filenames.
func planName(subType string) string {
	lower := strings.ToLower(subType)
	switch {
	case strings.Contains(lower, "pro"):
		return "pro"
	case strings.Contains(lower, "max"):
		return "max"
	case strings.Contains(lower, "team"):
		return "team"
	case strings.Contains(lower, "enterprise"):
		return "enterprise"
	default:
		return ""
	}
}

// detectProvider returns the API provider name based on environment variables.
// Returns empty string if no API provider is detected (subscription mode).
// Mirrors internal/creds.Provider().
func detectProvider() string {
	switch {
	case os.Getenv("CLAUDE_CODE_USE_BEDROCK") == "1":
		return "bedrock"
	case os.Getenv("CLAUDE_CODE_USE_VERTEX") == "1":
		return "vertex"
	case os.Getenv("CLAUDE_CODE_USE_FOUNDRY") == "1":
		return "foundry"
	case os.Getenv("ANTHROPIC_API_KEY") != "" || os.Getenv("ANTHROPIC_AUTH_TOKEN") != "":
		return "api"
	default:
		return ""
	}
}

// readCredentials reads the raw credentials JSON as a generic map.
// Tries macOS Keychain first, falls back to the credentials file.
func readCredentials(ctx context.Context, configDir string) (map[string]any, error) {
	// Compute the keychain suffix for this config dir.
	var keychainSuffix string
	defaultDir := filepath.Join(mustUserHomeDir(), ".claude")
	if configDir != defaultDir {
		h := sha256.Sum256([]byte(configDir))
		keychainSuffix = fmt.Sprintf("-%x", h[:4])
	}

	// Try macOS keychain first.
	if runtime.GOOS == "darwin" {
		serviceName := "Claude Code-credentials" + keychainSuffix
		ctx, cancel := context.WithTimeout(ctx, 5_000_000_000) // 5s
		defer cancel()
		out, err := exec.CommandContext(ctx,
			"/usr/bin/security", "find-generic-password",
			"-s", serviceName, "-w",
		).Output()
		if err == nil {
			var m map[string]any
			if err := json.Unmarshal(out, &m); err == nil {
				return m, nil
			}
		}
	}

	// File fallback.
	data, err := os.ReadFile(filepath.Join(configDir, ".credentials.json"))
	if err != nil {
		return nil, fmt.Errorf("read credentials: %w", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse credentials: %w", err)
	}
	return m, nil
}

// sanitizeCredentials replaces sensitive values in the credentials map.
// Mutates the map in place.
func sanitizeCredentials(m map[string]any) {
	if oauth, ok := m["claudeAiOauth"].(map[string]any); ok {
		setNestedString(oauth, "sanitized", "accessToken")
		setNestedString(oauth, "sanitized", "refreshToken")
		setNestedString(oauth, "sanitized", "accountUuid")
		setNestedString(oauth, "sanitized", "organizationUuid")
		if _, ok := oauth["expiresAt"]; ok {
			oauth["expiresAt"] = 0
		}
	}
	if mcp, ok := m["mcpOAuth"].(map[string]any); ok {
		// Replace all server entries with a single sanitized entry
		// to avoid leaking server IDs (e.g. "github|a1b2c3d4e5f60718").
		sanitized := make(map[string]any, len(mcp))
		i := 0
		for _, v := range mcp {
			if server, ok := v.(map[string]any); ok {
				setNestedString(server, "sanitized", "accessToken")
				setNestedString(server, "sanitized", "refreshToken")
				setNestedString(server, "sanitized", "clientId")
				setNestedString(server, "https://sanitized.example.com", "issuer")
				setNestedString(server, "sanitized", "serverName")
				setNestedString(server, "https://sanitized.example.com", "serverUrl")
				if _, ok := server["expiresAt"]; ok {
					server["expiresAt"] = 0
				}
				if ds, ok := server["discoveryState"].(map[string]any); ok {
					setNestedString(ds, "https://sanitized.example.com/oauth", "authorizationServerUrl")
					setNestedString(ds, "https://sanitized.example.com/.well-known", "resourceMetadataUrl")
				}
				sanitized[fmt.Sprintf("server|sanitized_%d", i)] = server
				i++
			}
		}
		m["mcpOAuth"] = sanitized
	}
}

// fetchUsageJSON fetches the usage API response as a generic map.
func fetchUsageJSON(ctx context.Context, token string) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(ctx, 5_000_000_000) // 5s
	defer cancel()
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, "https://api.anthropic.com/api/oauth/usage", nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Anthropic-Beta", "oauth-2025-04-20")
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	var m map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return m, nil
}

// fetchStatusJSON fetches the status API response as a generic map.
func fetchStatusJSON(ctx context.Context) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(ctx, 5_000_000_000) // 5s
	defer cancel()
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, "https://status.claude.com/api/v2/status.json", nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	var m map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return m, nil
}

// fetchReleaseJSON fetches the GitHub releases API response as a generic map.
func fetchReleaseJSON(ctx context.Context) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(ctx, 5_000_000_000) // 5s
	defer cancel()
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, "https://api.github.com/repos/fredrikaverpil/claudeline/releases/latest", nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "claudeline")
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	var m map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return m, nil
}

// modelShortName extracts a short model name from a Claude model ID.
// e.g. "claude-opus-4-6[1m]" → "opus", "claude-sonnet-4-6" → "sonnet".
func modelShortName(id string) string {
	for _, name := range []string{"opus", "sonnet", "haiku"} {
		if strings.Contains(id, name) {
			return name
		}
	}
	s := strings.ReplaceAll(id, "[", "")
	s = strings.ReplaceAll(s, "]", "")
	return s
}
