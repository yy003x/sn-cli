# commit

`commit` 读取当前 Git worktree 的变化，由 Codex 只读分析并生成分批方案和中文 Conventional Commits 说明，
再由脚本自己暂存、提交并回读。它随 sn-cli 一起安装，但运行时不调用 sn-cli，也不读取 `~/.sn` 下的配置。

## 安装与依赖

`make install` 会把 `bin/commit` 和 `sn-cli` 一起安装到 `$PREFIX/bin`（默认 `~/.local/bin`）。
安装器只替换带 `sn-cli-bundled-command: commit` 标记的文件，不覆盖软链或无关的同名命令；遇到冲突时两个命令都不安装。

`bin/commit` 是单文件 Bash 脚本，全部实现和 prompt 都在文件内，复制到 `PATH` 中任一目录也能使用。运行依赖：

- Bash 3.2+；
- 支持 `git add --pathspec-from-file=- --pathspec-file-nul` 的 Git；
- 已认证、能执行只读工具的 Codex CLI；
- 系统自带的 `sleep`、`readlink`、`mktemp`。

运行目录必须位于目标 Git 仓库内。仓库有 `AGENTS.md` 时会读取适用规则，没有也能运行。

## 用法

```bash
commit --print-prompt             # 只输出完整 prompt，不调用模型
commit --dry-run                  # 只输出命令和 prompt
commit                            # 按功能分批提交全部当前变化
commit --single                   # 全部选中变化只生成一个提交
commit --single --path src --path tests # 限定范围并一次提交
commit --staged                   # 仅提交初始 staged 内容，作为单批
commit --path src --path tests    # 只处理仓库根下的 literal 路径
commit "重点说明兼容性修复"        # 补充提交说明；不能扩大权限
```

默认处理当前 worktree 的全部非忽略变化。`--single` 把选中范围作为一个提交，省去拆分决策，可与 `--path` 组合；
`--staged` 自动采用单批。单批仍完整读取证据并校验全部文件，不改变模型或推理强度。

## Codex 调用

脚本直接执行 `codex exec`，固定只读沙箱和 `gpt-6-sol + medium`。每次调用都使用 `--ignore-user-config`，
关闭 plugins、memories、chronicle 并清空 MCP 配置，只保留必要的读取能力；使用标准 OpenAI 服务，
不继承用户配置里的自定义 provider。Codex 子进程固定使用 `CODEX_HOME="$HOME/.codex-aip"`，覆盖外部继承的
`CODEX_HOME`，认证和用户级资产从该目录读取；保留 `--ephemeral`，不修改日常 Codex 配置或父 Shell 环境。

这些安全参数写死在脚本中，不经过 sn-cli profile：只读边界不依赖用户可编辑的配置。`commit --print-command`
输出实际命令。

prompt 明确说明：用户运行 `commit` 本身就是本次提交的授权。仓库或用户级 AGENTS.md 中"是否允许提交、
提交前确认"之类的条款不作为 ABORT 理由，提交说明格式、语言、分批和读取边界相关的规则照常遵守。

单次 Codex 调用最长 20 分钟，超时会终止该进程，不自动重试。Codex 失败或超时时，显示其 stderr 的最后 20 行，
便于区分认证过期、限流、网络和上下文超限等原因；stdout 和 stderr 只写入本次运行的私有临时目录，退出时清理。

## 输入与上下文

Shell 先在本地检查所选文件名是否属于敏感文件，并只对 diff 的新增行检查高置信度凭证；
上下文行和删除行已在历史中，不再因既有测试数据误报。发送给 Codex 的初始 prompt 只包含任务、范围、
文件名与状态等元数据，不嵌入文件正文、diff 或规则正文；Codex 按候选功能组只读取必要的规则和 diff。
每次工具输出建议不超过约 6000 tokens，大文件按 diff 片段读取，遇到截断时缩小范围补读，不能仅凭文件名猜测变化。

每次调用前都检查实际 stdin 字节数，修正请求也受同一上限约束，且不回传旧模型回复正文。完整清单使 prompt
超过 128 KiB 时，脚本把冻结的文件清单、适用规则路径和修正反馈写入本次运行的私有临时目录，prompt 只传清单路径、
文件总数和任务，由 Codex 分段读取；清单保留稳定 ID 和初始暂存标记，退出时清理。移出清单后仍超限时，
报告实际字节数并在调用模型和 Git 写入前停止。

128 KiB 是脚本的保守输入预算，不是模型 token 上限。Codex 自动加载的规则、运行时指令和后续工具结果另占上下文，
脚本不能保证整个会话不超限，也不通过截断输入或扩大窗口配置绕过限制。

## 分批与提交说明

默认以便于追溯、搜索和回滚为目标，优先按独立功能、问题修复、重构或维护目标分批，并结合变更类型、兼容影响、
迁移关系和依赖顺序排列。独立事项分别提交，同一功能的源码、测试、配置和文档保持同批；不按目录、扩展名或固定数量
机械拆分。只有一个完整目标或无法安全拆开时才用单批。所有初始 staged 文件进入第一批。

提交说明格式为 `<type>(<scope>): <中文功能摘要>`，正文为 2–5 条连续单行 `- ` bullet。提交规则内嵌在脚本中，
可通过 `commit --print-prompt` 审核。

## 校验与 Git 写入

模型回复只作为数据解析，不作为 Shell 执行。写入前，Shell 检查分组是否覆盖全部文件、提交说明格式、既有暂存边界，
以及 HEAD、index 和选中文件有没有变化；之后用显式路径暂存、创建 commit 并回读提交说明。

- 运行期间只冻结选中的文件：HEAD、分支、整个 index 和选中文件的内容不能变化，范围外的工作区变化允许
  IDE 或其他 Agent 并行修改，它们不会被提交。默认模式下，运行期间新出现的变化会在结束时提示数量。
- `index.lock` 短暂存在时最多等待约 3 秒，不删除他人的锁；仍被占用才报错。脚本自身的 Git 读操作不刷新 index，
  减少与其他工具争用锁。
- 同批按 tracked/untracked 分组，用 NUL 路径流最多执行两次 `git add`；初始已暂存且没有工作区变化的路径跳过重复暂存。
  暂存后确认 cached diff 恰好是本批路径。
- index 校验比较路径、模式和 blob 哈希；普通文件内容指纹分块共用 Git 进程，符号链接和子模块单独检查。
- 解析只读取 BEGIN/END 块，块外说明、代码围栏和多余空行忽略，`FILES:` 与逗号分隔也能识别。
- 回复结构错误（缺少 FILES 或 END、非法或重复的 file_id、批数不符、初始暂存文件不在第一批）、遗漏文件和
  提交说明不合格共用一次修正机会：显示固定诊断，并在 Git 写入前要求模型重新生成完整分批，不回传旧回复正文。
  仍未通过就停止，不自动补交、省略文件或放宽说明格式。模型输出 ABORT 时立即停止。
- 模型调用失败、超时、状态漂移以及 Git 写入失败都不自动重试，已有的 commit 和 index 保留。
- 不编辑源码、不运行 hooks、不 push，也不改写历史。

正常执行时隐藏 Codex 和 Git 的详细输出，每 5 秒提示当前阶段；完成后只显示提交 hash、主题和结果。失败时显示错误
以及是否已开始 Git 写入；只有 Codex 失败或超时才附带其 stderr 尾部。`--dry-run` 和 `--print-prompt` 只在本地输出实际将发送的 prompt，不调用模型。
