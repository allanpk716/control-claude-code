# Phase 1: Gateway Foundation - Research

**Researched:** 2026-02-11
**Domain:** Go 网关进程管理 + Claude Agent SDK Bridge + 跨平台子进程控制
**Confidence:** HIGH (SDK API via official docs) / MEDIUM (Go patterns via training + official pkg docs)

## Summary

Phase 1 的核心是构建一个 Go 网关，通过 Node.js SDK Bridge 与 Claude Code 交互。研究覆盖了三个关键领域：

1. **Claude Agent SDK (`@anthropic-ai/claude-agent-sdk`)** — 这是与 Claude Code 交互的官方 TypeScript SDK。SDK 提供了 `query()` 函数作为核心 API，支持流式输入模式（AsyncGenerator）、会话管理（session resume/fork）、权限控制（4 种模式 + canUseTool 回调）、工具控制、中断（AbortController）等完整能力。SDK 已从旧包名 `@anthropic-ai/claude-code` 迁移到 `@anthropic-ai/claude-agent-sdk`。

2. **Go 跨平台进程管理** — Unix 使用 `syscall.SysProcAttr{Setpgid: true}` 创建进程组，通过 `syscall.Kill(-pgid, signal)` 杀死整个进程组；Windows 使用 `golang.org/x/sys/windows` 的 Job Object API 实现类似功能。Go 标准库的 `embed` 包可将 bridge JS 文件嵌入二进制。

3. **参考项目分析** — claude-code-webui (sugyan) 直接使用 SDK 的 `query()` API，通过 session resume 管理会话；claude-code-web (vultuk) 使用 node-pty 模拟终端方式。Happy 项目采用 CLI wrapper 方案。SDK Bridge 方案（类似 sugyan 的做法）是最佳选择，与用户决策一致。

**Primary recommendation:** 使用 `@anthropic-ai/claude-agent-sdk` 的流式输入模式（Streaming Input Mode），通过 AsyncGenerator 实现多轮对话，Go 与 bridge 之间用 JSON Lines over stdin/stdout 通信。

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `@anthropic-ai/claude-agent-sdk` | latest | Claude Code 交互 SDK | Anthropic 官方 SDK，提供完整的会话管理、权限控制、流式输出 |
| Go 1.22+ | 1.22+ | 网关主语言 | 标准 Go 项目布局，静态编译，跨平台 |
| `gopkg.in/yaml.v3` | v3 | YAML 配置解析 | Go 生态最成熟的 YAML 库，标签式映射 |
| `modernc.org/sqlite` | latest | SQLite 驱动（纯 Go） | 无 CGO 依赖，跨平台编译无障碍 |
| `golang.org/x/sys/windows` | latest | Windows Job Object API | Go 官方扩展库，Windows 进程组管理必需 |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `log/slog` | stdlib | 结构化日志 | Go 1.21+ 标准库，零依赖，满足需求 |
| `github.com/google/uuid` | v1 | UUID 生成 | 会话 ID 生成 |
| GoReleaser | v2 | 跨平台构建发布 | 构建 Windows/Linux/macOS 二进制 |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `modernc.org/sqlite` | `mattn/go-sqlite3` | go-sqlite3 需要 CGO，跨平台编译困难，但性能略好 |
| `gopkg.in/yaml.v3` | `github.com/spf13/viper` | Viper 功能更多（env/flag/remote），但项目只需 YAML + 默认值，过重 |
| 手写状态机 | `looplab/fsm` | 6 种状态的 FSM 手写更清晰可控，外部库增加依赖但无显著收益 |
| `log/slog` | `go.uber.org/zap` | zap 性能更好但非必需，slog 零依赖更适合 |

**Installation (bridge):**
```bash
npm install @anthropic-ai/claude-agent-sdk
```

**Go modules:**
```bash
go get gopkg.in/yaml.v3
go get modernc.org/sqlite
go get golang.org/x/sys/windows
go get github.com/google/uuid
```

## Architecture Patterns

