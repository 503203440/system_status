package main

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

// SystemStats 系统状态数据
type SystemStats struct {
	CPUUsage    float64
	MemUsage    float64
	MemTotal    uint64
	MemUsed     uint64
	DiskInfos   []DiskInfo
	NetIn       uint64
	NetOut      uint64
	SystemInfo  HostInfo
	ProcessList []ProcessInfo
}

// HostInfo 主机信息
type HostInfo struct {
	Hostname    string
	OS          string
	Platform    string
	PlatformVer string
	BootTime    time.Time
	Uptime      time.Duration
	CPUCores    int
	CPUThreads  int
}

// ProcessInfo 进程信息
type ProcessInfo struct {
	PID      int32
	Name     string
	CPUUsage float64
	MemUsage uint64
}

// 获取系统CPU使用率
func getCPUUsage() float64 {
	usage, err := cpu.Percent(time.Second, false)
	if err != nil {
		return 0
	}
	return usage[0]
}

// 获取系统内存使用情况
func getMemoryInfo() (float64, uint64, uint64) {
	memInfo, err := mem.VirtualMemory()
	if err != nil {
		return 0, 0, 0
	}
	return memInfo.UsedPercent, memInfo.Total, memInfo.Used
}

// DiskInfo 磁盘信息
type DiskInfo struct {
	Mountpoint string
	Usage      float64
	Total      uint64
	Used       uint64
}

// 获取所有磁盘使用情况
func getAllDiskInfo() []DiskInfo {
	partitions, err := disk.Partitions(false)
	if err != nil {
		return []DiskInfo{}
	}

	var diskInfos []DiskInfo
	for _, p := range partitions {
		// 跳过虚拟分区和特殊文件系统
		if p.Fstype == "" || p.Mountpoint == "" {
			continue
		}

		usage, err := disk.Usage(p.Mountpoint)
		if err != nil {
			continue
		}

		// 只添加有实际大小的分区
		if usage.Total > 0 {
			diskInfos = append(diskInfos, DiskInfo{
				Mountpoint: p.Mountpoint,
				Usage:      usage.UsedPercent,
				Total:      usage.Total,
				Used:       usage.Used,
			})
		}
	}

	return diskInfos
}

// 获取网络流量
func getNetworkStats() (uint64, uint64) {
	netIO, err := net.IOCounters(false)
	if err != nil || len(netIO) == 0 {
		return 0, 0
	}
	return netIO[0].BytesRecv, netIO[0].BytesSent
}

// 获取系统信息
func getSystemInfo() HostInfo {
	info, err := host.Info()
	if err != nil {
		return HostInfo{}
	}

	bootTime := time.Unix(int64(info.BootTime), 0)
	uptime := time.Since(bootTime)

	cpuCores, _ := cpu.Counts(false)
	cpuThreads, _ := cpu.Counts(true)

	return HostInfo{
		Hostname:    info.Hostname,
		OS:          info.OS,
		Platform:    info.Platform,
		PlatformVer: info.PlatformVersion,
		BootTime:    bootTime,
		Uptime:      uptime,
		CPUCores:    cpuCores,
		CPUThreads:  cpuThreads,
	}
}

// 获取进程列表
func getProcessList() []ProcessInfo {
	processes, err := process.Processes()
	if err != nil {
		return []ProcessInfo{}
	}

	var processList []ProcessInfo
	for _, p := range processes {
		name, err := p.Name()
		if err != nil {
			name = "unknown"
		}

		cpuUsage, err := p.CPUPercent()
		if err != nil {
			cpuUsage = 0
		}

		memInfo, err := p.MemoryInfo()
		var memUsage uint64 = 0
		if err == nil {
			memUsage = memInfo.RSS
		}

		processList = append(processList, ProcessInfo{
			PID:      p.Pid,
			Name:     name,
			CPUUsage: cpuUsage,
			MemUsage: memUsage,
		})
	}

	// 按内存使用率排序
	sort.Slice(processList, func(i, j int) bool {
		return processList[i].MemUsage > processList[j].MemUsage
	})

	// 只保留前20个进程
	if len(processList) > 20 {
		processList = processList[:20]
	}

	return processList
}

// 格式化字节数
func formatBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

// 格式化时长
func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second
	return fmt.Sprintf("%dh %dm %ds", h, m, s)
}

