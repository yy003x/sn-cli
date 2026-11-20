package cli

import (
	"fmt"
	"github.com/yy003x/sn-cli/internal/buildinfo"
	"io"
	"os"

	"github.com/yy003x/sn-cli/internal/domain/profileid"
	"github.com/yy003x/sn-cli/internal/infrastructure/activationgate"
	"github.com/yy003x/sn-cli/internal/infrastructure/layout"
	"github.com/yy003x/sn-cli/pkg/command"
	"github.com/yy003x/sn-cli/pkg/profile"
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
	case "agent", "server", "aep", "job", "update":
		return true, output.fail(cliValidationf("%s is retired with the SQLite-backed runtime", ns))
	}
	if (ns == "call" || ns == "auth") && len(rest) == 1 && rest[0] == "--help" {
		return true, output.fail(printLocalHelp(ns, output))
	}
	switch ns {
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
	case "call", "auth":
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
		if machine && err != nil {
			return true, newCLIOutput(true, stdout, stderr).fail(cliValidation(err))
		}
		if err != nil || entry.Kind == profile.KindLauncher {
			return false, 0
		}
	}
	paths, err := layout.Resolve()
	if err == nil {
		err = activationgate.RequireOpen(paths.StateDir)
	}
	if err == nil {
		switch ns {
		case "session":
			err = runSessionNamespace(paths, rest, output)
		case "auth":
			err = runAuthNamespace(paths, rest, output)
		case "call":
			err = runProfileExecutionNamespace(paths, rest, profile.KindModel, "", "call", output)
		case "profile":
			err = runProfileNamespace(paths, rest, output)
		case "exec":
			err = runProfileExecutionNamespace(paths, rest, profile.KindCommand, command.ModeExec, "exec", output)
		default:
			err = runProfileExecutionNamespace(paths, args, profile.KindCommand, command.ModeInteractive, "direct", output)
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
