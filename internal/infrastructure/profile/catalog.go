// Package profile owns the unified user-facing Profile catalog: typed CLI
// command Profiles and untyped launcher Profiles. LLM API Profiles live in
// sn-code and are rejected here.
package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yy003x/sn-cli/internal/domain/profileid"
	"github.com/yy003x/sn-cli/internal/infrastructure/command"
	"github.com/yy003x/sn-cli/internal/infrastructure/launcher"
	"github.com/yy003x/sn-cli/internal/infrastructure/strictjson"
)

const maxProfileBytes int64 = 1 << 20

type Kind string

const (
	KindCommand  Kind = "cli"
	KindLauncher Kind = "launcher"
)

// removedAPIType 是已迁移到 sn-code 的 API Profile 类型值；遇到时显式报错并给出迁移指引，
// 不静默跳过，避免用户误以为配置仍然生效。
const removedAPIType = "api"

// ErrAPIProfileMoved 标记 type=api 配置文件；入口据此在普通启动路径也给出迁移指引。
var ErrAPIProfileMoved = errors.New(
	"API Profiles moved to sn-code; use \"sn-llm\" " +
		"(models are configured in sn-code models.json) and remove " +
		"this file from the profile config directory",
)

var ReservedIDs = []string{"list", "show", "check"}

type Entry struct {
	ID       string            `json:"id"`
	Kind     Kind              `json:"kind"`
	Command  *command.Profile  `json:"command,omitempty"`
	Launcher *launcher.Profile `json:"launcher,omitempty"`
}

type Catalog struct {
	commands  *command.Catalog
	launchers map[string]launcher.Profile
	entries   map[string]Kind
}

type cliConfig struct {
	Type string `json:"type"`
	command.Profile
}

func Load(configDir string, reservedIDs ...string) (*Catalog, error) {
	info, err := os.Lstat(configDir)
	if err != nil {
		return nil, fmt.Errorf("inspect profile config directory: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, fmt.Errorf("profile config path must be a directory, not a symlink")
	}
	files, err := os.ReadDir(configDir)
	if err != nil {
		return nil, fmt.Errorf("read profile config directory: %w", err)
	}
	sort.Slice(files, func(left, right int) bool {
		return files[left].Name() < files[right].Name()
	})
	commands := make(map[string]command.Profile)
	launchers := make(map[string]launcher.Profile)
	allReservedIDs := append([]string(nil), ReservedIDs...)
	allReservedIDs = append(allReservedIDs, reservedIDs...)
	for _, file := range files {
		name := file.Name()
		if file.IsDir() || file.Type()&os.ModeSymlink != 0 ||
			filepath.Ext(name) != ".json" {
			return nil, fmt.Errorf(
				"profile config directory contains unsupported entry %q", name,
			)
		}
		id := strings.TrimSuffix(name, ".json")
		if err := profileid.Validate(id); err != nil {
			return nil, fmt.Errorf("profile config file %q: %w", name, err)
		}
		if contains(allReservedIDs, id) {
			return nil, fmt.Errorf("profile %q conflicts with a reserved profile ID", id)
		}
		entry, err := ReadEntry(configDir, id)
		if err != nil {
			return nil, err
		}
		switch entry.Kind {
		case KindLauncher:
			launchers[id] = *entry.Launcher
		case KindCommand:
			commands[id] = *entry.Command
		}
	}
	commandCatalog, err := command.NewCatalog(commands, allReservedIDs...)
	if err != nil {
		return nil, err
	}
	catalog, err := NewCatalog(commandCatalog)
	if err != nil {
		return nil, err
	}
	catalog.launchers = launchers
	for id := range launchers {
		catalog.entries[id] = KindLauncher
	}
	return catalog, nil
}

// ReadEntry 同一次严格读取完成配置分类和校验，展示与执行使用同一份声明。
func ReadEntry(dir, id string) (Entry, error) {
	if err := profileid.Validate(id); err != nil {
		return Entry{}, err
	}
	if contains(profileid.ReservedNamespaces(), id) {
		return Entry{}, fmt.Errorf("profile ID %q is a reserved sn-cli command name", id)
	}
	path := filepath.Join(dir, id+".json")
	raw := map[string]json.RawMessage{}
	if err := strictjson.ReadRegularFile(path, maxProfileBytes, &raw); err != nil {
		return Entry{}, err
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return Entry{}, err
	}
	tag, typed := raw["type"]
	if !typed {
		p, err := launcher.Decode(id, data)
		if err != nil {
			return Entry{}, err
		}
		return Entry{ID: id, Kind: KindLauncher, Launcher: &p}, nil
	}
	cmd, err := decodeTyped(path, tag, data)
	if err != nil {
		return Entry{}, err
	}
	return Entry{ID: id, Kind: KindCommand, Command: &cmd}, nil
}

func decodeTyped(path string, typeValue json.RawMessage, data []byte) (command.Profile, error) {
	var profileType string
	if err := json.Unmarshal(typeValue, &profileType); err != nil {
		return command.Profile{}, fmt.Errorf("%s: type must be a string", path)
	}
	// API Profile 先于严格解码报错，旧文件无论字段是否合法都得到同一条迁移指引。
	if profileType == removedAPIType {
		return command.Profile{}, fmt.Errorf("%s: %w", path, ErrAPIProfileMoved)
	}
	if Kind(profileType) != KindCommand {
		return command.Profile{}, fmt.Errorf(
			"%s: type must be %q", path, KindCommand,
		)
	}
	if err := strictjson.RejectNulls(data, func(parts []string) bool {
		return len(parts) == 2 && parts[0] == "env"
	}); err != nil {
		return command.Profile{}, fmt.Errorf("%s: %w", path, err)
	}
	var config cliConfig
	if err := strictjson.Decode(
		bytes.NewReader(data), int64(len(data)), &config,
	); err != nil {
		return command.Profile{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := command.CheckProfile(config.Profile); err != nil {
		return command.Profile{}, fmt.Errorf("%s: %w", path, err)
	}
	return config.Profile, nil
}

func NewCatalog(commands *command.Catalog) (*Catalog, error) {
	if commands == nil {
		return nil, fmt.Errorf("command catalog is required")
	}
	entries := make(map[string]Kind, len(commands.IDs()))
	for _, id := range commands.IDs() {
		entries[id] = KindCommand
	}
	return &Catalog{commands: commands, entries: entries}, nil
}

func (catalog *Catalog) Resolve(id string) (Entry, bool) {
	if catalog == nil {
		return Entry{}, false
	}
	switch catalog.entries[id] {
	case KindLauncher:
		v := catalog.launchers[id]
		return Entry{ID: id, Kind: KindLauncher, Launcher: &v}, true
	case KindCommand:
		value, exists := catalog.commands.Get(id)
		if !exists {
			return Entry{}, false
		}
		return Entry{ID: id, Kind: KindCommand, Command: &value}, true
	default:
		return Entry{}, false
	}
}

func (catalog *Catalog) Entries() []Entry {
	if catalog == nil {
		return nil
	}
	ids := make([]string, 0, len(catalog.entries))
	for id := range catalog.entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	values := make([]Entry, 0, len(ids))
	for _, id := range ids {
		value, _ := catalog.Resolve(id)
		values = append(values, value)
	}
	return values
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