### Recommended Project Structure
```
control-claude-code/
├── gateway/                    # Go 网关
│   ├── cmd/
│   │   └── gateway/
│   │       └── main.go         # 入口
│   ├── internal/
│   │   ├── config/             # YAML 配置加载
│   │   ├── process/            # 跨平台进程管理
│   │   │   ├── manager.go      # 进程管理器（会话生命周期）
│   │   │   ├── session.go      # 单个会话状态机
│   │   │   ├── bridge.go       # bridge 进程启动/通信
│   │   │   ├── process_unix.go # Unix 进程组 (build tag)
│   │   │   └── process_windows.go # Windows Job Object (build tag)
│   │   ├── protocol/           # JSON Lines 协议定义
│   │   │   ├── messages.go     # Go 侧消息类型
│   │   │   └── codec.go        # JSON Lines 编解码
│   │   ├── store/              # SQLite 持久化
│   │   └── embed/              # 嵌入的 bridge 文件释放
│   ├── pkg/                    # 可导出的公共包（如有）
│   └── go.mod
├── sdk-bridge/                 # Node.js SDK Bridge
│   ├── src/
│   │   └── index.ts            # Bridge 主入口
│   ├── package.json
│   └── tsconfig.json
├── package.json                # Monorepo root (npm workspaces)
└── .goreleaser.yaml
```

### Pattern 1: SDK Bridge 通信协议 (JSON Lines over stdin/stdout)

**What:** Go 网关启动 Node.js bridge 子进程，通过 stdin/stdout 交换 JSON Lines 消息。每行一个完整 JSON 对象，以 `\n` 分隔。

**When to use:** 所有 Go 与 Claude Code 的交互都通过此协议。

**Go → Bridge 消息类型:**
```typescript
// Bridge 接收的命令
type BridgeCommand =
  | { type: "create_session"; sessionId: string; config: SessionConfig }
  | { type: "send_message"; sessionId: string; message: string; images?: ImageAttachment[] }
  | { type: "approve_permission"; sessionId: string; toolUseId: string; approved: boolean }
  | { type: "answer_question"; sessionId: string; questionId: string; answer: string }
  | { type: "abort"; sessionId: string }
  | { type: "set_permission_mode"; sessionId: string; mode: PermissionMode }
  | { type: "resume_session"; sessionId: string; previousSessionId: string }
  | { type: "stop_session"; sessionId: string }

interface SessionConfig {
  workingDirectory: string;
  permissionMode: "default" | "acceptEdits" | "bypassPermissions" | "plan";
  allowedTools?: string[];
  systemPrompt?: string;
  maxTurns?: number;
  model?: string;
}
```

**Bridge → Go 消息类型:**
```typescript
// Bridge 发送的事件
type BridgeEvent =
  | { type: "session_ready"; sessionId: string; sdkSessionId: string }
  | { type: "message"; sessionId: string; message: SDKMessage }
  | { type: "permission_request"; sessionId: string; toolUseId: string; tool: string; input: any }
  | { type: "ask_user"; sessionId: string; questionId: string; question: string }
  | { type: "session_complete"; sessionId: string; result: any }
  | { type: "session_error"; sessionId: string; error: string; code?: string }
  | { type: "heartbeat"; timestamp: number }
  | { type: "bridge_ready"; version: string }
```

### Pattern 2: Claude Agent SDK 流式输入模式 (Bridge 内部)

**What:** Bridge 内部使用 SDK 的 Streaming Input Mode，通过 AsyncGenerator 向 SDK 推送用户消息。

