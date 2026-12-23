package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupMixedProfiles(t *testing.T) string {
	t.Helper()
	home := setup(t, map[string]any{"command": "/bin/echo", "execArgs": []string{}})
	// 使用立即失败的 codex 可执行文件验证真实失败路径，失败的轮次仍落成文件会话。
	codex := filepath.Join(t.TempDir(), "codex")
	if err := os.WriteFile(codex, []byte("#!/bin/sh\nexit 7\n"), 0700); err != nil {
		t.Fatal(err)
	}
	cli, err := json.Marshal(map[string]any{"type": "cli", "command": codex})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "configs", "cx.json"), cli, 0600); err != nil {
		t.Fatal(err)
	}
	return home
}

func TestFileSessionAndProtocolProfilesShareOneHome(t *testing.T) {
	home := setupMixedProfiles(t)
	out, err := command(home, "--json", "profile", "list").Output()
	if err != nil {
		t.Fatal(err)
	}
	var list struct{ Profiles []struct{ ID, Kind string } }
	if err = json.Unmarshal(out, &list); err != nil || len(list.Profiles) != 2 || list.Profiles[0].Kind != "cli" || list.Profiles[1].Kind != "launcher" {
		t.Fatalf("mixed profiles: %s %v", out, err)
	}
	if err := command(home, "--json", "session", "exec", "cx", "hello").Run(); err == nil {
		t.Fatal("expected failing CLI executor error")
	}
	out, err = command(home, "--json", "session", "list").Output()
	if err != nil {
		t.Fatal(err)
	}
	var records struct {
		Sessions []struct {
			ID string `json:"session_id"`
		}
	}
	if err = json.Unmarshal(out, &records); err != nil || len(records.Sessions) != 1 || records.Sessions[0].ID == "" {
		t.Fatalf("file session: %s %v", out, err)
	}
	if out, err = command(home, "--json", "session", "show", "--session-id", records.Sessions[0].ID).CombinedOutput(); err != nil {
		t.Fatalf("show: %s %v", out, err)
	}
}

func TestRemovedAPICommandsPointToSNCode(t *testing.T) {
	home := setup(t, map[string]any{"command": "/bin/echo", "execArgs": []string{}})
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"call", "x"}, `"sn-llm"`},
		{[]string{"call", "--help"}, `"sn-llm"`},
		{[]string{"--json", "call", "x"}, `sn-llm`},
		{[]string{"auth", "status"}, `"sn-code auth"`},
		{[]string{"auth", "logout"}, "manually delete $SN_CLI_HOME/state/auth.json (default ~/.sn/state/auth.json)"},
		{[]string{"--json", "auth", "logout"}, "Logging out of sn-code leaves old sn-cli credentials on disk"},
		{[]string{"--json", "session", "call", "tool", "hello"}, `sn-llm --request-file`},
	} {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			cmd := command(home, test.args...)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err == nil || len(out) != 0 || !strings.Contains(stderr.String(), test.want) {
				t.Fatalf("%v: stdout=%s stderr=%s", err, out, &stderr)
			}
		})
	}
}

func TestAPIProfileFileFailsWithMigrationHint(t *testing.T) {
	home := setup(t, map[string]any{"command": "/bin/echo", "execArgs": []string{}})
	path := filepath.Join(home, "configs", "api-cx.json")
	api := `{"type":"api","driver":"openai-chat-completions","model":"example"}`
	if err := os.WriteFile(path, []byte(api), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--json", "profile", "list"},
		{"--json", "session", "exec", "tool", "hello"},
		{"--json", "exec", "api-cx", "hello"},
		{"api-cx", "hello"},
		{"exec", "api-cx", "hello"},
		{"profile", "check", "api-cx"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			cmd := command(home, args...)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err == nil || len(out) != 0 ||
				!strings.Contains(stderr.String(), "moved to sn-code") ||
				!strings.Contains(stderr.String(), "api-cx.json") {
				t.Fatalf("%v: stdout=%s stderr=%s", err, out, &stderr)
			}
			if args[0] == "--json" {
				assertMachineErrorCode(t, stderr.Bytes(), "invalid_request")
			}
		})
	}
}

func TestMissingProfileDirectoryRemainsInternalError(t *testing.T) {
	out, err := command(t.TempDir(), "--json", "profile", "list").CombinedOutput()
	if err == nil {
		t.Fatal("expected missing config directory to fail")
	}
	assertMachineErrorCode(t, out, "internal")
}

func assertMachineErrorCode(t *testing.T, data []byte, want string) {
	t.Helper()
	var result struct{ Error struct{ Code string } }
	if err := json.Unmarshal(data, &result); err != nil || result.Error.Code != want {
		t.Fatalf("want error code %q, got %s (decode error %v)", want, data, err)
	}
}
