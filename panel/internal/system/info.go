package system

import (
	"os"
	"strconv"
	"strings"
	"sync"
)

// Monitor reads Linux host telemetry from /proc and /sys.
type Monitor struct {
	cpuLock   sync.Mutex
	lastTotal uint64
	lastIdle  uint64
}

// Info returns memory, CPU temperature, uptime, and incremental CPU utilization.
func (mon *Monitor) Info() map[string]any {
	m := map[string]any{}
	if b, e := os.ReadFile("/proc/meminfo"); e == nil {
		v := map[string]int64{}
		for _, line := range strings.Split(string(b), "\n") {
			f := strings.Fields(line)
			if len(f) >= 2 {
				n, _ := strconv.ParseInt(f[1], 10, 64)
				v[strings.TrimSuffix(f[0], ":")] = n
			}
		}
		if v["MemTotal"] > 0 && v["MemAvailable"] > 0 {
			m["memoryTotal"] = v["MemTotal"] / 1024
			m["memoryUsed"] = (v["MemTotal"] - v["MemAvailable"]) / 1024
		}
	}
	if b, e := os.ReadFile("/sys/class/thermal/thermal_zone0/temp"); e == nil {
		if n, e := strconv.ParseFloat(strings.TrimSpace(string(b)), 64); e == nil {
			m["temperature"] = n / 1000
		}
	}
	if b, e := os.ReadFile("/proc/uptime"); e == nil {
		f := strings.Fields(string(b))
		if len(f) > 0 {
			if n, e := strconv.ParseFloat(f[0], 64); e == nil {
				m["uptime"] = int64(n)
			}
		}
	}
	mon.cpuLock.Lock()
	defer mon.cpuLock.Unlock()
	if b, e := os.ReadFile("/proc/stat"); e == nil {
		f := strings.Fields(strings.SplitN(string(b), "\n", 2)[0])
		if len(f) >= 9 {
			var total, idle uint64
			for i := 1; i <= 8; i++ {
				n, _ := strconv.ParseUint(f[i], 10, 64)
				total += n
				if i == 4 || i == 5 {
					idle += n
				}
			}
			if mon.lastTotal > 0 && total > mon.lastTotal && idle >= mon.lastIdle && idle-mon.lastIdle <= total-mon.lastTotal {
				m["cpu"] = 100 * float64((total-mon.lastTotal)-(idle-mon.lastIdle)) / float64(total-mon.lastTotal)
			}
			mon.lastTotal, mon.lastIdle = total, idle
		}
	}
	return m
}