**Source:** [Claude Agent SDK - Streaming Input](https://platform.claude.com/docs/en/agent-sdk/streaming-vs-single-mode)

```typescript
import { query } from "@anthropic-ai/claude-agent-sdk";

class SessionRunner {
  private abortController = new AbortController();

  async *messageGenerator(): AsyncGenerator<any> {
    while (true) {
      const msg = await this.waitForMessage();
      if (msg === null) return;
      yield {
        type: "user" as const,
        message: { role: "user" as const, content: msg.message }
      };
    }
  }

  async run(config: SessionConfig) {
    const q = query({
      prompt: this.messageGenerator(),
      options: {
        cwd: config.workingDirectory,
        permissionMode: config.permissionMode,
        allowedTools: config.allowedTools,
        abortController: this.abortController,
        canUseTool: async (toolName, toolInput) => {
          this.sendToGo({ type: "permission_request", sessionId: this.sessionId, tool: toolName, input: toolInput });
          const decision = await this.waitForPermissionDecision();
          return decision.approved;
        }
      }
    });

    for await (const message of q) {
      this.sendToGo({ type: "message", sessionId: this.sessionId, message });
      if (message.type === "system" && message.subtype === "init") {
        this.sdkSessionId = message.session_id;
        this.sendToGo({ type: "session_ready", sessionId: this.sessionId, sdkSessionId: message.session_id });
      }
    }
  }
}
```

### Pattern 3: 跨平台进程管理 (Go Build Tags)

**What:** 使用 Go build tags 分离 Unix 和 Windows 的进程管理实现。

**Unix (process_unix.go):**
```go
//go:build !windows

package process

import (
    "os/exec"
    "syscall"
)

func setProcAttr(cmd *exec.Cmd) {
    cmd.SysProcAttr = &syscall.SysProcAttr{
        Setpgid: true, // 创建新进程组
    }
}

func killProcessGroup(cmd *exec.Cmd) error {
    if cmd.Process == nil {
        return nil
    }
    pgid, err := syscall.Getpgid(cmd.Process.Pid)
    if err != nil {
        return err
    }
    return syscall.Kill(-pgid, syscall.SIGTERM)
}

func forceKillProcessGroup(cmd *exec.Cmd) error {
    if cmd.Process == nil {
        return nil
    }
    pgid, err := syscall.Getpgid(cmd.Process.Pid)
    if err != nil {
        return err
    }
    return syscall.Kill(-pgid, syscall.SIGKILL)
}
```

**Windows (process_windows.go):**
```go
//go:build windows

package process

import (
    "os/exec"
    "golang.org/x/sys/windows"
)

type jobHandle struct {
    handle windows.Handle
}

func createJobObject() (*jobHandle, error) {
    handle, err := windows.CreateJobObject(nil, nil)
    if err != nil {
        return nil, err
    }
    // 配置 Job Object: 子进程随 Job 终止
    info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
    info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
    _, err = windows.SetInformationJobObject(
        handle,
        windows.JobObjectExtendedLimitInformation,
        uintptr(unsafe.Pointer(&info)),
        uint32(unsafe.Sizeof(info)),
    )
    if err != nil {
        windows.CloseHandle(handle)
        return nil, err
    }
    return &jobHandle{handle: handle}, nil
}

func (j *jobHandle) AssignProcess(cmd *exec.Cmd) error {
    processHandle := windows.Handle(cmd.Process.Pid) // 需要 OpenProcess
    return windows.AssignProcessToJobObject(j.handle, processHandle)
}

func (j *jobHandle) Terminate() error {
    return windows.TerminateJobObject(j.handle, 1)
}
```

### Pattern 4: 会话状态机 (6 种状态)

**What:** 每个会话维护一个有限状态机，状态转换严格定义。

```
                    ┌──────────┐
         create     │ starting │
        ────────►   └────┬─────┘
                         │ bridge ready
                         ▼
                    ┌──────────┐    idle timeout    ┌──────┐
                    │ running  │ ──────────────────► │ idle │
                    └────┬─────┘ ◄────────────────── └──────┘
                         │         new message
                         │
              ┌──────────┼──────────┐
              │ stop     │ error    │ user restart
              ▼          ▼          ▼
         ┌─────────┐ ┌───────┐ ┌────────────┐
         │ stopped │ │ error │ │ restarting │
         └─────────┘ └───────┘ └────────────┘
```

**状态转换表:**

| From | To | Trigger |
|------|----|---------|
| (none) | starting | create_session 命令 |
| starting | running | bridge 报告 session_ready |
| starting | error | 启动超时或 bridge 崩溃 |
| running | idle | 一段时间无消息交互 |
| running | stopped | 用户主动停止 |
| running | error | bridge 崩溃或异常 |
| idle | running | 收到新消息 |
| idle | stopped | 用户主动停止 |
| error | restarting | 用户请求重启 |
| stopped | restarting | 用户请求重启 |
| restarting | starting | 重启流程开始 |

### Anti-Patterns to Avoid

- **直接解析 CLI stdout:** 不要尝试解析 Claude Code CLI 的终端输出，格式不稳定且包含 ANSI 转义码。使用 SDK。
- **单 bridge 进程多会话:** 不要在一个 Node.js 进程中运行多个 SDK 会话。每个会话一个 bridge 进程，完全隔离。
- **同步等待权限:** 不要在 Go 侧同步阻塞等待权限响应。使用 channel 或 callback 异步等待。
- **忽略 stderr:** bridge 的 stderr 包含重要的警告和错误信息，必须捕获并转发。

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| JSON Lines 解析 | 自己拼接/分割 JSON 字符串 | Go: `bufio.Scanner` + `encoding/json`; TS: readline + `JSON.parse` | 处理不完整行、UTF-8 边界、大消息分片 |
| 进程组清理 (Unix) | 手动追踪子进程 PID | `syscall.SysProcAttr{Setpgid: true}` + `Kill(-pgid)` | 子进程可能 fork 出孙进程，PID 追踪不可靠 |
| 进程组清理 (Windows) | 手动 TerminateProcess | Windows Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) | 同上，Job Object 是 Windows 的标准方案 |
| YAML 配置 + 默认值 | 手写配置合并逻辑 | `gopkg.in/yaml.v3` 的 struct tag 默认值 + 手动 merge | yaml.v3 支持 struct tag，配合 Go 零值即可 |
| 嵌入文件释放 | 自己实现资源打包 | `embed.FS` + `os.WriteFile` 到临时目录 | Go 标准库，编译时嵌入，运行时释放 |
| UUID 生成 | 自己实现随机 ID | `github.com/google/uuid` | 标准 UUID v4，碰撞概率可忽略 |
| 结构化日志 | fmt.Printf | `log/slog` | 标准库，支持 JSON 输出、级别过滤、上下文字段 |
| SQLite 操作 | 手写 SQL 拼接 | `database/sql` + `modernc.org/sqlite` | 标准 database/sql 接口，参数化查询防注入 |

