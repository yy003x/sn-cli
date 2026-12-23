package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/yy003x/sn-cli/internal/application/bootstrap"
	"github.com/yy003x/sn-cli/internal/domain/contract"
	"github.com/yy003x/sn-cli/internal/infrastructure/command"
	"github.com/yy003x/sn-cli/internal/infrastructure/executionlog"
	"github.com/yy003x/sn-cli/internal/infrastructure/layout"
	"github.com/yy003x/sn-cli/internal/infrastructure/profile"
)

func runProfileNamespace(
	paths layout.Paths,
	args []string,
	output *cliOutput,
) error {
	if len(args) == 0 {
		return cliValidationf("usage: profile list|show|check")
	}
	services, err := bootstrap.LoadProfileServices(
		paths, fixedNamespaces...,
	)
	if err != nil {
		return err
	}
	return runLoadedProfile(services, args, output)
}

func runLoadedProfile(
	services *bootstrap.ProfileServices,
	args []string,
	output *cliOutput,
) error {
	if services == nil {
		return fmt.Errorf("profile services are required")
	}
	switch args[0] {
	case "list":
		if len(args) != 1 {
			return cliValidationf("profile list does not accept arguments")
		}
		values := make([]map[string]string, 0, len(services.Profiles.Entries()))
		for _, entry := range services.Profiles.Entries() {
			values = append(values, map[string]string{"id": entry.ID, "kind": string(entry.Kind)})
		}
		if output.JSON() {
			return output.writeJSON(map[string]any{"ok": true, "profiles": values})
		}
		if err := output.line("Profiles (%d)", len(values)); err != nil {
			return err
		}
		for _, value := range values {
			if err := output.line("  %s  %s", value["id"], value["kind"]); err != nil {
				return err
			}
		}
		return nil
	case "show":
		if len(args) != 2 {
			return cliValidationf("profile show requires one profile ID")
		}
		entry, exists := services.Profiles.Resolve(args[1])
		if !exists {
			return cliValidationf("unknown profile %q", args[1])
		}
		value := any(entry.Launcher)
		if entry.Kind == profile.KindCommand {
			value = entry.Command
		}
		if output.JSON() {
			return output.writeJSON(map[string]any{
				"ok": true, "id": entry.ID, "kind": entry.Kind, "profile": value,
			})
		}
		if entry.Launcher != nil {
			return output.line("Command: %s", entry.Launcher.Command)
		}
		if err := output.line("Profile: %s (%s)", entry.ID, entry.Kind); err != nil {
			return err
		}
		if err := output.line("Command: %s", entry.Command.Command); err != nil {
			return err
		}
		return output.line(
			"Model: %s, effort: %s, cwd: %s",
			entry.Command.Model, entry.Command.Effort, entry.Command.CWD,
		)
	case "check":
		if len(args) > 2 {
			return cliValidationf("profile check accepts at most one profile ID")
		}
		var entries []profile.Entry
		if len(args) == 2 {
			entry, exists := services.Profiles.Resolve(args[1])
			if !exists {
				return cliValidationf("unknown profile %q", args[1])
			}
			entries = []profile.Entry{entry}
		} else {
			entries = services.Profiles.Entries()
		}
		checked := make([]string, 0, len(entries))
		for _, entry := range entries {
			if entry.Kind == profile.KindCommand {
				if err := command.CheckProfile(*entry.Command); err != nil {
					return fmt.Errorf("profile %q: %w", entry.ID, err)
				}
			} else if entry.Launcher == nil {
				return fmt.Errorf("invalid profile %q", entry.ID)
			}
			checked = append(checked, entry.ID)
		}
		if output.JSON() {
			return output.writeJSON(map[string]any{"ok": true, "checked": checked})
		}
		return output.line("Profiles OK: %s", strings.Join(checked, ", "))
	default:
		return cliValidationf(
			"unknown profile action %q; usage: profile list|show|check",
			args[0],
		)
	}
}

func runProfileExecutionNamespace(
	paths layout.Paths,
	args []string,
	commandMode command.Mode,
	namespace string,
) error {
	if len(args) == 0 {
		return cliValidationf("usage: %s <profile-id> [options] [input]", namespace)
	}
	services, err := bootstrap.LoadProfileServices(
		paths, fixedNamespaces...,
	)
	if err != nil {
		return err
	}
	return runLoadedProfileID(
		services, paths.LogsDir, args[0], args[1:], commandMode, namespace,
	)
}

