# Clash Gateway

Windows 旁路由管理工具 — 将运行 [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev) 的 Windows 电脑变成局域网其他设备的透明网关。

## 功能

- **IP 转发开关** — 启用 Windows IP 转发 (`IPEnableRouter`)，使局域网设备可以经过本机上网
- **防火墙管理** — 自动添加/移除 "Allow Forwarded Traffic" 入站规则
- **路由检查** — 验证 Mihomo TUN 适配器默认路由优先级是否高于物理网卡
- **健康检查** — 5 步诊断：进程 → TUN 适配器 → 路由 → DNS → 互联网连通性
- **Windows 服务** — 支持注册为系统服务 (`install`/`uninstall`)，开机自启、后台运行
- **配置备份** — 备份/恢复 Clash Verge Rev 配置目录

## 安装

从 [Releases](../../releases) 下载 `clash-gateway.exe`，或以管理员身份构建：

```
git clone https://github.com/fuutianyii/clash-gateway.git
cd clash-gateway
build.bat
```

## 命令

所有命令需要**管理员权限**运行。

| 命令 | 说明 |
|------|------|
| `clash-gateway on` | 开启旁路由模式 |
| `clash-gateway on --force` | 强制开启，跳过验证 |
| `clash-gateway off` | 关闭旁路由模式 |
| `clash-gateway status` | 查看旁路由状态 |
| `clash-gateway show` | 显示网络配置信息 |
| `clash-gateway health` | 运行 5 步健康检查 |
| `clash-gateway serve` | 前台服务模式，定时健康检查 |
| `clash-gateway serve --interval 60` | 自定义检查间隔（秒，最小 5） |
| `clash-gateway install` | 注册为 Windows 服务 |
| `clash-gateway uninstall` | 移除 Windows 服务 |
| `clash-gateway backup [路径]` | 备份 Clash Verge Rev 配置 |
| `clash-gateway restore [路径]` | 恢复 Clash Verge Rev 配置 |

## 使用场景

1. 本机启动 Clash Verge Rev（开启 TUN 模式）
2. 以管理员身份运行 `clash-gateway on`
3. 局域网其他设备将 **默认网关** 和 **DNS 服务器** 设置为本机 IP
4. 所有流量经本机的 Clash 代理转发

## 前置条件

- 已安装 [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev) 并开启 TUN 模式
- Mihomo 内核进程正在运行
- Windows Server 系统可能需要手动安装 Routing 角色（工具会尝试自动配置）

## 构建

```batch
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="-s -w" -o clash-gateway.exe .
```

## License

MIT