**Key insight:** Phase 1 的核心复杂度在于 Go ↔ Bridge 的通信协议设计和跨平台进程管理。这两个领域都有成熟的标准方案，不需要发明新轮子。

## Common Pitfalls

### Pitfall 1: Bridge 进程 stdout 污染
**What goes wrong:** bridge 中的 `console.log()` 或第三方库的输出混入 JSON Lines 流，导致 Go 侧 JSON 解析失败。
**Why it happens:** Node.js 默认 stdout 是共享的，任何代码都可以写入。
**How to avoid:** bridge 中所有日志输出到 stderr（`console.error()`），stdout 严格只用于 JSON Lines 协议消息。在 bridge 启动时重写 `console.log` 指向 stderr。
**Warning signs:** Go 侧出现 `invalid character` JSON 解析错误。

### Pitfall 2: JSON Lines 消息边界
**What goes wrong:** 大消息被 Node.js 的 stdout buffer 分成多次 write，Go 侧 `bufio.Scanner` 读到不完整的 JSON 行。
**Why it happens:** Node.js stdout 默认 buffer 大小有限，大 JSON 对象可能跨越多次 write。
**How to avoid:** Go 侧使用 `bufio.Scanner` 并设置足够大的 buffer（如 10MB）。确保 bridge 侧每条消息以 `\n` 结尾且是原子写入（单次 `process.stdout.write(JSON.stringify(msg) + '\n')`）。
**Warning signs:** 间歇性 JSON 解析错误，尤其在大消息时。

### Pitfall 3: Windows Job Object 时序
**What goes wrong:** 在 Windows 上，进程启动后才能分配到 Job Object，但进程可能在分配前就 fork 了子进程。
**Why it happens:** `exec.Cmd.Start()` 和 `AssignProcessToJobObject` 之间有时间窗口。
**How to avoid:** 使用 `CREATE_SUSPENDED` 标志启动进程，分配 Job Object 后再 Resume。或者在 Go 1.21+ 使用 `Cmd.Cancel` 回调。
**Warning signs:** Windows 上偶尔出现孤儿 Node.js 进程。

### Pitfall 4: 网关退出时子进程清理
**What goes wrong:** 网关被 SIGKILL 或 Windows TaskManager 强杀时，子进程变成孤儿。
**Why it happens:** SIGKILL 不可捕获，无法执行清理逻辑。
**How to avoid:** Unix: 设置 `Pdeathsig: syscall.SIGTERM` 让子进程在父进程死亡时收到信号。Windows: Job Object 的 `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` 在句柄关闭时自动终止所有子进程。
**Warning signs:** 网关崩溃后 `ps aux | grep node` 看到残留进程。

