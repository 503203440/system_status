# System Status

终端系统状态监控工具，基于 Go 语言实现，使用 TUI 界面实时展示系统运行状态。

## 功能

- **CPU** — 实时 CPU 使用率（进度条 + 百分比）
- **内存** — 内存使用率、已用 / 总量
- **磁盘** — 各挂载点磁盘使用率、已用 / 总量
- **网络** — 实时上传 / 下载速率
- **系统信息** — 主机名、系统版本、CPU 核心数、启动时间、运行时长
- **进程列表** — 按内存占用排序的前 20 个进程（PID、名称、CPU%、内存）

## 截图

```
┌────────── 系统状态监控 ──────────┐
├────── CPU ──────┤├────── 网络 ──────┤
│ [████████░░░░] 45.2% ││ ↑ 1.2 KB/s     │
├────── 内存 ──────┤│ ↓ 3.5 MB/s     │
│ [████████░░░] 62.1%  │├────── 系统信息 ──┤
│ 已用/总量: 8.2G/16G  ││ 主机名：myhost   │
├────── 磁盘 ──────┤│ 系统版本：...     │
│ /         120G/256G 46.9%││ CPU核心: 4物理/8逻辑 │
│ /home     50G/100G 50.0%││ 启动时间: ...      │
                          ││ 运行时长: 10h 5m   │
├─────────────── 进程 ─────────────────┤
│ PID  名称        CPU%   内存        │
│ 1234  chrome      12.3   1.2 GB    │
│ ...                                │
└────────────────────────────────────┘
      2026-05-28 12:34:56 (Ctrl+C 退出)
```

## 安装

### 前置要求

- Go 1.21+

### 构建

```bash
git clone https://github.com/yourusername/system-status.git
cd system-status
go build -o system-status
```

### 运行

```bash
./system-status
```

或直接：

```bash
go run main.go
```

按 `Ctrl+C` 退出。

## 依赖

- [tview](https://github.com/rivo/tview) — TUI 组件库
- [tcell](https://github.com/gdamore/tcell) — 终端处理
- [gopsutil](https://github.com/shirou/gopsutil) — 系统信息采集

## 许可

MIT
