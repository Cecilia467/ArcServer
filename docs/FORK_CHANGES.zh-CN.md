# ArcServer 本地改动说明

ArcServer 是 [ScaxeTeam/SCAXE-GO-CE](https://github.com/ScaxeTeam/SCAXE-GO-CE)（以下简称“上游”）
的非官方分支。本文档记录本分支相对上游的全部改动，便于审阅、复现与 AGPL-3.0 合规核查。

| 项目 | 值 |
| --- | --- |
| 上游仓库 | https://github.com/ScaxeTeam/SCAXE-GO-CE |
| 上游基线提交 | `cf9bb7a4c9432ca8be87e1a680de208e0c9ebcf3` |
| 程序版本 | Scaxe Go v0.3.9 "rain+"（MCPE 0.14.3，Protocol 70） |
| 许可证 | AGPL-3.0（保留上游 `LICENSE` 与相关声明） |

> 本分支未经 SCAXE Team 维护、测试、审计或背书，详见 `docs/UNOFFICIAL_REDISTRIBUTIONS.md`。

## 改动摘要

| 文件 | 改动 |
| --- | --- |
| `pkg/permission/whitelist.go` | 新增：白名单持久化管理器（`whitelist.json`） |
| `pkg/server/server_whitelist.go` | 新增：白名单开关/增删/重载、踢出未授权在线玩家 |
| `pkg/server/server.go` | 登录时校验白名单；难度读取配置；初始化白名单与登录模块；修复入站 `0x92` 批包解压/分发 |
| `pkg/server/server_interface.go` | `SetDifficulty` 同步在线玩家并持久化；新增 `SaveConfig` 等接口 |
| `pkg/command/defaults/whitelist.go` | 白名单命令真实实现（上游为空壳） |
| `pkg/command/defaults/types.go` | `ServerInterface` 增加白名单与登录相关接口 |
| `pkg/command/defaults/resetpassword.go` | 新增：管理员重置密码命令 |
| `cmd/server/main.go` | 向 Server 传递配置文件路径，用于运行期保存 |
| `pkg/config/config.go` | 新增 `auth-enabled` 配置项 |
| `pkg/auth/store.go` | 新增：账号存储（`accounts.json`）与 PBKDF2-HMAC-SHA256 哈希 |
| `pkg/auth/flow.go` | 新增：注册/确认/登录状态机、错误次数与提示 |
| `pkg/auth/*_test.go` | 新增：哈希向量、存储与登录流程单元测试 |
| `pkg/server/server_auth.go` | 新增：登录会话接入、冻结/回拉、输入处理、超时踢出、`resetpassword` 实现 |
| `pkg/server/batch_test.go` | 新增：`0x92` 批包解码与内部分发单元测试 |
| `README.md` / `docs/FORK_CHANGES.zh-CN.md` / `server.properties.example` | 新增/更新的文档与示例配置 |

## 详细说明

### 难度

- 难度从 `server.properties` 的 `difficulty` 读取（上游在登录包与玩家对象中硬编码为 `1`）。
- 控制台执行 `difficulty hard`（或 `difficulty 3`）可实时切换、立即同步在线玩家，并写回
  `server.properties`，重启后保持。

### 白名单

- `white-list=true` 时，登录阶段按 `whitelist.json` 校验，不在名单内的玩家被拒绝；已在线但
  不在名单内的玩家会被踢出。
- 名单为空等于“所有人禁止进入”，请先添加玩家再开启白名单。
- 管理命令（控制台或 OP）：

```
whitelist add <玩家名>      # 添加并立即写入 whitelist.json
whitelist remove <玩家名>   # 移除
whitelist list              # 查看名单
whitelist on / off          # 开启/关闭，并写回 server.properties
whitelist reload            # 重新加载 whitelist.json
```

- 上游的白名单命令只打印提示、`white-list` 配置也未参与登录校验；本分支补齐了持久化、
  登录拦截与开关持久化。匹配按用户名（大小写不敏感），`cid` 字段保留但暂不参与校验。

### 登录验证（防冒名）

MCPE 0.14 客户端只有可自定义的玩家名（无 Xbox 认证），任何人都能用别人的 ID 进服。
本分支新增可选的密码登录模块（`auth-enabled`，默认开启）：

- **首次进入某 ID**：冻结移动与交互，聊天栏提示设置密码（6–32 位），输入后要求再次确认；
  两次一致即写入 `accounts.json` 并解冻。
- **再次进入**：提示输入密码，验证通过前同样无法移动和交互；连续 5 次错误断开连接，
  120 秒未完成验证会被踢出。
- **冻结方式**：未验证时客户端移动包会被服务器丢弃并回拉位置；方块破坏/放置、物品使用/丢弃、
  背包操作、攻击/动画等交互包全部拦截，聊天输入只用于密码而不广播。
- **密码存储**：`accounts.json`，PBKDF2-HMAC-SHA256（16 字节随机盐、120000 次迭代、
  32 字节密钥），不保存明文。
- **开关**：`auth-enabled=true/false`；关闭后为上游的无密码模式。
- **忘记密码**：控制台/OP 执行 `resetpassword <玩家名>` 删除该账号记录，该玩家下次进入会
  重新设置密码（若在线，会立即重新进入验证流程）。
- 关服状态下也可直接删除 `accounts.json` 中对应条目（文件为 JSON，键名小写）。

> 该功能以核心模块实现，而非 Lua 插件：上游插件系统的 `events.listen` 并未接到核心事件总线
> （`PluginManager.CallEvent` 无调用点），且 Lua 状态无法在多线程事件中安全共享；登录/冻结属于
> 安全敏感路径，放在核心更可靠。

### 批包（0x92）修复

MCPE 客户端会把大部分游戏包（登录、聊天、移动等）封装在压缩的 `0x92 BatchPacket` 中。
上游对入站批包直接丢弃，导致客户端登录后的操作无效；本分支新增解压与逐包分发
（`pkg/server/batch_test.go` 覆盖）。

## 构建与运行

- 依赖：Go 1.22+（例如 `go build -trimpath -o scaxe-server.exe ./cmd/server`，等价于
  `Compile-Windows.cmd` / `Compile-Linux.sh`）。
- 质量检查：`go vet ./...`、`go test ./pkg/auth/... ./pkg/server/...`。
- 启动：`./scaxe-server`（缺省读取 `server.properties`，缺失时按默认值生成）；可选参数
  `--config <路径> --debug --no-color`。
- 停服：控制台输入 `stop` 或 `Ctrl+C`，均会触发正常保存/关闭流程。

### 首次启动自动生成的内容

| 文件/目录 | 说明 |
| --- | --- |
| `eula.txt` | AGPL-3.0 接受记录（首次启动需确认） |
| `server.properties` | 服务器配置（缺失时按默认值生成，启动时规范化重写） |
| `worlds/<level-name>/` | Anvil 格式世界存档 |
| `plugins/` | Lua 插件目录 |
| `logs/` | 运行日志（按启动时间命名） |
| `ops.json` | OP 列表 |
| `whitelist.json` | 白名单列表 |
| `accounts.json` | 登录密码账号库（启用 `auth-enabled` 时生成） |

> **EULA 说明**：服务端要求先接受 AGPL-3.0 才能启动。若你不同意该许可证条款，请删除
> `eula.txt` 并停止使用。

## 客户端连接

- 客户端版本：MCPE 0.14.x（0.14.3 最佳）；登录校验接受 protocol 34–84。
- 本机测试填 `127.0.0.1:<端口>`；同一局域网填服务器内网 IP；跨机访问需在防火墙放行
  对应 **UDP** 端口（默认 19132）。
- 服务端默认 `online-mode=false`，无需 Xbox 登录；`online-mode=true` 所需的 Xbox Live
  认证未实现，请保持 `false`。

## 已知限制（上游实现，未改动）

1. **Pong 广告版本与程序版本不一致**：`pkg/server/server.go` 中 Pong 字符串硬编码为
   `60 / 0.14.2`，而 README 与 `internal/version` 声明 `70 / 0.14.3`。这不影响 0.14 客户端
   加入游戏。
2. **`level-seed` 实际未生效**：世界种子在 `pkg/level/level.go` 硬编码为 `12345`（`/seed`
   返回该值），配置项虽被读取保存但未接入生成器。
3. **仅离线模式**：`online-mode=true` 所需的 Xbox Live 认证未实现，请保持 `false`。
4. **白名单按用户名（大小写不敏感）匹配**：`whitelist.json` 中的 `cid` 字段保留但当前不参与校验。

## 常用控制台命令

`stop`、`list`、`status`、`version`、`tps`、`ping`、`say <消息>`、`op <玩家>`、
`gamemode <0-2> [玩家]`、`difficulty <0-3>`、`tp <目标>`、`give <玩家> <物品ID> [数量]`、
`time set <day|night|数值>`、`weather <clear|rain|thunder>`、`save`、`plugins`、
`luaplugin reload`、`resetpassword <玩家>`、`whitelist <add|remove|list|on|off|reload>`。

## 测试

- `go test ./pkg/auth/...`：PBKDF2 标准向量、注册/验证/持久化/删除、首次注册两次确认、
  确认不一致回退、二次登录、错误 5 次锁定。
- `go test ./pkg/server/...`：`0x92` 压缩批包可被解压并分发内部聊天包。

## Lua 插件

```
plugins/
  myplugin/
    plugin.yml   # 插件元数据（名称、版本、入口等）
    main.lua     # 入口脚本
```

插件管理命令：`/plugins`、`/luaplugin reload`。事件监听与命令注册 API 见 README 的
Lua Plugin System 章节。
