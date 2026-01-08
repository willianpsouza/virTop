package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Cores para terminal
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[91m"
	ColorGreen  = "\033[92m"
	ColorYellow = "\033[93m"
	ColorBlue   = "\033[94m"
	ColorPurple = "\033[95m"
	ColorBold   = "\033[1m"
)

// VMStats armazena as estatísticas de uma VM
type VMStats struct {
	Name          string
	PID           string
	VCPUs         int
	MemoryMB      float64
	MemorySwapMB  float64
	MemoryPeakMB  float64
	MemoryMb      float64
	CPUPercent    float64
	ReadRequests  int64
	WriteRequests int64
	ContextSwitch int64
	RxBytes       float64
	TxBytes       float64
	LastUpdate    time.Time
}

// DeltaStats armazena os deltas calculados entre medições
type DeltaStats struct {
	ReadIOPS      float64
	WriteIOPS     float64
	ContextSwitch int64
	RxMBps        float64
	TxMBps        float64
}

// GlobalStats armazena estatísticas agregadas
type GlobalStats struct {
	TotalVMs      int
	TotalVCPUs    int
	TotalMemoryMB float64
	TotalIOPS     float64
	TotalCTXS     int64
}

// VirtTop é o monitor principal
type VirtTop struct {
	vmStats      map[string]*VMStats
	previousTime time.Time
}

// NewVirtTop cria uma nova instância do monitor
func NewVirtTop() *VirtTop {
	return &VirtTop{
		vmStats:      make(map[string]*VMStats),
		previousTime: time.Now(),
	}
}

// getPID retorna o PID de uma VM
func getPID(vmName string) (string, error) {
	pidFile := fmt.Sprintf("/var/run/libvirt/qemu/%s.pid", vmName)
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// getCPUPercent retorna o uso de CPU do processo
func getCPUPercent(pid string) (float64, error) {
	// Lê stat do processo
	statFile := fmt.Sprintf("/proc/%s/stat", pid)
	data, err := os.ReadFile(statFile)
	if err != nil {
		return 0, err
	}

	fields := strings.Fields(string(data))
	if len(fields) < 17 {
		return 0, fmt.Errorf("formato inválido do stat")
	}

	// utime e stime estão nos campos 13 e 14 (índices 13 e 14)
	utime, _ := strconv.ParseFloat(fields[13], 64)
	stime, _ := strconv.ParseFloat(fields[14], 64)

	// Calcula CPU percent (simplificado)
	// Para cálculo preciso, seria necessário calcular delta entre duas leituras
	totalTime := utime + stime

	// Lê uptime do sistema
	uptimeData, err := os.ReadFile("/proc/uptime")
	if err == nil {
		uptimeFields := strings.Fields(string(uptimeData))
		if len(uptimeFields) > 0 {
			uptime, _ := strconv.ParseFloat(uptimeFields[0], 64)
			if uptime > 0 {
				cpuPercent := (totalTime / uptime) * 100
				return cpuPercent, nil
			}
		}
	}

	return totalTime / 100, nil // Fallback
}

// getMemoryInfo retorna informações de memória do processo
func getMemoryInfo(pid string) (memoryMB, swapMB, peakMB float64, ctxSwitch int64, err error) {
	statusFile := fmt.Sprintf("/proc/%s/status", pid)
	file, err := os.Open(statusFile)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	reVmSwap := regexp.MustCompile(`^VmSwap:\s+(\d+)`)
	reVmPeak := regexp.MustCompile(`^VmPeak:\s+(\d+)`)
	reVmRSS := regexp.MustCompile(`^VmRSS:\s+(\d+)`)
	reCtxtSw := regexp.MustCompile(`voluntary_ctxt_switches:\s+(\d+)`)

	for scanner.Scan() {
		line := scanner.Text()

		if match := reVmSwap.FindStringSubmatch(line); match != nil {
			val, _ := strconv.ParseFloat(match[1], 64)
			swapMB = val / 1024 // KB para MB
		}
		if match := reVmPeak.FindStringSubmatch(line); match != nil {
			val, _ := strconv.ParseFloat(match[1], 64)
			peakMB = val / 1024 // KB para MB
		}
		if match := reVmRSS.FindStringSubmatch(line); match != nil {
			val, _ := strconv.ParseFloat(match[1], 64)
			memoryMB = val / 1024 // KB para MB
		}
		if match := reCtxtSw.FindStringSubmatch(line); match != nil {
			ctxSwitch, _ = strconv.ParseInt(match[1], 10, 64)
		}
	}

	return memoryMB, swapMB, peakMB, ctxSwitch, nil
}

// getVMDomStats retorna estatísticas da VM via virsh domstats
func getVMDomStats(vmName string) (vcpus int, memoryMB float64, readReqs, writeReqs int64, rxBytes, txBytes float64, err error) {
	cmd := exec.Command("virsh", "domstats", vmName)
	output, err := cmd.Output()
	if err != nil {
		return 0, 0, 0, 0, 0, 0, err
	}

	reVCPU := regexp.MustCompile(`vcpu\.current=(\d+)`)
	reMem := regexp.MustCompile(`balloon\.maximum=(\d+)`)
	reReadReqs := regexp.MustCompile(`rd\.reqs=(\d+)`)
	reWriteReqs := regexp.MustCompile(`wr\.reqs=(\d+)`)
	reRxBytes := regexp.MustCompile(`rx\.bytes=(\d+)`)
	reTxBytes := regexp.MustCompile(`tx\.bytes=(\d+)`)

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if match := reVCPU.FindStringSubmatch(line); match != nil {
			vcpus, _ = strconv.Atoi(match[1])
		}
		if match := reMem.FindStringSubmatch(line); match != nil {
			val, _ := strconv.ParseFloat(match[1], 64)
			memoryMB = val / 1024 / 1024 // KB para MB
		}
		if match := reReadReqs.FindStringSubmatch(line); match != nil {
			readReqs += mustParseInt64(match[1])
		}
		if match := reWriteReqs.FindStringSubmatch(line); match != nil {
			writeReqs += mustParseInt64(match[1])
		}
		if match := reRxBytes.FindStringSubmatch(line); match != nil {
			val, _ := strconv.ParseFloat(match[1], 64)
			rxBytes += (val / 1024 / 1024) * 4.85
		}
		if match := reTxBytes.FindStringSubmatch(line); match != nil {
			val, _ := strconv.ParseFloat(match[1], 64)
			txBytes += (val / 1024 / 1024) * 4.85
		}
	}

	return vcpus, memoryMB, readReqs, writeReqs, rxBytes, txBytes, nil
}

