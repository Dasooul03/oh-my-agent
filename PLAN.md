# oh-my-agent (`ohm`) — 实施计划

> 跨 AI coding agent 的「审计 + 治理 + 反馈」三合一控制层。
> Go 单二进制，Windows 优先。v1 覆盖 Claude Code / Gemini CLI / OpenCode / Codex。

---

## 1. 背景与调研结论

### 1.1 工作区现状
- 当前工作区 `D:\agent\oh-my-agent-_demo` 为空，greenfield 项目。
- 兄弟目录（`bossAgent` / `openclaude-website` / `keeplearning` / `PR-Review` / `.reasonix` / `.codegraph`）均非多 agent 管理器，无可复用代码。

### 1.2 OpenDesign 如何识别本地 agent（澄清）
- **识别层（非 MCP）**：维护 agent 清单 → 扫 `PATH` 判断 `available` → 跑 `<cli> --version` 拿版本 → 跑各 CLI 的模型命令拿模型列表。本机实测：PATH 上的 `claude`/`opencode`/`reasonix`/`copilot` 恰好是 OD 里 `available:true` 的那 4 个，验证了「PATH 扫描 + 适配器」机制。
- **控制层（MCP）**：OD 守护进程通过 MCP 暴露 `list_agents`/`start_run` 给上层 agent；再用「子进程 + per-CLI 适配器」驱动各 agent CLI。
- **结论**：agent 本身不暴露 MCP；OD 靠「知道每个 CLI 怎么启动」的适配器统一调度。`ohm` 不复用 OD，自建。

### 1.3 GitHub 同类项目调研（已做透的方向）
| 赛道 | 状态 | 代表项目 |
|---|---|---|
| Key / 凭证 / profile 管理 | ✅ 已做透 | `burakdede/aisw`(Rust, Win) |
| 检测 / 安装 / 更新 | ✅ 已做 | `kevinelliott/agentmanager`(Go) |
| 规则同步（AGENTS.md→CLAUDE.md/GEMINI.md/.cursorrules） | 🟦 拥挤 | `ai-rules-sync`(123★)、`agentinit`、`@mongez/agent-kit`、`obielin/agentsync` |
| MCP 配置跨 agent 同步 | 🟦 拥挤 | `nicepkg/vsync`、`xjeway/mcp-manager`(Tauri,Win)、`sync-mcp-cfg`、`unified-mcp-manager` |
| 统一成本聚合 | ✅ 已占 | `ben-vargas/ai-ccusage`(跨15+)、`mag123c/toktrack`(Rust,40ms) |
| 跨 agent 会话/并行 | ✅ 已做 | `kbwo/ccmanager`(1.2k★)、`johannesjo/parallel-code`(含 AI Arena)、`wmux`(Win) |
| 同题跨 agent 对决 | ✅ 已做 | `cc-switch --all`、`parallel-code` AI Arena |

### 1.4 确认的空白点
| 方向 | 状态 | 说明 |
|---|---|---|
| 跨 agent 统一体检 doctor | ⬜ 空白 | 只有单家 `claude-doctor` |
| 跨 agent 统一舰队状态 ls | ⬜ 空白 | agentmanager=安装，aisw=key，没人合成一张表 |
| **跨 agent 统一审计时间线** | ⬜ **空白** | 单家审计有（`jspanos/claude-hooks`、`Boucle/session-log`、`EvanL1`），跨 agent 聚合没有 |
| **跨 agent 权限/策略投影** | ⬜ 空白（有硬伤） | 各 agent 权限模型不兼容，投影会语义丢失 |
| **审计结果反馈进 agent 上下文** | ⬜ **空白** | session-handoff 手动单家；`agentmemory` 记知识不记动作；无人做「审计→上下文」闭环 |

