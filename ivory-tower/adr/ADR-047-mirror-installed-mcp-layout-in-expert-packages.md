# Architecture Decision Record

- Status：Accepted
- Date：2026-11-19
- Decision Makers：liangjunzhao
- Related ADR：[ADR-046](ADR-046-allow-expert-to-carry-exclusive-sub-resources.md)（本文取代其 MCP 子资源形态的部分）

## Context

[ADR-046](ADR-046-allow-expert-to-carry-exclusive-sub-resources.md) 让 Expert 可以携带只属于自己的
Skill、Plugin 与 MCP，但把 MCP 子资源定成 `mcp/<name>.json`——**提交格式**的完整 MCP 资源
（`schema_version: 2` + `name`/`version`/`description` + `definition` 包裹）。

这与 Runtime 的**落盘形态**不是同一份文档。Bibit Runtime 安装一个 MCP 后，实际结构是：

```text
<data_dir>/mcps/mcp.<name>/mcp.json
{
  "display_name": "nws",
  "transport": "streamable-http",
  "timeout_seconds": 30.0,
  "startup_timeout_seconds": 120.0,
  "url": "https://nws.caseyjhand.com/mcp"
}
```

差异有四处，且每一处都能独立导致失败：目录名带 `mcp.` 前缀并直接充当 capability id；文件叫
`mcp.json` 而不是 `<name>.json`；内容没有身份/展示字段与 `definition` 包裹；传输名用
`streamable-http` 而不是提交侧的 `http`。

后果是三个场景各自漂移：APM 只产出 `mcp/<name>.json`；`using-apm` 只能照抄 APM 的形态；而设备上
真正落盘、Runtime 真正读取的是 `mcps/mcp.<name>/mcp.json`。作者想「把已安装的 MCP 目录原样放进
Expert」做不到；Runtime 也不得不为 APM 的提交格式保留一条兼容分支（`_apm_definition` 解包
`definition`），两套形态互相牵制。

## Decision

**Expert 的 MCP 子资源改为与 Runtime 落盘结构完全同构的 `mcps/mcp.<name>/mcp.json`。**

```text
<agent-root>/
├── agent.yaml
├── skills/<skill-name>/
├── plugins/<plugin-name>/
├── mcps/
│   └── mcp.<name>/          # 目录名即 Runtime capability id
│       └── mcp.json         # 安装态配置
└── mcp/<name>.json          # 已弃用，仅为已发布资源保留
```

- **目录名承载 capability id。** `mcp.` 前缀 + 小写字母/数字/连字符，与
  `bianbu_agent.mcp.managed.managed_mcp_id` 的产物一致。这是子资源里唯一「目录名参与身份」的
  类型；Skill/Plugin 仍按内容取身份。
- **文件内容是安装态契约，不是提交格式。** `display_name`、`transport`（`stdio` /
  `streamable-http` / `sse`）、`timeout_seconds`、`startup_timeout_seconds`，加 `url`
  （可选 `headers`）或 `command`（可选 `args`/`env`）；没有 `definition` 包裹；
  `schema_version` 省略或为 1。APM 侧新增 `domain.DecodeInstalledMCPConfigJSON` 做闭集校验，
  与服务端 `bianbu_agent.mcp.config` 同规则。
- **`agent.mcps` 允许两种写法。** 注册名（`nws`）或安装 id（`mcp.nws`），Runtime 的
  `resolve_mcp_selectors` 两者都能解析。APM 仍不校验该字段与目录的一一对应（ADR-046 的
  Known Limitation 不变）。
- **旧形态保留。** `mcp/<name>.json` 继续接受，只为让已发布资源（如 nws-agent v1.0.5）仍可
  安装；新资源不应使用它。同一个 MCP 不得同时以两种形态出现，否则整份资源校验失败。
- **三个场景对齐。** APM 校验器、`using-apm` 文档、设备上实际落盘结构使用同一套路径与字段，
  作者可以把 `<data_dir>/mcps/mcp.<name>/` 原样拷进 Expert 资源根。

## Consequences

- 正面影响：Expert 内的 MCP 与设备上的 MCP 不再是两份文档，消除了「照文档写出来的资源装不上」
  和「从设备上拷出来的配置提交不了」这两类来回转换。
- 正面影响：Runtime 可以只按安装态契约读取 APM 产出的 MCP 子资源，`_apm_definition` 兼容分支
  只服务于历史资源，不再需要覆盖新提交。
- 负面/代价：同一份 MCP 在「独立 MCP 资源」与「Expert 子资源」下仍是两种文档——前者是提交格式
  （需要 `schema_version: 2` 与展示字段以进入目录），后者是安装态。这是两侧职责不同导致的，
  不是二次漂移：提交格式面向 catalog，安装态面向 Runtime。
- 负面/代价：`mcps/` 与 `mcp/` 长期并存，路径校验与唯一性判断都要同时考虑两种形态；直到没有
  已发布资源依赖 `mcp/` 后才能删除。
- 后续动作：`docs/power-template/agent.md`、`docs/Changelog.md`、`using-apm` 同步；补
  `internal/agentartifact` 与 `internal/domain` 的测试覆盖两种形态与重复检测。
