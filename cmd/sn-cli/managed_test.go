package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestFileSessionAndProtocolProfilesShareOneHome(t *testing.T) {
	home := setup(t, map[string]any{"command": "/bin/echo", "execArgs": []string{}})
	// 使用缺少凭据的 API 配置验证真实失败路径，无需请求模型。
	api := `{"type":"api","driver":"anthropic-messages","base_url":"https://example.invalid","model":"example","headers":{"x-api-key":"${SN_TEST_OFFLINE_KEY}"},"parameters":{"max_tokens":32},"timeout":"1s"}`
	t.Setenv("SN_TEST_OFFLINE_KEY", "")
	if err := os.WriteFile(filepath.Join(home, "configs", "api.json"), []byte(api), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := command(home, "--json", "profile", "list").Output()
	if err != nil {
		t.Fatal(err)
	}
	var list struct{ Profiles []struct{ ID, Kind string } }
	if err = json.Unmarshal(out, &list); err != nil || len(list.Profiles) != 2 || list.Profiles[0].Kind != "api" || list.Profiles[1].Kind != "launcher" {
		t.Fatalf("mixed profiles: %s %v", out, err)
	}
	if err := command(home, "--json", "session", "call", "api", "hello").Run(); err == nil {
		t.Fatal("expected missing credential error")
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
	if _, err = os.Stat(filepath.Join(home, "state", "runtime.db")); !os.IsNotExist(err) {
		t.Fatalf("unexpected SQLite state: %v", err)
	}
}