### 1.5 需求真实性证据
- **审计/治理**：codex#16732 原文——有人在做「跨 Codex/Claude/OpenCode 的多 agent 编排，需要 file-level locking」，明确要跨 agent 统一 hook 治理。claude#5892（bash 绕过写权限）、#31604（Full Access toggle）、codex#16301（对齐 claude 权限 hook）均证明安全治理需求真实。
- **反馈/上下文闭环**：`softaworks/agent-toolkit`(2.1k★) session-handoff、`aitmpl` session-handoff、`skillsmp` claude-session-handoff（描述写「recover context from prior Claude Code session → handoff for Codex or another agent」）、jdhodges 博客、《Session Handoff Protocol》——人们已在手动把一个 agent 的历史喂给另一个，但都是单家、手动、lossy。
- **hook 注入可行性已验证**：claude `SessionStart`→`additionalContext`（官方）、`warm-start`、`claude-memory-compiler`(1.1k★)、`claude-mem` 均在用；gemini `SessionStart` 同字段；opencode `session.start` + `experimental.session.compacting`。
- **MCP 路径已验证**：`conversation-handoff-mcp`（zenn）用 MCP 做跨项目/跨 agent handoff，证明 MCP 反馈路径被认可。

---

## 2. 产品定位

**ohm = 跨 AI coding agent 的「共享记忆 + 治理层」**

```
        ┌─────────────────────────────────────────────────────┐
        │   ohm = 跨 agent 的"共享记忆 + 治理层"              │
        └─────────────────────────────────────────────────────┘
   ① 记录  (audit ingest)     →  统一 jsonl 时间线
   ② 治理  (policy check)     →  一处策略→各 agent 原生 hook 阻断
   ③ 反馈  (context feed)     →  把审计结果灌回 agent 上下文
        ├─ 被动: SessionStart/UserPromptSubmit hook 自动注入摘要
        └─ 主动: MCP server，agent 按需查 audit_recent/search/who_changed
```

**为什么这个定位赢（护城河）：**
- 单家审计工具（`jspanos/claude-hooks` 等）只能给人看；`ohm` 跨 4 家 + 能喂回 agent。
- `agentmemory`(1.3k★) 做跨 agent 记忆但**不接 hook 治理**；`ohm` 审计+治理+反馈三合一。
- `conversation-handoff-mcp` 做 handoff 但**不记动作、不治策略**。
- 与 `aisw`(key)/`agentmanager`(安装)/`vsync`(配置同步)/`ai-ccusage`(成本) **全互补，不竞争**。

---

## 3. 核心架构

**关键设计：策略/审计逻辑只在 `ohm` 里一份，每个 agent 装的 hook 只是一行「薄 shim」调用 `ohm`。**

```
agent 事件触发 → 薄 shim 脚本 → `ohm hook ingest <agent> <event>`(记录)
                                    或 `ohm policy check <agent> <event>`(判定阻断)
                              → ohm 读 stdin JSON → 归一化 → 写 ~/.ohm/audit/YYYY-MM-DD.jsonl
                              → 策略匹配 → exit 0 放行 / exit 2 阻断(带 reason)
```

每个 agent 的 hook 配置只是指向 `ohm` 的 shim，**真正逻辑全在 ohm**——保证「一处改、处处生效」，也避免策略散到 4 种格式。

### 3.1 归一化事件模型（ohm canonical）
```json
{
  "ts": "2026-07-03T10:00:00Z",
  "agent": "claude",
  "event": "tool.before",
  "session_id": "...",
  "cwd": "/path/to/project",
  "tool": "bash",
  "args": {"command": "rm -rf /"},
  "result": null,
  "blocked": true,
  "reason": "policy: deny rm -rf"
}
```
事件映射：`tool.before` → claude `PreToolUse` / gemini `BeforeTool` / codex `PreToolUse` / opencode `PreToolUse`。

### 3.2 策略文件 `ohm-policy.yaml`
```yaml
deny:
  - { tool: bash, pattern: "rm -rf" }
  - { tool: bash, pattern: "git push --force" }
  - { tool: bash, pattern: "git push.*main" }
ask:                                  # v2: 改为 ask 而非 deny
  - { tool: edit, glob: "**/.env*" }
```

---

## 4. 命令总表

