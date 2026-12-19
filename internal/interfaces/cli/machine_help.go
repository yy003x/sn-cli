package cli

import (
	"fmt"
	"github.com/yy003x/sn-cli/internal/infrastructure/buildinfo"
	"github.com/yy003x/sn-cli/internal/infrastructure/launcher"
	"strings"
)

type helpTopic struct {
	Name    string   `json:"name"`
	Summary string   `json:"summary"`
	Usage   []string `json:"usage"`
}

func printLocalHelp(topic string, out *cliOutput) error {
	topics := []helpTopic{
		{"tui", "Start a configured tool", []string{"sn-cli <profile> [args]"}},
		{"exec", "Execute a CLI profile", []string{"sn-cli exec <profile> [options] [prompt]"}},
		{"call", "Call an API profile", []string{"sn-cli [--json] call <profile> [--raw] [options] [prompt]"}},
		{"auth", "Manage local Codex credentials", []string{"sn-cli auth", "sn-cli [--json] auth login|status|logout openai-codex"}},
		{"doctor", "Inspect local profiles and executables", []string{"sn-cli doctor [--json] [profile]"}},
		{"profile", "Inspect profile declarations", []string{"sn-cli [--json] profile list|show|check [profile]"}},
		{"session", "Control external agents or a file-backed execution session", []string{sessionUsage}},
	}
	names := make([]string, 0, len(topics))
	for _, item := range topics {
		names = append(names, item.Name)
		if item.Name == topic {
			if out.JSON() {
				return out.writeJSON(map[string]any{"name": "sn-cli", "version": buildinfo.Version, "topic": item})
			}
			return out.line("%s\n%s", item.Summary, strings.Join(item.Usage, "\n"))
		}
	}
	if topic != "" {
		return cliValidationf("unknown help topic %q", topic)
	}
	if out.JSON() {
		return out.writeJSON(map[string]any{"name": "sn-cli", "version": buildinfo.Version, "namespaces": append(append([]string{}, names[1:]...), "help", "version"), "topics": names, "commands": topics, "home": "${SN_CLI_HOME:-~/.sn}", "log_root": "<home>/logs"})
	}
	return out.line("%s", usage)
}

func machineDoctor(dir string, args []string, out *cliOutput) error {
	if len(args) > 1 {
		return cliValidationf("usage: sn-cli --json doctor [profile]")
	}
	ids := args
	var err error
	if len(ids) == 0 {
		ids, err = launcher.IDs(dir)
		if err != nil {
			return err
		}
	}
	reports := make([]readiness, 0, len(ids))
	ok := len(ids) > 0
	for _, id := range ids {
		r, _ := inspect(dir, id)
		reports = append(reports, r)
		ok = ok && r.OK
	}
	if err := out.writeJSON(map[string]any{"ok": ok, "profile_count": len(ids), "profiles": reports}); err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("local profile readiness check failed")
	}
	return nil
}
