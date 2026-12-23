# sn-cli

本地 AI 工具启动器。编程助手由独立仓库 `sn-code` 维护，sn-cli 只把它当作配置中的外部可执行文件。通用进程配置支持 argv 透传及 Pi/Codex 多轮控制；带 `type=cli` 的配置提供命令适配和文件会话。配置统一位于 `~/.sn/configs`。

LLM API 调用、OAuth 认证和多轮 API 会话由 sn-code 仓库负责：单次调用用随 sn-code 一起安装的 `sn-llm`（仓内示例 `configs/sn-llm.json` 可经 `sn-cli exec sn-llm` 转交），认证用 `sn-code auth`，模型配置在 sn-code 的 `models.json`。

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

仓内 configs 是可用示例，目标 AI 工具须独立安装。默认配置位置为 `~/.sn/configs/<id>.json`，可用 SN_CLI_HOME 指定。

```sh
make install                     # 安装 ~/.local/bin/sn-cli 与 ~/.local/bin/commit
# make install PREFIX=/some/prefix
mkdir -p ~/.sn/configs
cp -n configs/*.json ~/.sn/configs/
sn-cli doctor sn-code
sn-cli doctor --json sn-code
sn-cli exec --dry-run sn-code -- "解释当前项目"
sn-cli sn-code
sn-cli exec sn-code -- "解释当前项目"
git diff | sn-cli exec claude -- "审核这些修改"
```

## 命令结构

```text
sn-cli [--dry-run [--show-args]] <id> [--] [工具参数...]
sn-cli exec [--dry-run [--show-args]] <id> [--] [工具参数或任务...]
sn-cli profile list
sn-cli profile show <id>
sn-cli profile check [id]
sn-cli doctor [--json] [id]
sn-cli session <command>
sn-cli --help
sn-cli --version
```

`<id>` 是配置文件名去掉 `.json` 后的 ID，不是内置的工具名称或文件路径。
默认入口交互启动，`exec` 非交互执行；两者的 `--dry-run` 都只输出 JSON 启动预览。
`--show-args` 必须与 `--dry-run` 一起使用。启动选项必须放在 ID 前，ID 后的所有参数都属于目标工具；紧跟 ID 的第一个可选 `--` 会被移除。

```sh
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

## 会话控制

仓内 `pi`、`codex` 示例已启用 session。已有个人配置需要增加 `session` 字段，安装器不会覆盖配置：

```json
{
  "command": "codex",
  "execArgs": ["exec"],
  "session": {"adapter": "codex", "args": []}
}
```

Pi 对应 `"command":"pi"`、`"execArgs":["--print"]`、`"adapter":"pi"`。
`session.args` 是独立参数列表，不拼接普通启动的 `args`、`interactiveArgs` 或 `execArgs`；仍继承 profile 的 command、env、cwd。协议模式参数由 adapter 添加。

```sh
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

每个会话拥有一个 Go worker 和一个 Agent 进程，后续 send 复用原生会话。`send` 默认返回 worker 的接收结果；`--wait` 输出 JSONL 事件直到任务终态。收到 `input.required` 后，在另一终端用 `session respond` 回答；不会自动批准。`attach` 观察结构化事件，Ctrl-C 只断开观察。详细命令、审批示例、状态与恢复边界见 [session 使用与契约](docs/session.md)。

## 配置契约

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

安装器使用同目录临时文件原子替换，只更新可验证为本产品的 Go 二进制和带 sn-cli 标记的 `commit` 脚本；拒绝覆盖其他命令和软链接，任一目标冲突时两个命令都不安装，保留全部用户配置。`make build && sh scripts/check-install.sh` 在临时目录验证首次安装、更新和冲突保护。

`make release VERSION=0.2.0` 生成 macOS/Linux × arm64/amd64 归档（含 `sn-cli`、`commit` 和 README）及 SHA-256 `checksums.txt`，输出到 `release/0.2.0/`。`VERSION=0.2.0 sh scripts/check-release.sh` 检查归档和本机可执行文件。下载归档先验证校验和，再安装其中的二进制。推送 `v*` 标签后工作流创建 GitHub draft release；本地构建不会提交、推送或发布。交叉构建不等于各平台真实执行验收。

可选的双产品集成验证（仅依赖构建后的命令，不读取 sn-code 源码）：

```sh
python3 scripts/check-sn-code.py ./build/sn-cli /path/to/sn-code/bin/sn-code
```