### Pitfall 5: SDK canUseTool 回调死锁
**What goes wrong:** SDK 调用 `canUseTool` 等待用户响应，但用户永远不响应，导致 SDK 会话永久挂起。
**Why it happens:** 权限请求通过 Go → WebSocket → 前端 → 用户的链路，任何环节断开都会导致无响应。
**How to avoid:** 在 Go 侧为权限请求设置超时（但用户决策说"无限等待"），所以应该在会话被终止时通过 AbortController 取消整个 query。确保 stop_session 命令能触发 abort。
**Warning signs:** 会话状态显示 running 但实际无任何输出。

### Pitfall 6: embed.FS 释放路径冲突
**What goes wrong:** 多个网关实例同时运行，释放 bridge 文件到同一临时目录导致冲突。
**Why it happens:** 使用固定路径释放嵌入文件。
**How to avoid:** 使用 `os.MkdirTemp` 创建唯一临时目录，网关退出时清理。或者使用带网关 PID 的目录名。
**Warning signs:** 文件锁错误或 bridge 启动失败。

## Code Examples

### Go: 嵌入并释放 Bridge 文件
```go
package embed

import (
    "embed"
    "io/fs"
    "os"
    "path/filepath"
)

//go:embed bridge/*
var bridgeFS embed.FS

// ExtractBridge 将嵌入的 bridge 文件释放到临时目录
func ExtractBridge() (string, error) {
    tmpDir, err := os.MkdirTemp("", "cc-bridge-*")
    if err != nil {
        return "", err
    }

    err = fs.WalkDir(bridgeFS, "bridge", func(path string, d fs.DirEntry, err error) error {
        if err != nil {
            return err
        }
        targetPath := filepath.Join(tmpDir, path)
        if d.IsDir() {
            return os.MkdirAll(targetPath, 0755)
        }
        data, err := bridgeFS.ReadFile(path)
        if err != nil {
            return err
        }
        return os.WriteFile(targetPath, data, 0644)
    })

    return tmpDir, err
}
```

### Go: JSON Lines 编解码器
```go
package protocol

import (
    "bufio"
    "encoding/json"
    "fmt"
    "io"
)

const maxScannerBuffer = 10 * 1024 * 1024 // 10MB

type Codec struct {
    scanner *bufio.Scanner
    writer  io.Writer
}

func NewCodec(r io.Reader, w io.Writer) *Codec {
    scanner := bufio.NewScanner(r)
    scanner.Buffer(make([]byte, 0, maxScannerBuffer), maxScannerBuffer)
    return &Codec{scanner: scanner, writer: w}
}

func (c *Codec) ReadMessage() (json.RawMessage, error) {
    if !c.scanner.Scan() {
        if err := c.scanner.Err(); err != nil {
            return nil, err
        }
        return nil, io.EOF
    }
    return json.RawMessage(c.scanner.Bytes()), nil
}

func (c *Codec) WriteMessage(msg any) error {
    data, err := json.Marshal(msg)
    if err != nil {
        return err
    }
    _, err = fmt.Fprintf(c.writer, "%s\n", data)
    return err
}
```

### Go: YAML 配置加载
```go
package config

import (
    "os"
    "gopkg.in/yaml.v3"
)

type Config struct {
    Server  ServerConfig  `yaml:"server"`
    Process ProcessConfig `yaml:"process"`
    Store   StoreConfig   `yaml:"store"`
    Log     LogConfig     `yaml:"log"`
}

type ServerConfig struct {
    Host string `yaml:"host"`
    Port int    `yaml:"port"`
}

type ProcessConfig struct {
    MaxSessions    int `yaml:"max_sessions"`
    StartupTimeout int `yaml:"startup_timeout_seconds"`
    StopTimeout    int `yaml:"stop_timeout_seconds"`
    IdleTimeout    int `yaml:"idle_timeout_minutes"`
}

type StoreConfig struct {
    Path string `yaml:"path"`
}

type LogConfig struct {
    Level string `yaml:"level"`
    Dir   string `yaml:"dir"`
}

func DefaultConfig() *Config {
    return &Config{
        Server:  ServerConfig{Host: "127.0.0.1", Port: 8080},
        Process: ProcessConfig{MaxSessions: 5, StartupTimeout: 30, StopTimeout: 10, IdleTimeout: 30},
        Store:   StoreConfig{Path: "./data/gateway.db"},
        Log:     LogConfig{Level: "info", Dir: "./logs"},
    }
}

func Load(path string) (*Config, error) {
    cfg := DefaultConfig()
    data, err := os.ReadFile(path)
    if err != nil {
        if os.IsNotExist(err) {
            return cfg, nil // 使用默认配置
        }
        return nil, err
    }
    if err := yaml.Unmarshal(data, cfg); err != nil {
        return nil, err
    }
    return cfg, nil
}
```