```
# ① 审计（W1-2）
ohm audit install [--agents claude,gemini,codex,opencode] [--scope global|project]
ohm audit uninstall
ohm audit log     [--agent X] [--since 7d] [--tool bash]
ohm audit grep <pattern>
ohm audit replay <session-id>

# ② 策略（W3）
ohm policy init          # 生成 ohm-policy.yaml
ohm policy install       # 装"阻断 shim"
ohm policy check <agent> <event>   # 内部：读 stdin→匹配规则→exit 0/2

# ③ 反馈（W4-5）
ohm context install [--agents claude,gemini,opencode] [--scope global]  # 管道A：被动注入
ohm context uninstall
ohm context brief [--cwd .] [--since 24h]   # 内部：读 audit jsonl → 渲染 markdown brief
ohm mcp install          # 管道B：写各 agent mcp 配置
ohm mcp uninstall
ohm mcp serve            # stdio MCP server

# 内部命令（被 shim 调用）
ohm hook ingest <agent> <event>    # 读 stdin→写统一日志
```

### 4.1 反馈层管道 A：被动自动注入（默认开）
`ohm context install` 给每个 agent 装一个 SessionStart hook shim，调用 `ohm context brief` 生成摘要并塞进 `additionalContext`。注入内容（自适应 token 预算，默认 <1500 token）：
```
## ohm context (auto, last 24h in this worktree)
- 3 sessions across claude(2)/gemini(1), 47 tool calls, 0 blocked
- Last action (12m ago, claude): edited src/auth.ts (jwt refactor)
- Files touched: src/auth.ts, tests/auth.test.ts
- Open thread: codex session #c4a1 was blocked: "git push --force" (policy)
- Resume hint: claude was mid-refactor on JWT validation
```
复用已有 hook 通道，无需 agent 改任何东西；compact 后自动重注入（warm-start 模式）。

### 4.2 反馈层管道 B：主动 MCP 查询（opt-in）
`ohm mcp serve` 自带 stdio MCP server（`mark3labs/mcp-go`），`ohm mcp install` 写入各 agent 的 mcp 配置。暴露工具：
- `ohm_audit_recent({agent?, cwd?, since?})` — 最近动作
- `ohm_audit_search({query, agent?, cwd?})` — 搜历史（"谁改过 auth？"）
- `ohm_who_changed({path, since?})` — 文件被谁动过（多 agent 同 worktree 排障）
- `ohm_policy_status()` — 当前策略 + 最近被阻动作
- `ohm_handoff({from_session})` — 生成跨 agent handoff 摘要（基于真实审计而非 jsonl 解析）

agent 能在对话中说「用 ohm 看看上次 claude 在这个项目做了啥」→ 自动调 MCP 工具。

---

## 5. Agent 覆盖矩阵（诚实标注进 README）

