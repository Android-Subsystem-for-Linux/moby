package daemon

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/sys/unix"
)

var systemCPUUsageState struct {
	mu      sync.Mutex
	inited  bool
	prevNs  int64
	usageNs uint64
}

// getSystemCPUUsage returns the monotonic CPU time of the online CPUs and
// their number. Apps cannot read /proc/stat on android. Its total counts
// every tick of every online CPU, busy or idle, so integrating the monotonic
// time elapsed between samples times the online CPU count advances
// monotonically across CPU hotplug without jumping across suspend, and the CPU
// percentage only uses the difference between two samples.
func getSystemCPUUsage() (cpuUsage uint64, cpuNum uint32, _ error) {
	online, err := os.ReadFile("/sys/devices/system/cpu/online")
	if err != nil {
		return 0, 0, err
	}
	for _, cpus := range strings.Split(strings.TrimSpace(string(online)), ",") {
		first, last, isRange := strings.Cut(cpus, "-")
		if !isRange {
			last = first
		}
		low, err := strconv.ParseUint(first, 10, 32)
		if err != nil {
			return 0, 0, fmt.Errorf("parsing online CPUs %q: %w", online, err)
		}
		high, err := strconv.ParseUint(last, 10, 32)
		if err != nil {
			return 0, 0, fmt.Errorf("parsing online CPUs %q: %w", online, err)
		}
		cpuNum += uint32(high - low + 1)
	}

	systemCPUUsageState.mu.Lock()
	defer systemCPUUsageState.mu.Unlock()

	var now unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_MONOTONIC, &now); err != nil {
		return 0, 0, err
	}
	nowNs := now.Nano()
	if !systemCPUUsageState.inited {
		systemCPUUsageState.inited = true
		systemCPUUsageState.prevNs = nowNs
		if nowNs > 0 {
			systemCPUUsageState.usageNs = uint64(nowNs) * uint64(cpuNum)
		}
	} else if nowNs > systemCPUUsageState.prevNs {
		systemCPUUsageState.usageNs += uint64(nowNs-systemCPUUsageState.prevNs) * uint64(cpuNum)
		systemCPUUsageState.prevNs = nowNs
	}
	return systemCPUUsageState.usageNs, cpuNum, nil
}
