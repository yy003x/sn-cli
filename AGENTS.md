# sn-cli

本仓是本地 AI 工具配置启动器与外部 Agent 会话控制器。
普通启动负责 argv、env、cwd 和进程替换；session 模式每个会话使用一个 Go worker，
通过私有 Unix socket 控制 Pi RPC 或 Codex App Server，保存生命周期和原生会话映射。
type=cli 命令 Profile 和文件型 managed Session（session exec）由本仓维护；原生进程控制记录单独保存。
LLM API 调用、API Profile、OAuth 和多轮 API 会话归 sn-code 仓库（sn-llm、sn-code auth）；本仓不再提供，type=api 配置显式报错。
sn-code 与 codex、claude、pi 一样，只是配置中的外部可执行文件，无源码依赖。
bin/commit 是随 make install 安装的独立 Bash 提交命令，直接调用 codex，不经过 sn-cli 二进制或 profile。
用户配置位于 SN_CLI_HOME/configs，默认 ~/.sn/configs。
本仓在 SN_CLI_HOME 下只使用 configs、sessions、protocol-sessions、logs、state，不读写其他目录。
Go 标准库优先，普通 argv 不经 shell 展开，环境变量引用在启动时解析。
session.args 独立于 args/interactiveArgs/execArgs；adapter 补充协议启动参数。
同一会话只执行一个任务；必须等待原生终态事件，不能把接受请求当作任务完成。
审批和提问必须交回控制端；未回应只取消，不自动批准；进程失联不自动重放任务。
修改后运行 gofmt、go test ./...、go vet ./...，安装测试使用临时目录。
不自动提交或推送。

## 目录骨架

本节与 sn-code 共用，两仓修改时保持一致。

- `cmd/<bin>/` 只做装配，不写业务逻辑。
- `internal/interfaces/` 放 CLI、TUI、ACP 等入口，只负责解码输入、调用用例和编码输出。
- `internal/application/` 放用例编排与会话、认证等流程。
- `internal/infrastructure/` 放文件、进程、网络、Provider 等 IO 适配。
- `internal/domain/` 放无 IO 的纯类型和规则，没有内容时不建。
- `internal/testkit/` 只供测试使用，产品代码不得引用。
- 依赖只能指向右侧：interfaces → application → infrastructure → domain；同层可以互相引用，禁止反向。
- 包整体迁移并保留原名；只有重名、名称与职责不符或与所在目录重复时才改名，紧耦合的同职责包可以合并。
