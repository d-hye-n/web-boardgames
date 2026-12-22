package usage

import (
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Server is the state of the program and its machine. What the system does not
// tell (outside Linux) is left at 0.
type Server struct {
	UpSeconds  int     `json:"upSeconds"`
	Starts     int     `json:"starts"`
	Goroutines int     `json:"goroutines"`
	HeapMB     float64 `json:"heapMB"`
	MemMB      float64 `json:"memMB"` // of the program, as the system sees it
	TotalMB    float64 `json:"totalMB"`
	UsedMB     float64 `json:"usedMB"` // on the whole machine
	Load       float64 `json:"load"`   // average of the last minute
	CPUs       int     `json:"cpus"`
}

func serverNow() Server {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	out := Server{
		Goroutines: runtime.NumGoroutine(), HeapMB: float64(m.HeapAlloc) / (1 << 20),
		MemMB: memMB(), CPUs: runtime.NumCPU(),
	}
	out.TotalMB = procKB("/proc/meminfo", "MemTotal:") / 1024
	if out.TotalMB > 0 {
		out.UsedMB = out.TotalMB - procKB("/proc/meminfo", "MemAvailable:")/1024
	}
	if raw, err := os.ReadFile("/proc/loadavg"); err == nil {
		if f := strings.Fields(string(raw)); len(f) > 0 {
			out.Load, _ = strconv.ParseFloat(f[0], 64)
		}
	}
	return out
}

func memMB() float64 { return procKB("/proc/self/status", "VmRSS:") / 1024 }

// procKB reads a line such as "MemTotal:  979420 kB".
func procKB(file, name string) float64 {
	raw, err := os.ReadFile(file)
	if err != nil {
		return 0
	}
	for line := range strings.Lines(string(raw)) {
		if f := strings.Fields(line); len(f) > 1 && f[0] == name {
			n, _ := strconv.ParseFloat(f[1], 64)
			return n
		}
	}
	return 0
}

// meter measures how busy the machine was between two readings.
type meter struct{ busy, total float64 }

func (m *meter) read() float64 {
	raw, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0
	}
	line, _, _ := strings.Cut(string(raw), "\n")
	f := strings.Fields(line) // cpu user nice system idle iowait irq softirq steal …
	if len(f) < 9 || f[0] != "cpu" {
		return 0
	}
	var now meter
	for i, x := range f[1:9] {
		n, _ := strconv.ParseFloat(x, 64)
		now.total += n
		if i != 3 && i != 4 {
			now.busy += n
		}
	}
	before := *m
	*m = now
	if before.total == 0 || now.total <= before.total {
		return 0
	}
	return 100 * (now.busy - before.busy) / (now.total - before.total)
}
