# ArcServer

更好的基于 Go 的 Minecraft:PE 服务端

## 生成式人工智能使用披露

该项目本质是 AI Slop，我不建议你化身肉编器直接阅读项目代码，以免你不小心吃到屎。

区别于某些装货，我们负责任地披露项目的主要代码使用以下模型生成：

- DeepSeek-v4.1-Flash-1017

你可以自行携带你的 Agent 加入这个大模型竞技场，但如果你使用纯 AI 发布Issue 和 Pull Request ，那我会[*说了一些关于家人的文明用语]

## 上游说明

本项目是 [SCAXE-GO](https://github.com/ScaxeTeam/SCAXE-GO-CE) 的非官方分支：保留上游的世界生成引擎、协议层与 Lua 插件系统，并在其之上补了一组“能真正开服”的运营向修复——可用的白名单、防冒名的密码登录、真正读取配置的难度，以及入站批包处理。

| 项目 | 值 |
| --- | --- |
| 上游仓库 | [ScaxeTeam/SCAXE-GO-CE](https://github.com/ScaxeTeam/SCAXE-GO-CE) |
| 上游基线提交 | `cf9bb7a4c9432ca8be87e1a680de208e0c9ebcf3` |
| 程序版本 | Scaxe Go v0.3.9 "rain+"（MCPE 0.14.3，Protocol 70） |
| 许可证 | GNU AGPL-3.0 |

> **非官方分支**：ArcServer 未经 SCAXE Team 维护、测试、审计、背书或分发，详见 [非官方再分发声明](docs/UNOFFICIAL_REDISTRIBUTIONS.md)。

### AGPL-3.0 合规

SCAXE-GO 以 GNU AGPL-3.0 授权，本分支同样如此：

- 上游 [`LICENSE`](LICENSE) 原样保留。
- 本分支的**完整对应源码**全部公开在本仓库，不以仅二进制形式分发。
- 相对上游的每一处本地改动都记录在 [`docs/FORK_CHANGES.zh-CN.md`](docs/FORK_CHANGES.zh-CN.md)。
- 如果你把修改版作为网络服务运行，AGPL-3.0 第 13 条要求你向该服务的用户提供**你这一版**的对应源码。

## 本分支改动

| 方面 | 上游行为 | ArcServer |
| --- | --- | --- |
| 白名单 | `/whitelist` 只打印提示，`white-list` 从未参与登录校验 | `whitelist.json` 持久化、登录拦截、踢出未授权在线玩家、`/whitelist add/remove/list/on/off/reload` |
| 玩家身份 | 离线模式下任何人都能冒用他人 ID | 可选密码登录（`auth-enabled=true`），PBKDF2-HMAC-SHA256 加盐哈希，5 次错误锁定，120 秒验证超时，`/resetpassword` |
| 难度 | 登录包与玩家对象硬编码为 `1`（简单） | 读取 `server.properties`；`/difficulty` 立即持久化并同步在线玩家 |
| 入站数据包 | 只处理裸包，客户端 `0x92 BatchPacket` 被直接丢弃 | 解压批包并逐包分发，聊天、移动、登录恢复正常 |
| 配置 | 仅在启动时加载一次 | 保留配置路径，运行期命令可写回 `server.properties` |

同时为新密码存储/登录流程和入站批包解码补充了单元测试：`go test ./pkg/auth/... ./pkg/server/...`。

## 特性

- **高精度世界生成** — 基于 Overworld 核心算法逻辑，地形一致率 93.77%
- **位级 GenLayer 精度** — 生物群系系统达到 99.9% 位级一致
- **1:1 方块属性** — 182 个已注册方块，属性与参考核心完全一致
- **高性能并发** — Go goroutine 驱动的线程安全区块生成
- **完整协议实现** — 完整支持 MCPE 0.14.3（Protocol 70）
- **Lua 插件系统** — 支持 Lua 脚本与热重载的插件架构
- **EULA 接受流程** — 首次启动展示并确认 AGPL-3.0 许可

## 快速开始

### 环境要求

- Windows / Linux
- Go 1.22 或更高版本（仅构建时需要）

### 构建

```bash
# Windows (cmd)
go build -trimpath -o scaxe-server.exe ./cmd/server

# Linux / macOS
go build -trimpath -o scaxe-server ./cmd/server
```

也可以直接使用 `Compile-Windows.cmd` / `Compile-Linux.sh`；Windows 下构建出二进制后可用 `Start-Server.cmd` 启动。

### 运行

```bash
./scaxe-server            # 读取 ./server.properties（不存在时按默认值生成）
./scaxe-server --config path/to/server.properties --debug --no-color
```

在控制台输入 `stop` 或按 `Ctrl+C` 可正常保存并停服。

### 命令行参数

```
--version           显示版本信息后退出
--help              显示帮助信息后退出
--config PATH       server.properties 路径（默认 server.properties）
--debug             开启调试日志（输出数据包细节）
--no-color          关闭彩色输出
```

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

## 配置

`server.properties` 会在首次启动时自动生成，完整键位见 [`server.properties.example`](server.properties.example)，常用项如下：

```properties
server-name=ArcServer
server-port=19132
server-ip=0.0.0.0
max-players=20
motd=A MCPE 0.14.3 server
gamemode=0
difficulty=1
level-name=world
level-seed=
level-type=gorigional
online-mode=false
white-list=false
auth-enabled=true
view-distance=8
pvp=true
```

说明：

- 配置在每次启动时按规范格式重写，未识别的自定义键不会被保留。
- `online-mode` 必须保持 `false`——上游未实现 Xbox Live 认证。
- `difficulty` 在本分支中真正生效（上游硬编码为 `1`）。
- `white-list` 与 `auth-enabled` 由本分支实现，见下文。

## 白名单

当 `white-list=true` 时：

- 玩家登录时按 `whitelist.json` 校验，不在名单内的玩家会被拒绝。
- 已在线的玩家若不在名单内会被踢出。
- 名单按用户名匹配（大小写不敏感），`cid` 字段保留但当前不参与校验。
- 名单为空等于**所有人禁止进入**，请先添加玩家再开启。

管理命令（控制台或 OP）：

```
whitelist add <玩家名>      # 添加并立即写入 whitelist.json
whitelist remove <玩家名>   # 移除
whitelist list              # 查看名单
whitelist on / off          # 开启/关闭，并写回 server.properties
whitelist reload            # 重新加载 whitelist.json
```

## 登录验证（防冒名）

MCPE 0.14 客户端只有可自定义的玩家名（无 Xbox 认证），任何人都能用别人的 ID 进服。本分支新增可选的密码登录模块（`auth-enabled=true`，默认开启）：

- **首次进入某 ID**：冻结移动与交互，聊天栏提示设置密码（6–32 位），输入后要求再次确认；两次一致即写入 `accounts.json` 并解冻。
- **再次进入**：提示输入密码，验证通过前同样无法移动和交互；连续 5 次错误断开连接，120 秒未完成验证会被踢出。
- **冻结方式**：未验证时客户端移动包会被服务器丢弃并回拉位置；方块破坏/放置、物品使用/丢弃、背包操作、攻击/动画等交互包全部拦截，聊天输入只用于输入密码而不广播。
- **密码存储**：`accounts.json`，PBKDF2-HMAC-SHA256（16 字节随机盐、120000 次迭代、32 字节密钥），不保存明文。
- **开关**：`auth-enabled=true/false`；关闭后回到上游的无密码模式。
- **忘记密码**：控制台/OP 执行 `resetpassword <玩家名>` 删除该账号记录，该玩家下次进入会重新设置密码（若在线，会立即重新进入验证流程）。关服状态下也可直接删除 `accounts.json` 中对应条目（JSON，键名小写）。

> 该功能以核心模块实现，而非 Lua 插件：上游插件系统的 `events.listen` 并未接到核心事件总线，且 Lua 状态无法在多线程事件中安全共享；登录/冻结属于安全敏感路径，放在核心更可靠。

## 常用命令

45+ 条管理与玩家命令，常用分类如下：

| 分类 | 命令 |
| --- | --- |
| **玩家管理** | `/ban`、`/ban-ip`、`/kick`、`/op`、`/deop`、`/whitelist`、`/pardon`、`/resetpassword` |
| **游戏模式** | `/gamemode`、`/defaultgamemode`、`/difficulty` |
| **传送与位置** | `/tp`、`/spawnpoint`、`/setworldspawn` |
| **物品与效果** | `/give`、`/enchant`、`/effect`、`/xp` |
| **世界编辑** | `/setblock`、`/fill`、`/world_edit` |
| **服务器管理** | `/stop`、`/save`、`/time`、`/weather`、`/seed` |
| **信息查询** | `/help`、`/list`、`/status`、`/version`、`/tps`、`/ping` |
| **交流** | `/say`、`/tell`、`/me` |
| **其他** | `/kill`、`/summon`、`/particle`、`/biome_find`、`/mw` |

## Lua 插件系统

内置 Lua 脚本引擎，支持 YAML 描述的插件：

```
plugins/
  myplugin/
    plugin.yml   # 插件元数据（名称、版本、入口等）
    main.lua     # 入口脚本
```

- 事件监听 API：`events.listen`
- 命令注册 API：`commands.register`
- 提供 Player、Server、Level、Logger、Scheduler 等 API
- 管理命令：`/plugins`、`/luaplugin reload`

## 技术细节

### 世界生成准确度

以种子 `114514` 验证 1280 个区块（约 3380 万方块）：

| 指标 | 结果 | 说明 |
| --- | --- | --- |
| 方块 ID 差异 | 7.03% | 主要为浮点漂移 |
| 生物群系差异 | 0.12% | 接近位级精度 |
| 结构位置 | 100% | 完全一致 |

### 方块属性一致性

自动化校验结果：182 / 182 个方块通过，每个方块 14 项属性，失败 0。

14 项属性：名称、硬度、爆炸抗性、亮度、透光率、固体、透明、可替换、工具类型、易燃概率、燃烧概率、是否扩散天空光、燃料时长、是否可流动。

### 已解决的关键问题

- 矿石 RNG 消耗（NextDouble 改为 NextFloat）
- 地表深度坐标缩放（16 倍修正）
- 区块种子对齐（魔术常量）
- 峡谷数学函数（65536 项 SinTable）
- 装饰生成种子修正（动态乘数）
- BFS 光照传播引擎
- 生物群系颜色 alpha 通道

### 128 高度压缩策略

针对 MCPE 0.14 的 128 格高度限制：

| 参数 | 原版（256 高） | 压缩后（128 高） |
| --- | --- | --- |
| Y 方向噪声段数 | 33 | 17 |
| StretchY | 12.0 | 24.0 |
| 基础高度 | base + noise | (base + noise) / 2 |

### 并发安全

- 区块生成完全无状态
- 噪声在本地缓冲区生成
- 随机数实例线程安全

## 已知限制（继承自上游）

1. **Pong 广告版本与实际版本不一致**：`pkg/server/server.go` 中 Pong 字符串硬编码为 `60 / 0.14.2`，而 `internal/version` 声明 `70 / 0.14.3`。不影响 0.14 客户端加入游戏。
2. **`level-seed` 未接入生成器**：世界种子在 `pkg/level/level.go` 中硬编码为 `12345`（`/seed` 返回该值），配置项虽被读取保存但未生效。
3. **仅支持离线模式**：`online-mode=true` 所需的 Xbox Live 认证未实现。
4. **白名单 `cid` 字段**：`whitelist.json` 中的 `cid` 字段保留但当前不参与校验。

完整的本地改动清单与复现说明见 [`docs/FORK_CHANGES.zh-CN.md`](docs/FORK_CHANGES.zh-CN.md)。

## 许可

本项目以 **GNU Affero General Public License v3.0（AGPL-3.0）** 授权，见 [`LICENSE`](LICENSE)。它是 SCAXE-GO 的分支，上游版权归 SCAXE Team 及贡献者所有，上游许可证与声明均已保留。

## 非官方再分发声明

SCAXE-GO 是 SCAXE Team 的官方项目。部分第三方项目可能声称基于较旧的 SCAXE / ScaxePHP / Genisys 相关代码，但除非 SCAXE Team 明确列出，它们均不受 SCAXE Team 维护、测试、审计、背书或分发。

请谨慎对待第三方再分发版本，尤其是仅以 `src.zip`、`bin(Windows).zip`、`bin(Linux).7z` 等归档形式提供源码或二进制的情况。以归档形式分发本身不必然违反许可证，但会降低可审计性，使源码历史、源码与二进制的对应关系以及 GPL/LGPL/AGPL 合规性更难核验。

详情见 [非官方再分发声明](docs/UNOFFICIAL_REDISTRIBUTIONS.md)。
