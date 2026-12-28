# sn-cli

本地 AI 工具启动器。编程助手由独立仓库 `sn-code` 维护，sn-cli 只把它当作配置中的外部可执行文件。通用进程配置支持 argv 透传及 Pi/Codex 多轮控制；带 `type=cli` 的配置提供命令适配和文件会话。配置统一位于 `~/.sn/configs`。

LLM API 调用、OAuth 认证和多轮 API 会话由 sn-code 仓库负责。单次调用直接使用随 sn-code 安装的 `sn-llm`，认证用 `sn-code auth`，模型配置在 sn-code 的 `models.json`。

如果曾用 `sn-cli auth login` 登录，退出 sn-code 后旧凭据仍会保留在本机。要清理旧凭据，请手动删除 `$SN_CLI_HOME/state/auth.json`（默认 `~/.sn/state/auth.json`）。

仓库同时打包独立的 `commit` 命令（`bin/commit`）：由 Codex 只读分析当前 Git 变化并按功能分批提交。它直接调用 `codex`，运行时不依赖 sn-cli，用法与边界见 [commit 使用说明](docs/commit.md)。

## 构建与使用

macOS/Linux，Go >= 1.25：

```sh
make build
SN_CLI_HOME="$PWD" ./build/sn-cli profile list
SN_CLI_HOME="$PWD" ./build/sn-cli profile check
SN_CLI_HOME="$PWD" ./build/sn-cli sn-code
SN_CLI_HOME="$PWD" ./build/sn-cli exec sn-code -- "解释当前项目"
```

`make install` 将 `sn-cli` 和 `commit` 安装到 `~/.local/bin`，并在 `~/.sn/configs/` 下只补齐缺失的 `cc.json` 和 `cx.json`。重装或升级保留已有配置。`PREFIX` 控制命令安装前缀，设置 `SN_CLI_HOME` 后配置写入 `$SN_CLI_HOME/configs/`。

```sh
make install
# make install PREFIX=/some/prefix
sn-cli profile list
sn-cli profile check
```

两份默认配置分别指定工具的配置目录。安装器会为默认 `cx` 创建缺失的 `~/.codex-aip`，已有同版默认配置的用户也可通过重装补齐目录。`sn-cli cc` 启动 Claude Code 时还会设置 `TZ=Europe/London`（伦敦时区）。请单独安装对应工具，按需在工具中完成认证、选择模型和设置界面偏好。

| 启动方式 | 工具 | 配置目录 |
|---|---|---|
| [`sn-cli cc`](configs/cc.json) | Claude Code（`claude`） | `CLAUDE_CONFIG_DIR=~/.claude-aip` |
| [`sn-cli cx`](configs/cx.json) | Codex（`codex`） | `CODEX_HOME=~/.codex-aip` |

在源码仓库根目录可以按需复制 `sn-code` 配置。下面的 Claude Code 示例使用安装器提供的 `cc`。

```sh
cp -n configs/sn-code.json "${SN_CLI_HOME:-$HOME/.sn}/configs/"
sn-cli doctor sn-code
sn-cli doctor --json sn-code
sn-cli exec --dry-run sn-code -- "解释当前项目"
sn-cli sn-code
sn-cli exec sn-code -- "解释当前项目"
git diff | sn-cli exec cc --prompt "审核这些修改"
```

## 命令结构

```text
sn-cli [--dry-run [--show-args]] <id> [参数...]
sn-cli exec [--dry-run [--show-args]] <id> [参数或任务...]
sn-cli profile list
sn-cli profile show <id>
sn-cli profile check [id]
sn-cli doctor [--json] [id]
sn-cli session <command>
sn-cli --help
sn-cli --version
```

`<id>` 是配置文件名去掉 `.json` 后的 ID。默认入口交互启动，`exec` 非交互执行。将 `--dry-run` 放在 ID 前可预览启动命令，配合 `--show-args` 可查看完整参数。

ID 后的参数由配置类型决定。

- **通用配置**（省略 `type`，如 `sn-code`）将参数原样传给目标工具。紧跟 ID 的可选分隔符 `--` 会被移除。
- **命令配置**（`type=cli`，如 `cc`、`cx`）由 sn-cli 解析 `--model`、`--effort`、`--cwd` 和 `--prompt`，交互模式还支持 `--resume [会话 ID]`。提示词可作为单个参数传入。直接传入未支持的原生选项（如 `sn-cli cx --search`）会报错，添加 `--` 也不会开启参数透传。

```sh
sn-cli cx --resume
sn-cli exec --dry-run --show-args cc -- "解释当前项目"
sn-cli --dry-run sn-code
sn-cli exec --dry-run --show-args sn-code -- "解释当前项目"
sn-cli exec --help              # sn-cli 的 exec 帮助，不读取配置
sn-cli exec sn-code --help       # 将 --help 交给 sn-code
sn-cli profile --help
sn-cli profile show --help
sn-cli doctor --help
```