func runLoadedProfileID(
	services *bootstrap.ProfileServices,
	logsDir string,
	profileID string,
	args []string,
	commandMode command.Mode,
	namespace string,
) error {
	if services == nil {
		return fmt.Errorf("profile services are required")
	}
	entry, exists := services.Profiles.Resolve(profileID)
	if !exists {
		return cliValidationf("unknown profile %q", profileID)
	}
	if entry.Kind != profile.KindCommand {
		return cliValidationf(
			"%s requires a CLI profile; %q is a %s profile",
			namespace, profileID, entry.Kind,
		)
	}
	invocationBase, err := os.Getwd()
	if err != nil {
		return err
	}
	pipedInput := ""
	if !command.IsTerminal(os.Stdin) {
		pipedInput, err = command.ReadPrompt(os.Stdin)
		if err != nil {
			return err
		}
	}
	invocation, err := buildCommandProfileInvocation(
		*entry.Command, args, pipedInput,
		invocationBase, os.Environ(), commandMode,
	)
	if err != nil {
		return err
	}
	_ = executionlog.AppendCLI(logsDir, executionlog.CLIRecord{
		Time: time.Now(), Namespace: executionlog.Namespace(namespace), Profile: profileID,
		Source:  executionlog.SourceFromArgs(os.Args),
		Command: executionlog.FormatCommand(entry.Command.Env, invocation.CWD, invocation.Path, invocation.Argv),
	})
	stdinMode := command.StdinTTY
	if commandMode == command.ModeExec {
		stdinMode = command.StdinNull
	}
	return command.ReplaceProcess(invocation, stdinMode)
}

type commandProfileOptions struct {
	model      *string
	effort     *command.Effort
	prompt     *string
	cwd        *string
	positional *string
	resume     *string
}

func buildCommandProfileInvocation(
	profile command.Profile,
	args []string,
	pipedInput string,
	invocationBase string,
	inheritedEnvironment []string,
	mode command.Mode,
) (command.Invocation, error) {
	options, err := parseCommandProfileOptions(args)
	if err != nil {
		return command.Invocation{}, commandProfileRequestError(err)
	}
	basePrompt, err := command.ResolvePrompt(
		profile.Prompt, invocationBase,
	)
	if err != nil {
		return command.Invocation{}, commandProfileError(err)
	}
	typedPrompt := ""
	if options.prompt != nil {
		typedPrompt, err = command.ResolvePrompt(
			*options.prompt, invocationBase,
		)
		if err != nil {
			return command.Invocation{}, commandProfileError(err)
		}
	}
	positional := ""
	if options.positional != nil {
		positional = *options.positional
	}
	prompt, err := command.MergePrompt(
		basePrompt, typedPrompt, pipedInput, positional,
	)
	if err != nil {
		return command.Invocation{}, commandProfileError(err)
	}
	if mode != command.ModeInteractive && mode != command.ModeExec {
		return command.Invocation{}, commandProfileError(fmt.Errorf(
			"command mode must be interactive or exec",
		))
	}
	if mode == command.ModeExec {
		if prompt == "" {
			return command.Invocation{}, commandProfileError(fmt.Errorf(
				"exec Profile prompt is required",
			))
		}
		if options.resume != nil {
			return command.Invocation{}, commandProfileError(fmt.Errorf(
				"resume is only supported in interactive mode",
			))
		}
	}
	var argvPrompt *string
	if prompt != "" {
		argvPrompt = &prompt
	}
	invocation, err := command.Build(command.BuildRequest{
		Mode: mode, OutputProtocol: command.OutputNative,
		Profile: profile,
		Overrides: command.Overrides{
			Model: options.model, Effort: options.effort, CWD: options.cwd,
		},
		ArgvPrompt:           argvPrompt,
		InheritedEnvironment: inheritedEnvironment,
		InvocationBase:       invocationBase,
		Resume:               options.resume,
	})
	if err != nil {
		return command.Invocation{}, commandProfileError(err)
	}
	return invocation, nil
}

func commandProfileError(err error) error {
	if err == nil {
		return nil
	}
	var contractErr *contract.Error
	if errors.As(err, &contractErr) {
		return err
	}
	return &contract.Error{
		Code: contract.ErrorInvalidRequest, Phase: contract.PhaseProfile,
		Message: err.Error(),
	}
}