// listVMs retorna lista de VMs em execução
func listVMs() ([]string, error) {
	cmd := exec.Command("virsh", "list", "--name")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var vms []string
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			vms = append(vms, line)
		}
	}

	return vms, nil
}

// collectVMStats coleta todas as estatísticas de uma VM
func (vt *VirtTop) collectVMStats(vmName string) (*VMStats, error) {
	stats := &VMStats{
		Name:       vmName,
		LastUpdate: time.Now(),
	}

	// Obtém PID
	pid, err := getPID(vmName)
	if err != nil {
		return nil, fmt.Errorf("erro ao obter PID: %v", err)
	}
	stats.PID = pid

	// Obtém CPU
	cpuPercent, err := getCPUPercent(pid)
	if err != nil {
		return nil, fmt.Errorf("erro ao obter CPU: %v", err)
	}
	stats.CPUPercent = cpuPercent

	// Obtém memória e context switch
	memMB, swapMB, peakMB, ctxSwitch, err := getMemoryInfo(pid)
	if err != nil {
		return nil, fmt.Errorf("erro ao obter memória: %v", err)
	}
	stats.MemorySwapMB = swapMB
	stats.MemoryPeakMB = peakMB
	stats.ContextSwitch = ctxSwitch
	stats.MemoryMB = memMB

	// Obtém estatísticas do domínio
	vcpus, memoryMB, readReqs, writeReqs, rxBytes, txBytes, err := getVMDomStats(vmName)
	if err != nil {
		return nil, fmt.Errorf("erro ao obter domstats: %v", err)
	}
	stats.VCPUs = vcpus
	stats.MemoryMB = memoryMB
	stats.ReadRequests = readReqs
	stats.WriteRequests = writeReqs
	stats.RxBytes = rxBytes
	stats.TxBytes = txBytes

	return stats, nil
}

// calculateDeltas calcula os deltas entre duas medições
func calculateDeltas(old, new *VMStats) *DeltaStats {
	if old == nil {
		return &DeltaStats{}
	}

	duration := new.LastUpdate.Sub(old.LastUpdate).Seconds()
	if duration == 0 {
		duration = 1
	}

	deltas := &DeltaStats{
		ReadIOPS:      float64(new.ReadRequests-old.ReadRequests) / duration,
		WriteIOPS:     float64(new.WriteRequests-old.WriteRequests) / duration,
		ContextSwitch: new.ContextSwitch - old.ContextSwitch,
		RxMBps:        (new.RxBytes - old.RxBytes) / duration,
		TxMBps:        (new.TxBytes - old.TxBytes) / duration,
	}

	return deltas
}