## Claude's Discretion Recommendations

基于研究结果，对用户标记为 Claude's Discretion 的项目给出建议：

### 进程数量上限默认值
**建议: 5**
理由：每个会话对应一个 Node.js bridge 进程 + 一个 Claude Code SDK 实例。每个 SDK 实例消耗约 100-200MB 内存。5 个并发会话约需 1GB 内存，对大多数开发机器合理。用户可通过配置文件调整。

### 进程健康检查机制
**建议: 心跳检测（主动）+ 进程退出检测（被动）双重机制**
- bridge 每 30 秒发送 heartbeat 消息到 Go
- Go 侧监听 `cmd.Wait()` 检测进程退出
- 如果 60 秒未收到 heartbeat，标记为 error 状态
- 心跳检测能发现 bridge 进程卡死（alive but unresponsive）的情况，纯被动检测无法覆盖

### 启动超时时间
**建议: 30 秒**
理由：SDK 初始化需要加载模型配置、建立连接。正常情况下 5-10 秒完成，但网络慢或首次运行时可能更久。30 秒足够宽裕且不会让用户等太久。

### 流式数据转发策略
**建议: 逐 chunk 实时转发**
理由：用户体验优先。SDK 输出的每条消息立即通过 JSON Lines 转发给 Go，Go 再立即推送给前端。微批量会引入延迟，对打字机效果体验有负面影响。JSON Lines 协议本身就是逐行的，天然适合实时转发。

### 权限回调异步等待流程
**建议: Go channel + 超时 context 模式**
```
1. Bridge 发送 permission_request 到 Go
2. Go 创建一个 channel 并注册到 pending permissions map
3. Go 将权限请求推送给前端（后续阶段通过 WebSocket）
4. 用户响应后，Go 将结果写入 channel
5. Bridge 侧的 canUseTool 回调通过 stdin 收到响应，返回结果
6. 如果会话被终止，关闭 channel 并通过 AbortController 取消
```

### 错误信息结构化传播
**建议: 统一错误信封格式**
```typescript
interface BridgeError {
  type: "session_error";
  sessionId: string;
  error: {
    code: string;       // 机器可读: "BRIDGE_CRASH", "SDK_ERROR", "TIMEOUT", "PERMISSION_DENIED"
    message: string;    // 人类可读描述
    details?: any;      // 原始错误信息（如 SDK 错误堆栈）
    recoverable: boolean; // 是否可恢复（用于前端决定是否显示重启按钮）
  };
}
```

### SDK 版本管理策略
**建议: bridge 的 package.json 锁定 SDK 版本，网关启动时打印 SDK 版本**
- 使用 `npm ci` 确保精确版本安装
- bridge 启动时在 `bridge_ready` 消息中包含 SDK 版本号
- 网关启动摘要中打印 SDK 版本，方便排查兼容性问题

### 多客户端同会话连接策略
**建议: Phase 1 不实现，预留接口**
Phase 1 没有 WebSocket/REST API，这是后续阶段的问题。但在设计 SessionManager 接口时，应该将"事件订阅"设计为支持多个订阅者的模式（pub/sub），而不是单一回调。

### Claude Code CLI 版本检测策略
**建议: 网关启动时执行 `claude --version` 检测**
- 解析版本号，检查是否满足最低版本要求
- 同时检测 Node.js 版本（`node --version`，要求 >= 18.0.0）
- 检测失败时打印清晰的错误信息和安装指引
- 版本信息包含在启动摘要中

## Claude Agent SDK 完整 API 参考

