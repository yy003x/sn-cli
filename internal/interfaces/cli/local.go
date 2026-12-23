package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/yy003x/sn-cli/internal/domain/profileid"
	"github.com/yy003x/sn-cli/internal/infrastructure/buildinfo"
	"github.com/yy003x/sn-cli/internal/infrastructure/command"
	"github.com/yy003x/sn-cli/internal/infrastructure/layout"
	"github.com/yy003x/sn-cli/internal/infrastructure/profile"
)

var fixedNamespaces = profileid.ReservedNamespaces()

// Dispatch 根据命令与配置声明选择执行方式。普通启动器仍使用自己的 argv 透传规则。
func Dispatch(args []string, stdout, stderr io.Writer) (bool, int) {
	machine := len(args) > 0 && args[0] == "--json"
	if machine {
		args = args[1:]
	}
	if len(args) == 0 {
		if machine {
			return true, newCLIOutput(true, stdout, stderr).fail(cliValidationf("expected a command after --json"))
		}
		return false, 0
	}
	ns := args[0]
	rest := args[1:]
	output := newCLIOutput(machine, stdout, stderr)
	switch ns {
	case "help", "--help":
		if len(rest) > 1 {
			return true, output.fail(cliValidationf("usage: sn-cli help [topic]"))
		}
		if len(rest) == 1 && ns == "--help" {
			return false, 0
		}
		topic := ""
		if len(rest) == 1 {
			topic = rest[0]
		}
		return true, output.fail(printLocalHelp(topic, output))
	case "version", "--version":
		if len(rest) > 0 {
			return true, output.fail(cliValidationf("usage: sn-cli --version"))
		}
		if machine {
			return true, output.fail(output.writeJSON(map[string]any{"version": "sn-cli " + buildinfo.Version}))
		}
		_, err := fmt.Fprintln(stdout, "sn-cli", buildinfo.Version)
		return true, output.fail(err)
	case "doctor":
		if !machine {
			return false, 0
		}
		paths, err := layout.Resolve()
		if err == nil {
			err = machineDoctor(paths.ConfigDir, rest, output)
		}
		return true, output.fail(err)
	// 已迁移的命令仍占用保留名称，只给出指引，不转发或操作旧凭据。
	case "call":
		return true, output.fail(cliValidationf(
			`sn-cli call was removed: LLM API calls moved to sn-code; use "sn-llm"`,
		))
	case "auth":
		return true, output.fail(cliValidationf(
			`sn-cli auth was removed. Use "sn-code auth" for OAuth. ` +
				"Logging out of sn-code leaves old sn-cli credentials on disk. " +
				"To clear them, manually delete $SN_CLI_HOME/state/auth.json (default ~/.sn/state/auth.json).",
		))
	case "session":
		if len(rest) == 0 {
			return false, 0
		}
		switch rest[0] {
		case "exec", "call", "show", "messages", "events", "logs", "executions", "execution", "reconcile", "configure", "export", "delete", "gc":
		case "list":
			if !machine && (len(rest) == 1 || (len(rest) == 2 && rest[1] == "--help")) {
				return false, 0
			}
		default:
			return false, 0
		}
	case "profile":
		if !machine {
			return false, 0
		}
	default:
		id := ns
		if ns == "exec" {
			if len(rest) == 0 {
				return false, 0
			}
			id = rest[0]
		}
		if profileid.Validate(id) != nil {
			return false, 0
		}
		paths, err := layout.Resolve()
		if err != nil {
			return false, 0
		}
		entry, err := profile.ReadEntry(paths.ConfigDir, id)
		// 旧 API Profile 不能交给 launcher 路径，否则只会得到 unknown field 而丢失迁移指引。
		if err != nil && (machine || errors.Is(err, profile.ErrAPIProfileMoved)) {
			return true, output.fail(cliValidation(err))
		}
		if err != nil || entry.Kind == profile.KindLauncher {
			return false, 0
		}
	}
	paths, err := layout.Resolve()
	if err == nil {
		switch ns {
		case "session":
			err = runSessionNamespace(paths, rest, output)
		case "profile":
			err = runProfileNamespace(paths, rest, output)
		case "exec":
			err = runProfileExecutionNamespace(paths, rest, command.ModeExec, "exec")
		default:
			err = runProfileExecutionNamespace(paths, args, command.ModeInteractive, "direct")
		}
	}
	return true, output.fail(err)
}

// previewCommand 使用与正式启动相同的 adapter 解析 typed CLI 配置。
func previewCommand(p command.Profile, args []string, noninteractive bool) (command.Invocation, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return command.Invocation{}, err
	}
	mode := command.ModeInteractive
	if noninteractive {
		mode = command.ModeExec
	}
	return buildCommandProfileInvocation(p, args, "", cwd, os.Environ(), mode)
}
