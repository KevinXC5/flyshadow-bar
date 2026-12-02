# FlyShadow Bar

基于 [`github.com/egoist/mygo`](https://github.com/egoist/mygo)（纯 Go、零 CGO、Native GPU UI）打造的轻量跨平台 FlyShadow 替代客户端与内置 CLI，直接调用官方底层 Rust 原生核心库，彻底告别官方 JVM / Compose 客户端的高内存占用与沉重体积。

## 界面预览

所有界面均支持**浅色 / 深色 / 跟随系统**外观自适应，并内置**拟物（默认）**与**简约（经典扁平）**双界面风格，可在设置页一键实时切换。

<div align="center">

<img src="docs/screenshots/nodes-showcase.png" alt="主界面 · 拟物风格浅色与深色对比" width="840" />
<br />
<sub><b>主界面 · 节点列表（浅色 / 深色）</b> — 轻拟物工业质感、双联示波速率与 12 格 LED 流量仪表、四联机械快捷开关、TCP/UDP 双协议延迟对比</sub>

<br /><br />

<img src="docs/screenshots/rules-showcase.png" alt="自定义分流规则管理 · 浅色与深色对比" width="840" />
<br />
<sub><b>自定义规则管理（浅色 / 深色）</b> — 快速添加 13 种匹配规则、分组启停、双向云端同步与热生效（不中断隧道）</sub>

<br /><br />

<img src="docs/screenshots/conns-showcase.png" alt="实时连接监控与按进程流量排行" width="840" />
<br />
<sub><b>实时连接监控 & 按进程流量排行（浅色 / 深色）</b> — 真实进程识别、一键加直连/代理或断开连接、按进程汇总代理/直连流量占比与速率</sub>

<br /><br />

<img src="docs/screenshots/settings-showcase.png" alt="系统设置与可视化双风格切换卡片" width="840" />
<br />
<sub><b>系统设置与可视化风格切换（浅色 / 深色）</b> — 代理端口、macOS 按网卡排除系统代理、网络分流与「拟物 / 简约」微缩预览双卡片</sub>

<br /><br />

<img src="docs/screenshots/classic-style-showcase.png" alt="经典扁平简约风格 · 浅色与深色对比" width="840" />
<br />
<sub><b>经典「简约」风格（浅色 / 深色）</b> — 完整保留清爽扁平视觉语言，点击设置页预览卡片即可在主窗口与抓包窗口实时切换</sub>

<br /><br />

<img src="docs/screenshots/modals-showcase.png" alt="订阅密码配置弹窗与生效分流规则浏览器" width="840" />
<br />
<sub><b>订阅密码配置 & 生效分流规则浏览器（浅色 / 深色）</b> — 零配置云端校验同步订阅与规则，支持全量检索与按来源/动作/类型筛选生效规则</sub>

<br /><br />

<img src="docs/screenshots/capture-showcase.png" alt="独立宽屏抓包分析主窗口 · 浅色 HTTP 响应与深色 UDP/DNS 解析" width="840" />
<br />
<sub><b>独立宽屏抓包分析窗口（上：浅色 HTTPS 解密响应体 / 下：深色 UDP & DNS 解析与 Hex 预览）</b> — 请求筛选、可折叠 Headers、等宽 JSON 预览与一键复制 cURL</sub>

<br /><br />

<img src="docs/screenshots/capture-modals-showcase.png" alt="白名单 HTTPS 解密自签 CA 引导与 TUN 全机抓包安全确认" width="840" />
<br />
<sub><b>白名单 HTTPS 证书引导 & TUN 全机抓包安全确认（浅色 / 深色）</b> — 本机专属自签 CA 一键安装信任与全机流量接管二次确认</sub>

</div>

## 资源占用对比（vs 原版 FlyShadow）

原版桌面客户端基于 JVM + Compose Desktop + Skiko，仅后台常驻就会消耗数百 MB 物理内存。**FlyShadow Bar** 采用纯 Go 单进程架构与 `mygo` 原生 GPU 渲染（macOS Metal / Windows Direct3D 11），无 JVM、无 Electron、无 WebView 子进程，在 macOS（Apple Silicon）同机加载同一份订阅配置（9,300+ 分流规则与 CN GeoIP）实测对比如下：

| 对比维度 | 原版 FlyShadow（JVM / Compose） | FlyShadow Bar（纯 Go / MyGo） | 优化幅度 |
| --- | --- | --- | --- |
| **常驻物理内存（Footprint）** | ~619 MB | **~58 MB** | **直降 ~90%（节省 560+ MB）** |
| **应用安装体积（macOS `.app`）** | ~234 MB | **~14 MB** | **缩小 ~94%** |
| **分发压缩包体积** | ~90+ MB | **5.0 MB（macOS）/ 5.6 MB（Windows）** | **极致轻量** |
| **运行时依赖** | 内置整套 JRE + Skiko | **零运行时依赖（单二进制）** | **冷启动即开用** |
| **连接监控后台开销** | 常驻刷新 | **仅打开「连接」页按需轮询** | **常驻空闲 0% CPU** |

> 注：内存数据取自 macOS 实机 `top` 的进程物理内存（`MEM`），实际数值会随系统版本与连接数略有波动。

## 核心特性

- **双风格原生 GPU 界面与外观自适应**：默认采用锤子 OS 灵感**轻拟物工业设计**（暖象牙/炭黑压纹底板、硬件感圆形通断电徽章、统一蓝灯立体拨动开关与实体按键），同时完整保留**经典扁平简约风格**；在「设置 → 界面与偏好」通过**可视化微缩预览双卡片**一键实时切换，主窗口与独立抓包窗口同步生效，并支持浅色 / 深色 / 跟随系统外观切换。
- **单进程直连原生核心库**：macOS 通过 `purego`、Windows 通过 `x/sys/windows` 以零 CGO 方式加载官方底层动态库（`libflyshadow_core_lib.dylib` / `flyshadow_core_lib.dll`），自动加载 GeoIP 与全量分流规则。
- **菜单栏与系统托盘原生弹窗**：启动默认静默驻留 macOS 菜单栏（隐藏 Dock 图标，可选等宽字体实时速率显示）与 Windows 系统托盘（隐藏任务栏占位），按需懒创建主窗口；**左键点击图标弹出无红绿灯/无边框按钮的原生圆角面板**（支持 `Esc` 或失焦自动收起、标题栏一键置顶保持悬浮，并自动记忆拖动后的上次关闭位置），**右键弹出快捷菜单**（模式切换、节点子菜单、系统代理、TUN、UDP 加速、原生 UDP、一键测速与安全退出），双端交互一致。
- **双联精密仪表、四联快捷开关与双协议测速**：一体化双联仪表并排集成实时示波上下行折线图与 12 格机械 LED 订阅流量计（流量进度、余量、到期时间、VIP 徽标、一键同步与密码配置），下方提供系统代理 / TUN 模式 / UDP 加速 / 原生 UDP 四联实体开关；支持 UDP 加速的节点同屏展示 **TCP 与 UDP 双协议延迟铭牌**，并支持搜索、收藏、按延迟排序与一键并发测速。
- **独立订阅配置、云端同步与生效规则浏览**：支持零配置启动并在订阅弹窗填写/更换订阅密码（先云端校验成功再安全落盘，失败不覆盖旧凭据），并按 6 小时冷却周期自动静默刷新订阅与流量；自定义规则支持 13 种匹配类型、分组启停与双向云端同步，修改后**立即热生效且不断开隧道**；设置页提供「生效分流规则浏览器」，可全量搜索并按来源、动作与匹配类型筛选全部自定义与订阅内置规则。
- **实时连接监控与按进程流量排行**：对接核心库 `get_tunnel_mapper_info_json` 与 `close_connect`，macOS 下自动批量反查连向本地代理的真实客户端进程，支持按域名/进程搜索、多维排序、一键加为直连/代理规则并断开旧连接；内置**按进程流量排行**视图，实时汇总各应用代理与直连累计流量占比、速率及活跃连接数，点击进程直接跳转筛选其活跃连接。
- **独立宽屏抓包分析与白名单 HTTPS 解密**：在弹窗标题栏、连接页与托盘菜单均可一键打开可缩放的独立宽屏「抓包分析」窗口（一体化自绘标题栏，支持 macOS Dock 与 Windows 任务栏图标联动；关闭抓包时核心库直连监听零开销，开启后由 Go 前置混合代理透明接管并在关闭时自动还原）。支持明文 HTTP 与白名单 HTTPS MITM 查看 `概览`、`Query`、可折叠 `Headers`、自动解压与等宽美化 JSON/Hex `Body` 及一键复制 `cURL`；非白名单 HTTPS 默认加密透传并嗅探 TLS 版本、SNI 与 ALPN；UDP 支持 DNS 问答解析、QUIC Initial 元信息、STUN/NTP 识别与数据报 Hex + ASCII 预览。内建本机专属自签名 Root CA（绝不上传私钥、抓包仅存内存不落盘），提供安全须知说明与 macOS / Windows 一键安装信任和卸载清理。
- **跨平台零 CGO TUN 虚拟网卡模式**：支持在主面板快捷开关、设置页、托盘菜单、CLI（`fsbar tun`）及抓包窗口开关 TUN 模式（同步 `config.json` 的 `tunModelEnable`）。macOS 基于原生 `utun` 与内置提权看门狗（退出或异常崩溃 1 秒内自动回滚路由），Windows 基于零 CGO 动态加载 `wintun.dll`（自动从官方 JAR 提取缓存，非管理员态支持一键 UAC 提权重启）；采用非破坏性分片路由并自动保护局域网与 `100.64.0.0/10` 等远程隧道网段，结合首包 TLS SNI / HTTP `Host` 嗅探与 DNS 反查透明接管全机流量。在抓包窗口开启「抓全部流量 (TUN)」时弹出清晰的权限与安全二次确认，确认后即可自动捕获全机流量。
- **精细化系统代理与安全退出**：支持 macOS / Windows 系统代理一键开关、启动连上后自动开启（同步 `autoSetSysProxyOnStartUp`），macOS 下支持在设置页与 CLI 按网络服务排除指定网卡（如 VPN、Tailscale 等），退出时自动关闭系统代理并安全断开隧道。
- **单二进制内置 CLI（自动链接 PATH）**：无参数运行即启动常驻 GUI；正式安装运行后自动将命令行工具 `fsbar` 链接/注册到系统 `PATH` 目录（macOS 自动软链至 `/usr/local/bin`、`/opt/homebrew/bin` 或 `~/.local/bin`，Windows 安装器与运行时自动生成 `fsbar.cmd` 并写入用户 `PATH`），支持终端与 SSH 远程运维，全部命令支持 `--json` 输出。
- **无损配置写回与独立数据目录**：默认使用独立程序主目录 `~/.flyshadowbar`（Windows 为 `%USERPROFILE%\.flyshadowbar`），不与原版 `~/.FlyShadow` 混写；首次运行或升级时若存在旧配置则自动无损复制迁移，按 `map[string]json.RawMessage` 原子写回 `config.json`，完整保留账号 token、订阅密码等所有原生字段；界面偏好与滚动程序日志独立保存在同一目录下。
- **自动静默增量更新**：基于 MyGo 原生更新器与 Ed25519 签名校验，优先经由本机内置混合代理访问更新源并自动回退系统代理与直连（未开系统代理同样可用）；启动后及每 30 分钟自动检测新版本，后台静默下载增量补丁（`.delta`）并验签安装，就绪后在弹窗顶部一键「立即重启」；同时保留 CLI `fsbar update` 手动检查与下载能力。

## 自动查找规则

启动时会自动初始化程序主目录并定位配置文件、原生核心库与 GeoIP 数据库，所有路径均支持环境变量覆盖。

### 程序主目录与配置文件

FlyShadow Bar 使用独立主目录保存配置、界面偏好、运行态文件、缓存与程序日志：

- **macOS**：`~/.flyshadowbar`
- **Windows**：`%USERPROFILE%\.flyshadowbar`

首次安装或从旧版本在线更新时，若目标目录尚无 `config.json` / `flyshadow-bar.prefs.json` 且本机存在 `~/.FlyShadow/` 旧文件，应用会自动将其无损复制至 `~/.flyshadowbar/`（绝不修改或删除原版目录）。

配置文件按以下优先级查找：

1. 环境变量 `FLYSHADOW_CONFIG_PATH` 指定的完整路径。
2. 环境变量 `FLYSHADOW_BAR_DIR`（兼容 `FLYSHADOW_CONFIG_DIR`）下的 `config.json`。
3. 默认主目录：`~/.flyshadowbar/config.json`（Windows 为 `%USERPROFILE%\.flyshadowbar\config.json`）。

同一主目录下还包含：
- `flyshadow-bar.prefs.json`：客户端自身的界面偏好（外观模式、拟物/简约风格、菜单栏网速、排除网卡、主窗口上次位置等）。
- `flyshadow-bar.run.json`：运行时本地控制发现文件（权限 `0600`，退出自动清理）。
- `logs/flyshadow-bar.log`：自动滚动程序日志（单文件上限 5 MiB，保留 3 份历史归档，可在「设置 → 关于与更新」一键打开目录或运行 `fsbar logs` 查看）。
- `cache/`：从官方 JAR 解压的核心动态库、GeoIP 与 Windows `wintun.dll` 缓存。
- `mitm/`：开启白名单 HTTPS 解密时在本机随机生成的专属自签名根证书与私钥（仅本机可读，不上传云端）。

### 原生核心库

按以下优先级查找（显式设置 `FLYSHADOW_CORE_LIB` 环境变量时优先使用）：

- **macOS**（`libflyshadow_core_lib.dylib`）：
  1. 可执行文件同级目录、`.app/Contents/Resources`、`.app/Contents/Frameworks` 及当前工作目录。
  2. `~/.flyshadowbar/lib/<最新版本>/` 显式放入的核心库（按语义化版本号降序选取）。
  3. 自动扫描 `/Applications/FlyShadow.app/Contents/app/common-desktop-*.jar`（及 `~/Applications/` 下对应路径），按当前架构提取 `darwin-aarch64/libflyshadow_core_lib.dylib`（Apple Silicon）或 `darwin-x86-64/libflyshadow_core_lib.dylib`（Intel）并按条目内容指纹（CRC32 与大小）缓存刷新至 `~/.flyshadowbar/cache/`，官方客户端升级后自动同步最新核心库。
  4. 只读兼容 `~/.FlyShadow/lib/<最新版本>/libflyshadow_core_lib.dylib`（按语义化版本号降序选取）。
  5. 回退使用 `~/.flyshadowbar/cache/` 中已缓存的离线副本（卸载官方客户端后仍可继续运行）。
- **Windows**（`flyshadow_core_lib.dll`）：
  1. 可执行文件同级目录及当前工作目录。
  2. `%USERPROFILE%\.flyshadowbar\lib\<最新版本>\` 显式放入的核心库（按语义化版本号降序选取）。
  3. 自动从 Windows 注册表与常见官方安装目录（`%LOCALAPPDATA%`、`%ProgramFiles%`、`%ProgramFiles(x86)%` 下的 `FlyShadow` 与 `Programs\FlyShadow`）定位 `common-desktop-*.jar` 或新版单包 `FlyShadow.jar`，按条目内容指纹提取并缓存刷新 `win32-x86-64/flyshadow_core_lib.dll` 至 `%USERPROFILE%\.flyshadowbar\cache\`；其次查找上述安装目录及其 `app`、`lib`、`resources` 子目录中直接释放的 `.dll`。
  4. 只读兼容 `%USERPROFILE%\.FlyShadow\lib\<最新版本>\flyshadow_core_lib.dll`。
  5. 回退使用 `%USERPROFILE%\.flyshadowbar\cache\` 中已缓存的离线副本。

### GeoIP 数据库

按以下优先级查找 `Country-only-cn-private.mmdb`：

1. 环境变量 `FLYSHADOW_GEOIP` 指定的路径。
2. 可执行文件候选目录与 `~/.flyshadowbar`（含 `geoip` 子目录）中显式放置的文件。
3. 自动从官方 JAR 中的 `geoip/Country-only-cn-private.mmdb` 按条目内容指纹提取并缓存刷新至 `~/.flyshadowbar/cache/`。
4. 只读兼容 `~/.FlyShadow`（含 `geoip` 子目录），并回退使用 `~/.flyshadowbar/cache/` 离线副本。

### 环境变量一览

| 环境变量 | 说明 |
| --- | --- |
| `FLYSHADOW_BAR_DIR` | 自定义 FlyShadow Bar 程序主目录（默认 `~/.flyshadowbar`，兼容旧变量 `FLYSHADOW_CONFIG_DIR`） |
| `FLYSHADOW_CONFIG_PATH` | 自定义 `config.json` 完整路径 |
| `FLYSHADOW_BAR_LOG_FILE` | 自定义程序日志文件路径（默认 `~/.flyshadowbar/logs/flyshadow-bar.log`） |
| `FLYSHADOW_CORE_LIB` | 显式指定原生动态库路径（`.dylib` / `.dll`） |
| `FLYSHADOW_WINTUN_DLL` | Windows 下显式指定 `wintun.dll` 路径（未指定时自动从官方 JAR 提取缓存） |
| `FLYSHADOW_GEOIP` | 显式指定 `Country-only-cn-private.mmdb` 路径 |
| `FLYSHADOW_BAR_RUN_FILE` | 自定义运行态发现文件路径（默认 `~/.flyshadowbar/flyshadow-bar.run.json`） |
| `FLYSHADOW_UPDATE_URL` | 可选镜像/测试更新源目录（仍强制官方 Ed25519 公钥验签） |

## CLI 使用说明（`fsbar`）

命令行工具名称为 **`fsbar`**。正式安装包安装并运行后会自动完成 `PATH` 链接（macOS 自动软链至可写的 `/usr/local/bin`、`/opt/homebrew/bin` 或 `~/.local/bin`，Windows 安装器与运行时自动配置 `fsbar.cmd` 并加入用户 `PATH`）；若手动移动应用位置或通过 `make build` 源码构建，也可执行 `fsbar install-cli` 或在「设置」页一键重新链接。

无参数运行 `fsbar` 将默认静默启动至菜单栏 / 系统托盘（点击图标弹出面板，附加 `--show` 可启动时立即弹窗）。应用运行期间，可在终端直接调用以下子命令进行控制（均可附加 `--json` 输出结构化数据，运行 `fsbar help <子命令>` 或 `fsbar <子命令> --help` 查看完整参数与示例）：

| 子命令 | 别名 | 说明 |
| --- | --- | --- |
| `status` | - | 查看当前连接状态、节点、代理模式、端口、传输协议与实时速率 |
| `ls` | `nodes` | 列出所有可用订阅节点、收藏状态、QUIC/UDP 标签与延迟 |
| `node <query>` | `use <query>` | 按节点 ID、精确名称或关键词热切换当前节点 |
| `mode [mode]` | - | 查询或切换代理模式，支持 `rule`（规则）、`global`（全局）、`direct`（直连） |
| `udp [on\|off\|toggle]` | - | 开启、关闭或切换 UDP 加速（QUIC）并热重连 |
| `native-udp [on\|off\|toggle]` | - | 开启、关闭或切换原生 UDP 转发并热重连 |
| `sysproxy [on\|off\|toggle\|services\|exclude\|include\|reset]` | - | 开关操作系统代理，或在 macOS 上管理排除的系统代理网卡 |
| `tun [status\|on\|off\|toggle]` | - | 查询、开启、关闭或切换 TUN 虚拟网卡全局接管模式 |
| `ping` | - | 触发全量节点并发延迟测速并按延迟排序输出 |
| `reload` | - | 重新加载 `config.json` 与域名分流规则并刷新引擎状态 |
| `sync` | - | 从云端同步最新订阅节点、套餐流量、到期时间与自定义规则 |
| `rules` | `rule ls` | 列出所有自定义分流规则（ID、状态、匹配类型、规则值、动作、标签） |
| `rule add <value>` | - | 快速添加自定义规则并立即热生效（支持 `--match`、`--action`、`--label`） |
| `rule toggle <id>` | - | 启用或禁用指定自定义规则并热生效 |
| `rule rm <id>` | `rule del` | 删除指定自定义规则并热生效 |
| `conns` | `connections` | 查看底层核心库当前的实时活跃连接列表 |
| `logs [-n N] [--path]` | `log` | 查看程序最近滚动日志或输出日志文件路径（无需桌面端运行） |
| `version` | `-v` / `--version` | 输出客户端版本号、提交哈希与构建时间 |
| `update` | - | 检查 GitHub Releases 最新版本（`--download` 自动下载安装包） |
| `install-cli` | - | 将当前 `fsbar` 自动链接/注册到系统 `PATH` 目录（支持 `--dir` 指定目录） |
| `help [cmd]` | `-h` / `--help` | 查看完整帮助或单个子命令的详尽参数说明 |

### 常用示例

```bash
# 查看总览帮助或单个子命令详尽说明
fsbar --help
fsbar help rule
fsbar sysproxy --help

# 查看运行状态与全部节点
fsbar status
fsbar ls

# 按关键词或节点 ID 热切换节点
fsbar use 香港
fsbar node 12

# 切换代理模式、传输协议与系统代理 / TUN 开关
fsbar mode rule
fsbar udp on
fsbar native-udp toggle
fsbar sysproxy on
fsbar sysproxy services
fsbar sysproxy exclude Tailscale
fsbar tun status
fsbar tun on

# 全量测速、云端同步与热重载配置
fsbar ping
fsbar sync
fsbar reload

# 自定义规则快捷管理（立即热生效，不中断隧道）
fsbar rules
fsbar rule add openai.com --match suffix --action proxy --label ai
fsbar rule add 192.168.0.0/16 --match cidr4 --action direct
fsbar rule toggle 1
fsbar rule rm 1

# 查看实时活跃连接与程序日志
fsbar conns
fsbar logs -n 100

# 查看版本与检查更新
fsbar version
fsbar update --download
```

## 本地开发与测试

项目全程使用 `CGO_ENABLED=0` 构建，无需安装 C 编译器。

```bash
# 直接运行
make run

# 编译本机可执行文件到 bin/fsbar
make build

# 运行全量单元测试
make test

# 运行核心库实机冒烟测试（使用临时高端口，不干扰宿主机代理）
make test-live

# 清理编译与打包产物
make clean
```

## 打包与交叉编译

项目通过 `go tool mygo build`（由 `go.mod` 固定版本）完成多平台生产构建与签名增量更新打包，自动注入生产标志并剥离符号表。

```bash
# 快速构建当前系统架构应用（跳过 DMG、安装器与公证）
make build-local

# 构建 macOS 双架构（Apple Silicon arm64 + Intel amd64）应用包与 DMG
make build-macos

# 零 CGO 交叉编译 Windows amd64（需本机或 CI 安装 NSIS 以生成安装器）
make build-win

# 本地一键构建全平台（darwin/arm64、darwin/amd64、windows/amd64）
make release-local
```