// colorize retorna a string colorida baseado em threshold
func colorize(value, thresholdWarning, thresholdDanger float64, format string) string {
	valueStr := fmt.Sprintf(format, value)
	if value > thresholdDanger {
		return ColorRed + valueStr + ColorReset
	} else if value > thresholdWarning {
		return ColorYellow + valueStr + ColorReset
	}
	return ColorGreen + valueStr + ColorReset
}

// formatVMLine formata uma linha de estatísticas da VM
func formatVMLine(stats *VMStats, deltas *DeltaStats) string {
	// Nome da VM (limitado a 40 caracteres)
	vmName := stats.Name
	if len(vmName) > 40 {
		vmName = vmName[:40]
	}

	// PID
	pidStr := fmt.Sprintf("Pid: %8s ", stats.PID)

	// Nome
	nameStr := fmt.Sprintf(" %-41s ", vmName)

	// CPU
	cpuColor := colorize(stats.CPUPercent, 50, 100, "%3.0f")
	cpuStr := fmt.Sprintf("Cpu/z:%2d/%s ", stats.VCPUs, cpuColor)

	// Memória
	swapColor := stats.MemorySwapMB
	swapStr := ""
	if swapColor > 1.100 {
		swapStr = ColorRed + fmt.Sprintf("%2.0f", swapColor) + ColorReset
	} else if swapColor > 0.100 {
		swapStr = ColorYellow + fmt.Sprintf("%2.0f", swapColor) + ColorReset
	} else {
		swapStr = fmt.Sprintf("%2.0f", swapColor)
	}
	memStr := fmt.Sprintf("M/S/X: %3.0f|%s|%2.0f ", stats.MemoryMB, swapStr, stats.MemoryPeakMB)

	// Write IOPS
	writeStr := colorize(deltas.WriteIOPS, 50, 100, "%4.0f") + " w/s"

	// Read IOPS
	readStr := " " + colorize(deltas.ReadIOPS, 50, 100, "%4.0f") + " r/s"

	// Context Switches
	ctxStr := fmt.Sprintf(" CTXS: %02d/s", deltas.ContextSwitch)

	// Network
	netStr := fmt.Sprintf(" tx/rx %3.0f/%3.0f Mb/s", deltas.TxMBps, deltas.RxMBps)

	return pidStr + nameStr + cpuStr + memStr + writeStr + readStr + ctxStr + netStr
}

// run executa o loop principal do monitor
func (vt *VirtTop) run() {
	firstRun := true

	for {
		clearScreen()

		// Lista VMs
		vms, err := listVMs()
		if err != nil {
			fmt.Printf("Erro ao listar VMs: %v\n", err)
			time.Sleep(1 * time.Second)
			continue
		}

		// Coleta estatísticas de cada VM
		currentStats := make(map[string]*VMStats)
		for _, vmName := range vms {
			stats, err := vt.collectVMStats(vmName)
			if err != nil {
				fmt.Printf("Erro ao coletar stats de %s: %v\n", vmName, err)
				continue
			}
			currentStats[vmName] = stats
		}

		// Calcula estatísticas globais e exibe
		global := GlobalStats{
			TotalVMs: len(currentStats),
		}

		var output strings.Builder

		if !firstRun {
			for vmName, newStats := range currentStats {
				oldStats := vt.vmStats[vmName]
				deltas := calculateDeltas(oldStats, newStats)

				global.TotalVCPUs += newStats.VCPUs
				global.TotalMemoryMB += newStats.MemoryMB
				global.TotalIOPS += deltas.ReadIOPS + deltas.WriteIOPS
				global.TotalCTXS += deltas.ContextSwitch

				line := formatVMLine(newStats, deltas)
				output.WriteString(line + "\n")
			}
		}

		// Exibe cabeçalho
		fmt.Printf("Total de vms: %d  Total de vcpus: %d  Total de memoria: %.0f MB  IOPS: %.0f  CTXS: %d\n",
			global.TotalVMs, global.TotalVCPUs, global.TotalMemoryMB, global.TotalIOPS, global.TotalCTXS)

		if !firstRun {
			fmt.Print(output.String())
		}

		// Atualiza estatísticas anteriores
		vt.vmStats = currentStats
		firstRun = false

		time.Sleep(1 * time.Second)
	}
}

// clearScreen limpa a tela
func clearScreen() {
	fmt.Print("\033[2J\033[H")
}

// mustParseInt64 converte string para int64 ou retorna 0
func mustParseInt64(s string) int64 {
	val, _ := strconv.ParseInt(s, 10, 64)
	return val
}

func main() {
	monitor := NewVirtTop()
	monitor.run()
}