// 创建进度条
func createProgressBar(title string, value float64) string {
	width := 40
	filled := int((value / 100) * float64(width))

	var bar strings.Builder
	bar.WriteString(fmt.Sprintf("%s ", title))
	bar.WriteString("[")
	for i := 0; i < filled; i++ {
		bar.WriteString("█")
	}
	for i := filled; i < width; i++ {
		bar.WriteString(" ")
	}
	bar.WriteString("]")
	bar.WriteString(fmt.Sprintf(" %.1f%%", value))

	return bar.String()
}

func main() {
	app := tview.NewApplication()

	// 创建主容器
	mainFlex := tview.NewFlex()
	mainFlex.SetDirection(tview.FlexRow)

	// 创建标题
	title := tview.NewTextView()
	title.SetText("系统状态监控")
	title.SetTextAlign(tview.AlignCenter)
	title.SetTextColor(tcell.ColorBlue)
	title.SetBackgroundColor(tcell.ColorBlack)
	title.SetBorder(true)
	title.SetBorderColor(tcell.ColorBlue)

	// 创建系统状态容器
	statusFlex := tview.NewFlex()

	// 创建左侧状态面板
	leftPanel := tview.NewFlex()
	leftPanel.SetDirection(tview.FlexRow)

	// CPU状态
	cpuStatus := tview.NewTextView()
	cpuStatus.SetBorder(true)
	cpuStatus.SetBorderColor(tcell.ColorBlue)
	cpuStatus.SetTitle("CPU")
	leftPanel.AddItem(cpuStatus, 0, 1, false)

	// 内存状态
	memStatus := tview.NewTextView()
	memStatus.SetBorder(true)
	memStatus.SetBorderColor(tcell.ColorBlue)
	memStatus.SetTitle("内存")
	leftPanel.AddItem(memStatus, 0, 1, false)

	// 磁盘状态
	diskStatus := tview.NewTextView()
	diskStatus.SetBorder(true)
	diskStatus.SetBorderColor(tcell.ColorBlue)
	diskStatus.SetTitle("磁盘")
	leftPanel.AddItem(diskStatus, 0, 1, false)

	// 创建右侧状态面板
	rightPanel := tview.NewFlex()
	rightPanel.SetDirection(tview.FlexRow)

	// 网络状态
	netStatus := tview.NewTextView()
	netStatus.SetBorder(true)
	netStatus.SetBorderColor(tcell.ColorBlue)
	netStatus.SetTitle("网络")
	rightPanel.AddItem(netStatus, 0, 1, false)

	// 系统信息
	sysInfo := tview.NewTextView()
	sysInfo.SetBorder(true)
	sysInfo.SetBorderColor(tcell.ColorBlue)
	sysInfo.SetTitle("系统信息")
	rightPanel.AddItem(sysInfo, 0, 1, false)

	// 进程列表
	processTable := tview.NewTable()
	processTable.SetBorder(true)
	processTable.SetBorderColor(tcell.ColorBlue)
	processTable.SetTitle("进程")

	// 设置表头
	header := []string{"PID", "名称", "CPU%", "内存"}
	for i, h := range header {
		processTable.SetCell(0, i, tview.NewTableCell(h).
			SetTextColor(tcell.ColorGreen).
			SetBackgroundColor(tcell.ColorBlack).
			SetAlign(tview.AlignCenter).
			SetSelectable(false))
	}

	// 添加到状态容器
	statusFlex.AddItem(leftPanel, 0, 2, false)
	statusFlex.AddItem(rightPanel, 0, 1, false)

	// 底部时间
	bottomBar := tview.NewTextView()
	bottomBar.SetTextAlign(tview.AlignCenter)
	bottomBar.SetTextColor(tcell.ColorGreen)
	bottomBar.SetBackgroundColor(tcell.ColorBlack)

	// 添加到主容器
	mainFlex.AddItem(title, 3, 0, false)
	mainFlex.AddItem(statusFlex, 0, 1, false)
	mainFlex.AddItem(processTable, 0, 1, false)
	mainFlex.AddItem(bottomBar, 2, 0, false)

	// 初始网络流量
	prevNetIn, prevNetOut := getNetworkStats()
	prevTime := time.Now()

	// 更新系统状态
	updateStats := func() {
		cpuUsage := getCPUUsage()
		memUsage, memTotal, memUsed := getMemoryInfo()
		diskInfos := getAllDiskInfo()
		netIn, netOut := getNetworkStats()
		sysInfoData := getSystemInfo()
		processList := getProcessList()

		// 计算网络流量速率
		currentTime := time.Now()
		duration := currentTime.Sub(prevTime).Seconds()
		inRate := float64(netIn-prevNetIn) / duration
		outRate := float64(netOut-prevNetOut) / duration
		prevNetIn, prevNetOut = netIn, netOut
		prevTime = currentTime

		// 更新CPU状态
		app.QueueUpdateDraw(func() {
			cpuStatus.Clear()
			fmt.Fprintf(cpuStatus, "\n%s\n", createProgressBar("CPU", cpuUsage))
			cpuStatus.SetTextColor(tcell.ColorGreen)
		})

		// 更新内存状态
		app.QueueUpdateDraw(func() {
			memStatus.Clear()
			fmt.Fprintf(memStatus, "\n%s\n", createProgressBar("内存", memUsage))
			fmt.Fprintf(memStatus, "已用/总量: %s / %s\n", formatBytes(memUsed), formatBytes(memTotal))
			memStatus.SetTextColor(tcell.ColorGreen)
		})

		// 更新磁盘状态
		app.QueueUpdateDraw(func() {
			diskStatus.Clear()
			fmt.Fprintf(diskStatus, "\n挂载点    已用/总量\t 使用率\n")
			for _, d := range diskInfos {
				// 对于Linux系统，挂载点可能较长，需要格式化
				// 使用格式化字符串确保列对齐
				fmt.Fprintf(diskStatus, "%-10s %s / %s	%.1f%%\n",
					d.Mountpoint, // 使用左对齐格式化，保证列对齐
					formatBytes(d.Used),
					formatBytes(d.Total),
					d.Usage)
			}
			diskStatus.SetTextColor(tcell.ColorGreen)
		})

		// 更新网络状态
		app.QueueUpdateDraw(func() {
			netStatus.Clear()
			fmt.Fprintf(netStatus, "\n\u2191 %s/s\n", formatBytes(uint64(inRate)))
			fmt.Fprintf(netStatus, "\n\u2193 %s/s\n", formatBytes(uint64(outRate)))
			netStatus.SetTextColor(tcell.ColorGreen)
		})

		// 更新系统信息
		app.QueueUpdateDraw(func() {
			sysInfo.Clear()
			fmt.Fprintf(sysInfo, "\n主机名：%s\n", sysInfoData.Hostname)
			fmt.Fprintf(sysInfo, "系统版本：%s %s\n", sysInfoData.Platform, sysInfoData.PlatformVer)
			fmt.Fprintf(sysInfo, "CPU核心数：%d 物理 / %d 逻辑\n", sysInfoData.CPUCores, sysInfoData.CPUThreads)
			fmt.Fprintf(sysInfo, "启动时间：%s\n", sysInfoData.BootTime.Format("2006-01-02 15:04:05"))
			fmt.Fprintf(sysInfo, "运行时长：%s\n", formatDuration(sysInfoData.Uptime))
			sysInfo.SetTextColor(tcell.ColorGreen)
		})

		// 更新进程列表
		app.QueueUpdateDraw(func() {
			for i := 1; i < processTable.GetRowCount(); i++ {
				for j := 0; j < processTable.GetColumnCount(); j++ {
					processTable.SetCell(i, j, nil)
				}
			}

			for i, p := range processList {
				processTable.SetCell(i+1, 0, tview.NewTableCell(fmt.Sprintf("%d", p.PID)).
					SetTextColor(tcell.ColorGreen).
					SetAlign(tview.AlignRight))
				processTable.SetCell(i+1, 1, tview.NewTableCell(p.Name).
					SetTextColor(tcell.ColorGreen))
				processTable.SetCell(i+1, 2, tview.NewTableCell(fmt.Sprintf("%.1f", p.CPUUsage)).
					SetTextColor(tcell.ColorGreen).
					SetAlign(tview.AlignRight))
				processTable.SetCell(i+1, 3, tview.NewTableCell(formatBytes(p.MemUsage)).
					SetTextColor(tcell.ColorGreen).
					SetAlign(tview.AlignRight))
			}
		})

		// 更新底部时间
		app.QueueUpdateDraw(func() {
			bottomBar.Clear()
			fmt.Fprintf(bottomBar, "%s (按 Ctrl+C 退出)", time.Now().Format("2006-01-02 15:04:05"))
		})
	}

	// 启动更新协程
	go func() {
		for {
			updateStats()
			time.Sleep(time.Second)
		}
	}()

	// 运行应用
	if err := app.SetRoot(mainFlex, true).Run(); err != nil {
		log.Fatal(err)
	}
}