| agent | 审计(记录) | 阻断(策略) | 反馈A注入 | 反馈B(MCP) | 说明 |
|---|---|---|---|---|---|
| Claude Code | ✅全工具 | ✅ | ✅ SessionStart/UserPromptSubmit | ✅ | 17 事件，最全 |
| Gemini CLI | ✅全工具 | ✅ BeforeTool | ✅ SessionStart | ✅ | 事件丰富 |
| OpenCode | ✅全工具 | ✅ PreToolUse | ✅ session.start | ✅ | 经 hooks.yaml/插件 |
| Codex | ⚠️仅 bash | ⚠️仅 bash | ⚠️ SessionStart(待查) | ✅ | apply_patch 无 hook(#16732) |

**各 agent hook 配置位置：**
| agent | hook 配置 | 格式 |
|---|---|---|
| Claude Code | `~/.claude/settings.json`（user-level，避开 #45438 plugin 丢弃 bug） | JSON |
| Gemini CLI | `.gemini/settings.json` | JSON |
| OpenCode | `~/.config/opencode/hook/hooks.yaml` | YAML |
| Codex | `~/.codex/config.toml` | TOML |

---

## 6. 项目结构（Go + cobra）

```
oh-my-agent/
├── cmd/ohm/
│   ├── audit.go          # audit install/uninstall/log/grep/replay
│   ├── policy.go         # policy init/install/check
│   ├── context.go        # ★ context install/uninstall/brief（管道A）
│   ├── mcp.go            # ★ mcp install/uninstall/serve（管道B）
│   └── hook.go           # hook ingest（内部）
├── internal/
│   ├── agent/            # 检测 + 清单: claude/gemini/codex/opencode
│   ├── hook/             # 各 agent hook 配置读写器
│   │   ├── claude.go     # JSON settings.json
│   │   ├── gemini.go     # JSON .gemini/settings.json
│   │   ├── codex.go      # TOML config.toml
│   │   └── opencode.go   # YAML hooks.yaml
│   ├── event/            # 归一化 Event 模型(各 agent schema → 统一)
│   ├── sink/             # 追加式 jsonl 存储 (~/.ohm/audit/)
│   ├── policy/           # 规则解析 + matcher + 投影器
│   ├── context/          # ★ brief 渲染器(audit jsonl → markdown, token 预算)
│   ├── mcp/              # ★ stdio MCP server (mark3labs/mcp-go)
│   └── shim/             # 内嵌 shim 脚本模板(bash + PowerShell)
├── shim/
│   ├── hook.{sh,ps1}
│   ├── policy-check.{sh,ps1}
│   └── context-inject.{sh,ps1}    # ★ SessionStart 调 ohm context brief
├── catalog.yaml          # agent 清单 + 各自路径/解析规则
├── go.mod
└── README.md
```

**依赖：** `spf13/cobra`(CLI)、`mark3labs/mcp-go`(MCP server)、`pelletier/go-toml`(TOML)、`gopkg.in/yaml.v3`(YAML)。

---

## 7. 里程碑（5 周）

### W1：审计内核 + claude 适配器
- agent 检测（PATH 扫描 + 版本探测）
- Event 归一化模型
- sink（`~/.ohm/audit/YYYY-MM-DD.jsonl` 追加存储）
- `ohm hook ingest` 内部命令
- **claude 适配器**（读 stdin JSON → 归一化 → 写 sink）
- 项目骨架：go.mod / cobra 根命令 / catalog.yaml
- **验收**：跑 `claude -p "ls"`，`~/.ohm/audit/今天.jsonl` 出现事件

### W2：gemini + opencode + codex 适配器 + 查询
- gemini 适配器（BeforeTool/AfterTool/SessionStart）
- opencode 适配器（PreToolUse/PostToolUse，经 hooks.yaml）
- codex 适配器（bash-only，标注 #16732 限制）
- `ohm audit install`（批量装审计 shim 到各 agent）
- `ohm audit log` / `ohm audit grep`
- **验收**：3 家 agent 动作进同一日志；`ohm audit log` 输出统一时间线

### W3：策略层
- `ohm-policy.yaml` 规则解析
- policy matcher（tool + pattern + glob）
- `ohm policy check` 内部命令（读 stdin → 匹配 → exit 0/2）
- 阻断 shim 安装（`ohm policy install`）
- **验收**：在 claude/gemini/opencode 里跑 `rm -rf` 被拦且带 reason

### W4：反馈层管道 A（被动注入）
- `ohm context brief` 渲染器（audit jsonl → markdown，token 预算 <1500）
- SessionStart / UserPromptSubmit 注入 shim（`ohm context install`）
- compact 后重注入支持
- **验收**：新开 claude/gemini/opencode 会话，上下文里出现 ohm brief

### W5：反馈层管道 B（MCP）+ Windows + 测试
- `ohm mcp serve`（mark3labs/mcp-go，stdio）
- `ohm mcp install`（写各 agent mcp 配置：claude.json/settings.json/config.toml/hooks.yaml）
- MCP 工具：audit_recent / audit_search / who_changed / policy_status / handoff
- Windows PowerShell shim 版本
- `ohm doctor` 自检（key/配置/hook 装载）
- aider 只读 ingestion（解析 `~/.aider.chat.history.md`，无 hook）
- 单测（金标准）+ 集成测试 + E2E
- **验收**：Windows 上 claude 装得通、拦得住、注入出现、MCP 工具可调

---

## 8. 验证方式

- **单测**：event 归一化、policy matcher、各 agent 配置写入器用**金标准文件**对比（settings.json / config.toml / hooks.yaml 输出）
- **集成**：headless 跑 `claude -p` / `gemini -p` / `codex exec` / `opencode run` 触发 bash，断言 `~/.ohm/audit/` 有事件
- **E2E**：跨 agent 断言 `rm -rf` 全被 block；SessionStart 注入出现；MCP 工具可调

---

## 9. 风险与对策

| 风险 | 对策 |
|---|---|
| codex apply_patch 无 hook(#16732) | README 诚实标"codex 仅 bash"；watch 上游 issue |
| claude plugin 模式 SessionStart additionalContext 被丢弃(#45438) | shim 装 **user-level** settings.json，不装 plugin |
| 各 agent schema 随版本漂移 | 每 adapter 配金标准测试 + 版本 pin |
| Windows shim 路径/执行策略 | 提供 PowerShell shim + `ohm doctor` 自检 |
| agent 加载 hook 需重启 | 文档说明（claude 重启、gemini `/hooks`、codex 重载） |
| MCP 反馈与 hook 注入重复灌上下文 | 默认只开管道 A；管道 B opt-in；brief 控 token 预算 |

---

## 10. 与现有工具的关系（全互补，不竞争）

| 工具 | 做什么 | ohm 关系 |
|---|---|---|
| `burakdede/aisw` | key/profile 管理（Rust, Win） | 互补：aisw 管 key，ohm 管动作/治理 |
| `kevinelliott/agentmanager` | 检测/安装/更新（Go） | 互补：agentmanager 管装，ohm 管跑起来后的治理 |
| `nicepkg/vsync` | 配置/MCP/skills 同步 | 互补：vsync 同步静态配置，ohm 同步动态动作+策略 |
| `ben-vargas/ai-ccusage` | 统一成本聚合 | 互补：成本维度，ohm 是安全/治理维度 |
| `jspanos/claude-hooks` | claude 单家审计 hook | ohm 是跨 4 家 + 含反馈闭环 |
| `agentmemory`(1.3k★) | 跨 agent 持久记忆（语义检索） | 互补：ohm 记"动作+治理"，它记"知识+决策" |
| `warm-start`(claude) | SessionStart 注入项目状态 | ohm 管道 A 灵感来源；ohm 跨 agent + 基于真实审计 |
| `session-handoff` skills | 手动生成 handoff 文档 | ohm `mcp handoff` 自动化、基于真实动作日志 |
| `conversation-handoff-mcp` | MCP 做 claude 桌面跨项目 handoff | ohm 管道 B 先例验证；ohm 扩到 4 家 + 含治理 |

**ohm 是唯一「审计 + 治理 + 反馈」三合一跨 agent 层。**

---

## 11. v1 范围确认（已与用户对齐）

- **形态**：CLI 工具（Go 单二进制）
- **首批 agent**：Claude Code + Gemini CLI + OpenCode + Codex（4 个都要覆盖）
- **三层都做**：①审计 + ②治理 + ③反馈（管道 A 被动注入 + 管道 B MCP 主动查询）
- **平台**：Windows 优先（PowerShell shim），兼顾 macOS/Linux（bash shim）
- **工期**：5 周

---

## 附：关键调研引用

- codex#16732 — 跨 Codex/Claude/OpenCode 多 agent 编排需 file-level locking（核心需求证据）
- claude#5892 — bash 绕过写权限的安全顾虑
- claude#31604 — Full Access toggle（跨 agent 权限 UX 迁移需求）
- codex#16301 — codex 想对齐 claude 的 PermissionRequest hook
- claude#45438 — plugin 模式 SessionStart additionalContext 被丢弃（→ user-level 安装）
- `softaworks/agent-toolkit`(2.1k★) — session-handoff skill，证明跨会话上下文需求
- `skillsmp` claude-session-handoff — "recover context from prior Claude Code session → handoff for Codex or another agent"
- `warm-start` / `claude-memory-compiler`(1.1k★) / `claude-mem` — SessionStart 注入先例
- `conversation-handoff-mcp`(zenn) — MCP 做跨项目/跨 agent handoff 先例
- `mark3labs/mcp-go` — Go MCP server 库选型
