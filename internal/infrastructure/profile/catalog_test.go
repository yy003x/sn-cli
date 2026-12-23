package profile

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yy003x/sn-cli/internal/infrastructure/command"
	"github.com/yy003x/sn-cli/internal/testkit/reporoot"
)

func TestLoadResolvesCLIAndLauncherProfilesFromOneDirectory(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "configs")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(configDir, "cx.json"),
		[]byte(`{"type":"cli","command":"codex","model":"fixture"}`),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(configDir, "sn-llm.json"),
		[]byte(`{"command":"sn-llm","execArgs":[]}`),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	catalog, err := Load(configDir)
	if err != nil {
		t.Fatal(err)
	}
	entries := catalog.Entries()
	if len(entries) != 2 ||
		entries[0].ID != "cx" || entries[0].Kind != KindCommand ||
		entries[1].ID != "sn-llm" || entries[1].Kind != KindLauncher {
		t.Fatalf("entries=%#v", entries)
	}
	commandEntry, exists := catalog.Resolve("cx")
	if !exists || commandEntry.Command == nil || commandEntry.Launcher != nil {
		t.Fatalf("command entry=%#v exists=%v", commandEntry, exists)
	}
}

func TestLoadRejectsAPIProfileWithMigrationHint(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "configs")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(configDir, "cx.json"),
		[]byte(`{"type":"cli","command":"codex"}`),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	apiPath := filepath.Join(configDir, "api-cx.json")
	if err := os.WriteFile(
		apiPath,
		[]byte(`{"type":"api","driver":"openai-chat-completions","model":"fixture"}`),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	_, loadErr := Load(configDir)
	_, readErr := ReadEntry(configDir, "api-cx")
	for _, err := range []error{loadErr, readErr} {
		if !errors.Is(err, ErrAPIProfileMoved) {
			t.Fatalf("error=%v, want ErrAPIProfileMoved", err)
		}
		for _, want := range []string{
			apiPath, "moved to sn-code", "sn-llm", "models.json", "remove",
		} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("error=%q, want %q", err, want)
			}
		}
	}
}

func TestLoadAllowsUnreservedProfileIDs(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "configs")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"work", "open"} {
		if err := os.WriteFile(
			filepath.Join(configDir, id+".json"),
			[]byte(`{"type":"cli","command":"codex"}`),
			0o600,
		); err != nil {
			t.Fatal(err)
		}
	}
	catalog, err := Load(configDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"work", "open"} {
		entry, exists := catalog.Resolve(id)
		if !exists || entry.Kind != KindCommand {
			t.Fatalf("profile %q entry=%#v exists=%v", id, entry, exists)
		}
	}
}

func TestSourceProfilesUseCurrentUnifiedProtocol(t *testing.T) {
	files, err := filepath.Glob(
		filepath.Join(reporoot.Root(t), "configs", "*.json"),
	)
	if err != nil {
		t.Fatal(err)
	}
	required := map[string]bool{"sn-llm.json": true}
	for _, file := range files {
		delete(required, filepath.Base(file))
		entry, err := ReadEntry(filepath.Dir(file), strings.TrimSuffix(filepath.Base(file), ".json"))
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if entry.Kind == KindCommand {
			if err := command.CheckProfile(*entry.Command); err != nil {
				t.Fatalf("%s: %v", file, err)
			}
		}
	}
	if len(required) != 0 {
		t.Fatalf("source profiles are missing required files: %v", required)
	}
}

func TestLoadRejectsInvalidUnifiedProfileFiles(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		fileName  string
		content   string
		errorText string
	}{
		{
			name: "invalid_type", fileName: "cx.json",
			content:   `{"type":"other","command":"codex"}`,
			errorText: "type must be",
		},
		{
			name: "cross_domain_field", fileName: "cx.json",
			content:   `{"type":"cli","command":"codex","endpoint":"https://example.invalid/v1"}`,
			errorText: "unknown field",
		},
		{
			name: "unknown_cli_field", fileName: "cx.json",
			content:   `{"type":"cli","command":"codex","unexpected":true}`,
			errorText: "unknown field",
		},
		{
			name: "reserved_show", fileName: "show.json",
			content:   `{"type":"cli","command":"codex"}`,
			errorText: "reserved profile ID",
		},
		{
			name: "reserved_list", fileName: "list.json",
			content:   `{"type":"cli","command":"codex"}`,
			errorText: "reserved profile ID",
		},
		{
			name: "reserved_check", fileName: "check.json",
			content:   `{"type":"cli","command":"codex"}`,
			errorText: "reserved profile ID",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			configDir := filepath.Join(t.TempDir(), "configs")
			if err := os.MkdirAll(configDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(
				filepath.Join(configDir, testCase.fileName),
				[]byte(testCase.content),
				0o600,
			); err != nil {
				t.Fatal(err)
			}
			_, err := Load(configDir)
			if err == nil || !strings.Contains(err.Error(), testCase.errorText) {
				t.Fatalf("error=%v", err)
			}
		})
	}
}

func TestLoadRejectsCallerReservedProfileID(t *testing.T) {
	for _, id := range []string{"profile", "session", "custom", "extra"} {
		t.Run(id, func(t *testing.T) {
			configDir := filepath.Join(t.TempDir(), "configs")
			if err := os.MkdirAll(configDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(
				filepath.Join(configDir, id+".json"),
				[]byte(`{"type":"cli","command":"codex"}`),
				0o600,
			); err != nil {
				t.Fatal(err)
			}
			_, err := Load(
				configDir, "profile", "session", "custom", "extra",
			)
			if err == nil || !strings.Contains(
				err.Error(), "reserved profile ID",
			) {
				t.Fatalf("error=%v", err)
			}
		})
	}
}

func TestEntriesReturnsDefensiveCopies(t *testing.T) {
	catalog, err := NewCatalog(testCommandCatalog(t))
	if err != nil {
		t.Fatal(err)
	}
	first := catalog.Entries()
	second := catalog.Entries()
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("first=%#v second=%#v", first, second)
	}
	first[0].ID = "mutated"
	if catalog.Entries()[0].ID == "mutated" {
		t.Fatal("catalog entries were mutated")
	}
}

func testCommandCatalog(t *testing.T) *command.Catalog {
	t.Helper()
	commands, err := command.NewCatalog(map[string]command.Profile{
		"cx": {
			Command: "codex", Model: "fixture",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return commands
}