帮助统一使用各级 `--help`，版本支持顶层 `--version` 和 `version`，不提供短选项。
无参数的 `sn-cli` 和 `sn-cli profile` 显示对应帮助；帮助和版本写入 stdout 并成功退出。
非法命令或选项写入 stderr 并非零退出。`sn-cli help [topic]` 提供本地命令索引；启动预览使用 `--dry-run`。

`profile` 管配置，`--dry-run` 预演直接启动，`doctor` 检查本机启动条件，`session` 管原生会话与进程生命周期。`session open` 的参数仍然是 profile ID，可以配置多个 Pi/Codex 环境。

## 按需添加通用配置

源码的 `configs/` 和安装包均不包含以下文件。按需将对应的 JSON 保存到 `${SN_CLI_HOME:-$HOME/.sn}/configs/` 下。已有同名通用配置时，只补齐所需字段。

| 用途 | 文件名 | JSON 内容 |
|---|---|---|
| `sn-cli exec claude` 透传 Claude 原生参数 | `claude.json` | `{"command":"claude","execArgs":["--print"]}` |
| `sn-cli exec sn-llm` 转交外部命令 | `sn-llm.json` | `{"command":"sn-llm","execArgs":[]}` |
| Codex 原生会话 | `codex.json` | `{"command":"codex","execArgs":["exec"],"session":{"adapter":"codex","args":[]}}` |
| Pi 原生会话 | `pi.json` | `{"command":"pi","execArgs":["--print"],"session":{"adapter":"pi","args":[]}}` |

## 会话控制

