package cli

const usage = `sn-cli — local AI tool launcher

Usage:
  sn-cli [--dry-run [--show-args]] <id> [--] [tool arguments...]
  sn-cli exec [--dry-run [--show-args]] <id> [--] [tool arguments/prompt...]
  sn-cli profile <command>
  sn-cli doctor [--json] [id]
  sn-cli session <command>
  sn-cli [--json] call <api-profile> [--raw] [options] [prompt]
  sn-cli [--json] auth [login|status|logout] [openai-codex]
  sn-cli [--json] session exec|call <profile> [options] [prompt]
  sn-cli --json session list
  sn-cli --help
  sn-cli --version

Commands:
  exec       Launch a profile in noninteractive mode
  profile    List, show, or check profile configurations
  doctor     Check local launch readiness without starting a tool
  session    Control a Pi RPC or Codex App Server session

Options:
  --dry-run    Print launch details as JSON without starting the tool
  --show-args  Show full arguments in --dry-run output (hidden by default)
  --help       Show help for the current command
  --version    Show the sn-cli version (top level only)

Use sn-cli <command> --help for command-specific help.
Launch options must precede the profile ID. All arguments after it pass through.
Profiles: ${SN_CLI_HOME:-~/.sn}/configs/<id>.json
Session mode uses one local worker per agent; model calls and tools stay in the agent.
`

const execUsage = `Usage: sn-cli exec [--dry-run [--show-args]] <id> [--] [tool arguments/prompt...]

Launch a profile in noninteractive mode. The profile must define execArgs.
Stdin, stdout, stderr, signals, and the tool's exit status are preserved.

Options (before the profile ID):
  --dry-run    Print launch details as JSON without starting the tool
  --show-args  Show full arguments in --dry-run output (hidden by default)
  --help       Show this help without loading configuration

Each argument is one argv token; no shell expansion is performed by sn-cli.
All arguments after the profile ID pass through, including --help and --dry-run.
An optional first -- after the profile ID is removed.
`

const profileUsage = `Usage: sn-cli profile <command>

Read-only profile configuration commands:
  list         List profile IDs
  show <id>    Show the original configuration without expanding variables
  check [id]   Validate one profile, or all profiles when id is omitted

Use sn-cli profile <command> --help for command-specific help.
Profiles: ${SN_CLI_HOME:-~/.sn}/configs/<id>.json
To inspect a launch, use sn-cli --dry-run <id> or sn-cli exec --dry-run <id>.
`

const profileListUsage = `Usage: sn-cli profile list

List profile IDs in the configuration directory without launching any tool.

Options:
  --help  Show this help without loading configuration
`

const profileShowUsage = `Usage: sn-cli profile show <id>

Show the original profile JSON. Environment variable references are not expanded.

Options:
  --help  Show this help without loading configuration
`

const profileCheckUsage = `Usage: sn-cli profile check [id]

Validate one profile, or all profiles when id is omitted.
This checks configuration only; use sn-cli doctor to check local launch readiness.

Options:
  --help  Show this help without loading configuration
`

const doctorUsage = `Usage: sn-cli doctor [--json] [id]

Check one profile, or all profiles when id is omitted.
Checks configuration, environment references, working directory, and executable.
Does not launch tools or verify provider authentication. Failures exit nonzero.

Options:
  --json  Print structured readiness results (may appear before or after id)
  --help  Show this help without loading configuration
`
