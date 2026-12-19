package layout

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const HomeEnv = "SN_CLI_HOME"

// Paths 只列出 sn-cli 自己读写的目录；home 下的其他子目录不属于本产品。
type Paths struct {
	Home        string
	ConfigDir   string
	SessionsDir string
	LogsDir     string
	StateDir    string
	AuthFile    string
}

func Resolve() (Paths, error) {
	home := strings.TrimSpace(os.Getenv(HomeEnv))
	if home == "" {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return Paths{}, fmt.Errorf("resolve user home: %w", err)
		}
		home = filepath.Join(userHome, ".sn")
	}
	return FromHome(home)
}

func FromHome(home string) (Paths, error) {
	home = strings.TrimSpace(home)
	if home == "" {
		return Paths{}, fmt.Errorf("sn-cli home is required")
	}
	if home == "~" || strings.HasPrefix(home, "~/") {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return Paths{}, fmt.Errorf("resolve user home: %w", err)
		}
		if home == "~" {
			home = userHome
		} else {
			home = filepath.Join(userHome, strings.TrimPrefix(home, "~/"))
		}
	}
	absolute, err := CanonicalHome(home)
	if err != nil {
		return Paths{}, fmt.Errorf("resolve sn-cli home %q: %w", home, err)
	}
	stateDir := filepath.Join(absolute, "state")
	return Paths{
		Home:        absolute,
		ConfigDir:   filepath.Join(absolute, "configs"),
		SessionsDir: filepath.Join(absolute, "sessions"),
		LogsDir:     filepath.Join(absolute, "logs"),
		StateDir:    stateDir,
		AuthFile:    filepath.Join(stateDir, "auth.json"),
	}, nil
}

// CanonicalHome 先解析已存在的 home（或最近的已存在祖先）再拼接缺失部分，
// 保证所有进程得到同一个状态根；home 本身是软链接时拒绝，避免调用方把受管目录重定向到别处。
func CanonicalHome(home string) (string, error) {
	home = strings.TrimSpace(home)
	if home == "" {
		return "", fmt.Errorf("sn-cli home is required")
	}
	absolute, err := filepath.Abs(home)
	if err != nil {
		return "", err
	}
	absolute = filepath.Clean(absolute)
	if info, statErr := os.Lstat(absolute); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("sn-cli home must not be a symlink")
		}
		resolved, resolveErr := filepath.EvalSymlinks(absolute)
		if resolveErr != nil {
			return "", resolveErr
		}
		return filepath.Clean(resolved), nil
	} else if !os.IsNotExist(statErr) {
		return "", statErr
	}
	var suffix []string
	ancestor := absolute
	for {
		parent := filepath.Dir(ancestor)
		if parent == ancestor {
			return "", fmt.Errorf("sn-cli home has no existing ancestor")
		}
		suffix = append(suffix, filepath.Base(ancestor))
		ancestor = parent
		info, statErr := os.Lstat(ancestor)
		if statErr == nil {
			if info.Mode()&os.ModeSymlink == 0 && !info.IsDir() {
				return "", fmt.Errorf(
					"sn-cli home parent is not a directory: %s", ancestor,
				)
			}
			resolved, resolveErr := filepath.EvalSymlinks(ancestor)
			if resolveErr != nil {
				return "", resolveErr
			}
			resolvedInfo, statErr := os.Stat(resolved)
			if statErr != nil || !resolvedInfo.IsDir() {
				return "", fmt.Errorf(
					"sn-cli home parent is not a directory: %s", resolved,
				)
			}
			ancestor = resolved
			break
		}
		if !os.IsNotExist(statErr) {
			return "", statErr
		}
	}
	for index := len(suffix) - 1; index >= 0; index-- {
		ancestor = filepath.Join(ancestor, suffix[index])
	}
	return filepath.Clean(ancestor), nil
}