`session open` 需要带 `session` 的[通用配置](#按需添加通用配置)。下例使用 `codex.json`。默认的 `cx` 是命令配置，不能用于原生会话。

`session.args` 是独立参数列表，不拼接普通启动的 `args`、`interactiveArgs` 或 `execArgs`。会话继承配置的 `command`、`env`、`cwd`，由 adapter 添加协议参数。

```sh
sn-cli profile check codex
sn-cli session open --cwd "$PWD" codex
# 从 JSON 的 session.id 取出 s_...；以下使用该 ID
sn-cli session send --wait s_... "阅读项目，说明主要模块"
sn-cli session send --wait s_... "基于刚才的上下文继续分析"
sn-cli session status s_...
sn-cli session attach s_...
sn-cli session interrupt s_...
sn-cli session close s_...
sn-cli session resume s_...
sn-cli session list
```

**恢复已有会话**时，使用创建会话时的 `SN_CLI_HOME`。如果当时用的是源码仓库，请在原仓库根目录执行以下步骤。

1. 运行 `SN_CLI_HOME="$PWD" ./build/sn-cli session list`，找到原会话的 `id`、`profile` 和 `adapter`。
2. 若 `configs/<profile>.json` 缺失，按原 ID 和 adapter 补回[通用配置](#按需添加通用配置)，沿用访问原生历史所需的环境设置。例如，`profile` 为 `codex` 时使用 `codex.json`。
3. 确认原 worker 已退出、原生历史仍在后，运行 `SN_CLI_HOME="$PWD" ./build/sn-cli session resume <会话 ID>`。无需重新 `open` 或修改会话记录。

每个会话拥有一个 Go worker 和一个 Agent 进程，后续 send 复用原生会话。`send` 默认返回 worker 的接收结果；`--wait` 输出 JSONL 事件直到任务终态。收到 `input.required` 后，在另一终端用 `session respond` 回答；不会自动批准。`attach` 观察结构化事件，Ctrl-C 只断开观察。详细命令、审批示例、状态与恢复边界见 [session 使用与契约](docs/session.md)。

## 配置契约

### 通用启动配置（省略 `type`）

```json
{
  "command": "sn-code",
  "args": [],
  "interactiveArgs": [],
  "execArgs": ["--print"],
  "env": {"SN_CODE_AGENT_DIR": "${HOME}/.sn/agents-work"},
  "cwd": "${HOME}/work"
}
```

- `command` 必填，可为 PATH 命令或路径；相对路径基于目标 cwd。不限工具名称。
- profile ID 不能与顶层命令同名：`exec`、`call`、`profile`、`auth`、`session`、`doctor`、`help`、`version`；加载时直接拒绝，避免命令与工具启动产生歧义。`call`、`auth` 已迁移到 sn-code 仓库，仍保留为命令名，执行时报错并指向 `sn-llm`、`sn-code auth`。
- `args` 是两种模式共用参数；交互追加 `interactiveArgs`，exec 追加 `execArgs`，最后追加命令行中的参数。每个字符串原样对应一个 argv token，不拼接 shell 命令。
- 缺少 `execArgs` 时拒绝 exec；空数组表示工具无需额外的非交互参数。提示词如何表达由目标工具决定。
- `env` 覆盖继承环境；`${VAR}` 从启动时继承环境解析，缺失时报错，不依赖同一 env 对象中其他条目的解析顺序。`cwd` 的变量使用覆盖后的环境解析，缺省继承当前目录。
- `args` 不展开变量，`command` 不展开 `~` 或变量。凭据通过环境变量引用传递，不写到参数或 JSON 明文。
- `profile list/show/check` 只读；check 检查配置，doctor 进一步检查变量、目录及可执行文件，不启动工具。show 输出原始声明，不展开变量。
- `doctor [--json] [id]` 说明配置来源、实际可执行文件、cwd、exec 支持情况和缺失变量；JSON 带 schemaVersion 与每个 profile 的就绪结果，失败返回非零退出码。
- `--dry-run` 输出启动预览而不执行。默认隐藏所有参数值，环境只显示变量引用或隐藏标记；显式 `--show-args` 才展示完整 argv，因此不要用于含凭据的参数。`profile show` 展示配置声明，`--dry-run` 展示本次启动解析结果；声明检查不替代目标工具自身的配置/认证检查。
- 普通交互与 exec 启动用进程替换，保留 TTY、stdin/stdout/stderr、信号和退出码，不创建 worker。Ctrl-C 和终端尺寸由目标工具原生处理。只有显式 `session open/resume` 创建后台 worker。

### 类型化 Profile 与文件会话

同一配置目录可以混用两种声明：不写 `type` 的通用启动声明和 `type=cli` 的命令适配声明，`profile list/show/check` 都支持。`type=api` 的配置文件会使加载失败并提示迁移到 sn-code，需从配置目录删除。

```sh
sn-cli --json session exec cx "记录约束"
sn-cli --json session messages --session-id <id>
sn-cli session list --interface managed
```

`session exec` 同步执行，文件事实仍在 `~/.sn/sessions`；支持 show、messages、events、logs、executions、execution、reconcile、configure、export、delete、gc。迁移前 `session call` 写入的历史 API 轮次仍可只读查询。Pi/Codex 的 open/send/attach/resume 管理独立 worker，控制记录在 `~/.sn/protocol-sessions`；不带选项的 `session list` 列出这些 worker。

sn-cli 在 SN_CLI_HOME（默认 `~/.sn`）下只使用 `configs`、`sessions`、`protocol-sessions`、`logs`、`state` 五个子目录，不读写其他目录；同一 home 下其他工具的目录（例如 sn-code 的工作目录）归各自产品管理。

验证：`make check`；默认测试不调用 Provider。真实 Pi/Codex 初始化、Pi 扩展问答及显式模型测试入口见 [session 验证](docs/session.md#验证)。

安装器使用同目录临时文件原子替换命令，只更新可验证为本产品的 Go 二进制和带 sn-cli 标记的 `commit` 脚本。命令冲突时不会写入命令和配置。安装器与运行时使用相同的规则解析 `SN_CLI_HOME`，在 `state/` 暂存默认配置，避免干扰 `configs/` 的加载。主目录、`configs/`、`state/` 和默认配置文件均不能是软链接。`make build && sh scripts/check-install.sh` 在临时目录验证首次安装、更新和冲突保护。

`make release VERSION=0.2.0` 生成 macOS/Linux × arm64/amd64 归档及 SHA-256 `checksums.txt`，输出到 `release/0.2.0/`。归档包含 `sn-cli`、`commit`、两份默认配置、`install.sh` 和 README。下载归档后先验证校验和，再解压并进入解压目录执行 `sh install.sh`，安装行为与 `make install` 相同。更新已有的 `sn-cli` 时需要 `go version -m` 校验命令归属。

`VERSION=0.2.0 sh scripts/check-release.sh` 检查归档并在临时目录验证本机平台的安装。推送 `v*` 标签后工作流创建 GitHub draft release。本地构建不会提交、推送或发布。交叉构建不等于各平台真实执行验收。

可选的集成脚本使用 uv 托管的 Python，首次使用或依赖更新后运行 `scripts/install-python`。缺少 uv 时脚本会安装到 `~/.local/bin`，再按 `.python-version` 和 `uv.lock` 准备本仓库的 `.venv`。Go 构建和日常启动无需 Python。

双产品集成验证只调用构建后的命令，不读取 sn-code 源码。

```sh
.venv/bin/python scripts/check-sn-code.py ./build/sn-cli /path/to/sn-code/bin/sn-code
```