func commandProfileRequestError(err error) error {
	if err == nil {
		return nil
	}
	var contractErr *contract.Error
	if errors.As(err, &contractErr) {
		return err
	}
	return &contract.Error{
		Code: contract.ErrorInvalidRequest, Phase: contract.PhaseRequest,
		Message: err.Error(),
	}
}

func parseCommandProfileOptions(args []string) (commandProfileOptions, error) {
	var result commandProfileOptions
	seen := make(map[string]bool)
	for index := 0; index < len(args); index++ {
		argument := args[index]
		if argument == "--" {
			if result.positional != nil {
				return commandProfileOptions{}, fmt.Errorf(
					"prompt terminator cannot follow positional input",
				)
			}
			remaining := args[index+1:]
			if len(remaining) > 1 {
				return commandProfileOptions{}, fmt.Errorf(
					"`--` accepts at most one input",
				)
			}
			if len(remaining) == 1 {
				value := remaining[0]
				result.positional = &value
			}
			return result, nil
		}
		if result.positional != nil {
			if strings.HasPrefix(argument, "-") {
				return commandProfileOptions{}, fmt.Errorf(
					"typed options cannot follow positional input",
				)
			}
			return commandProfileOptions{}, fmt.Errorf(
				"Profile input must be one quoted argument",
			)
		}
		name, value, attached := splitTypedOption(argument)
		if argument == "resume" || name == "--resume" {
			if result.resume != nil {
				return commandProfileOptions{}, fmt.Errorf(
					"resume is configured multiple times",
				)
			}
			id := ""
			if attached {
				id = value
			} else if index+1 < len(args) &&
				!isCommandProfileTypedOption(args[index+1]) &&
				args[index+1] != "--" {
				// resume/--resume 后下一个非 typed option、非 `--` 的 bare
				// token 当作底层 CLI 的原生 session id；缺省为 bare resume。
				index++
				id = args[index]
			}
			result.resume = &id
			continue
		}
		switch name {
		case "--model", "--effort", "--prompt", "--cwd":
			if seen[name] {
				return commandProfileOptions{}, fmt.Errorf(
					"%s may only be specified once", name,
				)
			}
			seen[name] = true
			if !attached {
				index++
				if index >= len(args) ||
					isCommandProfileTypedOption(args[index]) {
					return commandProfileOptions{}, fmt.Errorf(
						"%s requires value", name,
					)
				}
				value = args[index]
			}
			if value == "" {
				return commandProfileOptions{}, fmt.Errorf(
					"%s requires value", name,
				)
			}
			switch name {
			case "--model":
				result.model = &value
			case "--effort":
				effort, err := command.ParseEffort(value)
				if err != nil {
					return commandProfileOptions{}, err
				}
				result.effort = &effort
			case "--prompt":
				result.prompt = &value
			case "--cwd":
				result.cwd = &value
			}
		default:
			if strings.HasPrefix(argument, "-") {
				return commandProfileOptions{}, fmt.Errorf(
					"unknown command Profile option: %s", argument,
				)
			}
			if result.resume != nil {
				return commandProfileOptions{}, fmt.Errorf(
					"resume does not accept positional input; use --prompt",
				)
			}
			value := argument
			result.positional = &value
		}
	}
	return result, nil
}

func isCommandProfileTypedOption(value string) bool {
	if strings.HasPrefix(value, "--") {
		return true
	}
	name, _, _ := splitTypedOption(value)
	switch name {
	case "--model", "--effort", "--prompt", "--cwd":
		return true
	default:
		return value == "--"
	}
}

func splitTypedOption(value string) (string, string, bool) {
	if strings.HasPrefix(value, "--") {
		if name, attached, exists := strings.Cut(value, "="); exists {
			return name, attached, true
		}
	}
	return value, "", false
}

// readDirectStdin 读取 session exec 的管道输入；终端输入不读取，超过 1 MiB 拒绝。
func readDirectStdin() (string, error) {
	info, err := os.Stdin.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice != 0 {
		return "", err
	}
	value, err := io.ReadAll(io.LimitReader(os.Stdin, (1<<20)+1))
	if err != nil {
		return "", err
	}
	if len(value) > 1<<20 {
		return "", cliValidationf("stdin exceeds 1048576 bytes")
	}
	return string(value), nil
}