**Source:** [Claude Agent SDK - TypeScript](https://platform.claude.com/docs/en/agent-sdk/typescript) (HIGH confidence)

### query() 函数签名
```typescript
import { query } from "@anthropic-ai/claude-agent-sdk";

const response = query({
  prompt: string | AsyncGenerator,  // 单条消息或流式输入
  options: {
    // 核心选项
    cwd?: string;                    // 工作目录
    model?: string;                  // 模型选择
    maxTurns?: number;               // 最大轮次
    systemPrompt?: string;           // 系统提示词
    appendSystemPrompt?: string;     // 追加系统提示词

    // 权限控制
    permissionMode?: "default" | "acceptEdits" | "bypassPermissions" | "plan";
    allowedTools?: string[];         // 允许的工具列表
    disallowedTools?: string[];      // 禁止的工具列表
    canUseTool?: (tool: string, input: any) => Promise<boolean>; // 权限回调

    // 会话管理
    resume?: string;                 // 恢复会话 ID
    continue?: boolean;              // 继续上一个会话
    forkSession?: boolean;           // 分叉会话

    // 控制
    abortController?: AbortController; // 中断控制器

    // MCP
    mcpServers?: MCPServerConfig[];  // MCP 服务器配置
  }
});

// response 是 AsyncIterable<SDKMessage>
for await (const message of response) {
  // 处理消息
}

// 动态控制（流式模式）
await response.setPermissionMode("acceptEdits");
```

### SDK 消息类型
```typescript
// 系统初始化消息
{ type: "system", subtype: "init", session_id: string, ... }

// 助手消息（流式文本、工具调用等）
{ type: "assistant", message: { role: "assistant", content: ContentBlock[] } }

// 内容块类型
type ContentBlock =
  | { type: "text", text: string }
  | { type: "tool_use", id: string, name: string, input: any }
  | { type: "tool_result", tool_use_id: string, content: string }

// 结果消息（会话完成）
{ type: "result", subtype: string, result: string, ... }
```

### 权限处理 (canUseTool + AskUserQuestion)
```typescript
// Source: https://platform.claude.com/docs/en/agent-sdk/user-input

// canUseTool 回调 - 工具权限审批
canUseTool: async (toolName: string, toolInput: any) => {
  // 返回 true 允许，false 拒绝
  return true;
}

// AskUserQuestion - SDK 主动向用户提问
// 通过流式输入模式的 AsyncGenerator yield 响应
async *messageGenerator() {
  // ... 等待 SDK 的 ask_user 消息
  yield {
    type: "user" as const,
    message: { role: "user" as const, content: userAnswer }
  };
}
```

### 会话恢复
```typescript
// Source: https://platform.claude.com/docs/en/agent-sdk/sessions

// 获取 session ID
for await (const msg of query({ prompt: "..." })) {
  if (msg.type === "system" && msg.subtype === "init") {
    const sessionId = msg.session_id; // 保存此 ID
  }
}

// 恢复会话
const resumed = query({
  prompt: "继续之前的工作",
  options: { resume: sessionId }
});
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `@anthropic-ai/claude-code` 包名 | `@anthropic-ai/claude-agent-sdk` | 2025-2026 | 包名迁移，API 基本一致，需使用新包名 |
| CLI stdout 解析 (`--output-format stream-json`) | SDK `query()` API | 2025+ | SDK 提供结构化消息、权限回调、会话管理，远优于 CLI 解析 |
| 单消息模式 (Single Message Input) | 流式输入模式 (Streaming Input) | SDK 推荐 | 流式模式支持多轮对话、中断、图片上传、hooks |
| node-pty 终端模拟 | SDK 直接调用 | SDK 发布后 | 不再需要模拟终端，SDK 提供干净的程序化接口 |
| Go `mattn/go-sqlite3` (CGO) | `modernc.org/sqlite` (纯 Go) | 2023+ | 纯 Go 实现，跨平台编译无需 CGO |
| `log` 标准库 | `log/slog` 结构化日志 | Go 1.21 (2023) | 标准库原生支持结构化日志 |

**Deprecated/outdated:**
- `@anthropic-ai/claude-code`: 旧包名，已迁移到 `@anthropic-ai/claude-agent-sdk`
- CLI `--output-format stream-json` 直接解析: 仍可用但不推荐，SDK 提供更好的抽象
- `claude-code-webui` 的 CLI 调用方式: 该项目已迁移到使用 SDK

## Open Questions

1. **HAPI 项目无法找到**
   - What we know: 用户提到 HAPI 作为架构参考（CLI + Server + Web），但搜索未找到对应的开源项目
   - What's unclear: HAPI 的具体实现方式、技术栈、与 Claude Code 的交互方式
   - Recommendation: 如果用户有 HAPI 的具体链接，可以补充研究。当前研究已覆盖 claude-code-webui 和 Happy 两个参考项目，足以指导实现

2. **SDK V2 Preview API 稳定性**
   - What we know: SDK 有 V2 preview 接口（send/receive 模式），提供更灵活的多轮对话控制
   - What's unclear: V2 API 是否已稳定，是否适合生产使用
   - Recommendation: Phase 1 使用稳定的 V1 流式输入模式（AsyncGenerator），V2 作为后续优化选项

3. **Windows Job Object 与 `exec.Cmd` 集成细节**
   - What we know: 需要 `CREATE_SUSPENDED` + `AssignProcessToJobObject` + `ResumeThread` 的流程
   - What's unclear: Go 的 `exec.Cmd` 是否直接支持 `CREATE_SUSPENDED`，可能需要使用 `windows.CreateProcess` 底层 API
   - Recommendation: 实现时需要验证，可能需要 Windows 特定的进程启动代码

4. **SDK canUseTool 回调的精确签名**
   - What we know: 回调接收 toolName 和 toolInput，返回 boolean
   - What's unclear: 是否有更多参数（如 tool description），返回值是否支持更复杂的响应（如修改 input）
   - Recommendation: 实现时查看 SDK TypeScript 类型定义确认

5. **bridge 进程内存占用基线**
   - What we know: Node.js 进程基线约 30-50MB，SDK 加载后可能更多
   - What's unclear: 长时间运行、大量消息后的内存增长情况
   - Recommendation: Phase 1 实现后进行基准测试，必要时设置内存上限告警

## Sources

### Primary (HIGH confidence)
- [Claude Agent SDK - Overview](https://platform.claude.com/docs/en/agent-sdk/overview) - SDK 架构、核心概念
- [Claude Agent SDK - TypeScript](https://platform.claude.com/docs/en/agent-sdk/typescript) - 完整 TypeScript API 参考
- [Claude Agent SDK - Sessions](https://platform.claude.com/docs/en/agent-sdk/sessions) - 会话管理、resume、fork
- [Claude Agent SDK - Streaming Input](https://platform.claude.com/docs/en/agent-sdk/streaming-vs-single-mode) - 流式 vs 单消息模式
- [Claude Agent SDK - Permissions](https://platform.claude.com/docs/en/agent-sdk/permissions) - 权限模式、canUseTool
- [Claude Agent SDK - User Input](https://platform.claude.com/docs/en/agent-sdk/user-input) - 权限审批、AskUserQuestion
- [Go embed package](https://pkg.go.dev/embed) - 文件嵌入 API
- [Go syscall.SysProcAttr](https://pkg.go.dev/syscall#SysProcAttr) - Unix 进程组管理

### Secondary (MEDIUM confidence)
- [claude-code-webui (sugyan)](https://github.com/sugyan/claude-code-webui) - 参考项目，使用 SDK 直接调用
- [claude-code-web (vultuk)](https://github.com/vultuk/claude-code-web) - 参考项目，使用 node-pty
- [Happy (slopus)](https://github.com/slopus/happy) - 参考项目，CLI wrapper 方案
- [GoReleaser Quick Start](https://goreleaser.com/quick-start/) - 跨平台构建配置

### Tertiary (LOW confidence)
- Go Windows Job Object 实现细节 — 基于 training data，需实现时验证
- `modernc.org/sqlite` 性能特征 — 基于 training data，需基准测试验证
- bridge 进程内存基线 — 估算值，需实际测量

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - SDK API 来自官方文档，Go 库为成熟生态
- Architecture: HIGH - SDK Bridge 模式有 claude-code-webui 作为验证，JSON Lines 是成熟协议
- Pitfalls: MEDIUM - 部分基于 training data 和工程经验，需实现时验证
- Claude's Discretion: MEDIUM - 建议基于工程判断和参考项目分析

**Research date:** 2026-02-11
**Valid until:** 2026-03-11 (SDK API 可能更新，建议实现前确认最新文档)
