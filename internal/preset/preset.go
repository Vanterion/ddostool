// Cr. Vanterion
package preset

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

type Preset struct {
	Name          string
	Threads       int
	Batch         int
	Sndbuf        int
	PayloadSize   int
	PoolSize      int
	FloodWorkers  int
	FloodPerProxy int
	PreflightConc int
	H2Threads     int
	H2Streams     int
}

var Current Preset

var presets = map[string]Preset{
	"save": {Name: "save", Threads: 4, Batch: 64, Sndbuf: 8 << 20, PayloadSize: 1200,
		PoolSize: 32, FloodWorkers: 4000, FloodPerProxy: 5, PreflightConc: 1000,
		H2Threads: 10, H2Streams: 100},
	"mid": {Name: "mid", Threads: 0, Batch: 128, Sndbuf: 16 << 20, PayloadSize: 1400,
		PoolSize: 64, FloodWorkers: 15000, FloodPerProxy: 8, PreflightConc: 3000,
		H2Threads: 20, H2Streams: 150},
	"high": {Name: "high", Threads: -2, Batch: 256, Sndbuf: 32 << 20, PayloadSize: 1472,
		PoolSize: 128, FloodWorkers: 30000, FloodPerProxy: 12, PreflightConc: 6000,
		H2Threads: 50, H2Streams: 200},
	"final": {Name: "final", Threads: -3, Batch: 512, Sndbuf: 64 << 20, PayloadSize: 1472,
		PoolSize: 256, FloodWorkers: 60000, FloodPerProxy: 20, PreflightConc: 12000,
		H2Threads: 100, H2Streams: 300},
	"super": {Name: "super", Threads: -4, Batch: 1024, Sndbuf: 128 << 20, PayloadSize: 1472,
		PoolSize: 512, FloodWorkers: 100000, FloodPerProxy: 40, PreflightConc: 24000,
		H2Threads: 200, H2Streams: 500},
	"ultra": {Name: "ultra", Threads: -8, Batch: 1024, Sndbuf: 512 << 20, PayloadSize: 1472,
		PoolSize: 512, FloodWorkers: 200000, FloodPerProxy: 100, PreflightConc: 50000,
		H2Threads: 400, H2Streams: 1000},
}

func Init() Preset { Set("mid"); return Current }

func Set(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "medium":
		name = "mid"
	case "max":
		name = "final"
	case "40tbps":
		name = "ultra"
	}
	p, ok := presets[name]
	if !ok {
		return false
	}
	cpu := runtime.NumCPU()
	ram := totalRAMMB()

	switch p.Name {
	case "ultra":
		if cpu < 16 || ram < 24000 {
			fmt.Printf("[!] ultra on %dc/%dGB (rec: 16c/24GB) — proceeding anyway\n", cpu, ram)
		}
	case "super":
		if cpu < 8 || ram < 7500 {
			fmt.Printf("[!] super on %dc/%dGB (rec: 8c/8GB) — proceeding anyway\n", cpu, ram)
		}
	}

	if p.Threads == 0 {
		p.Threads = cpu
	} else if p.Threads < 0 {
		p.Threads = cpu * -p.Threads
		if p.Threads > 256 {
			p.Threads = 256
		}
	}
	Current = p
	return true
}

func totalRAMMB() int {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 4096
	}
	defer f.Close()
	buf := make([]byte, 4096)
	n, _ := f.Read(buf)
	for _, l := range strings.Split(string(buf[:n]), "\n") {
		if strings.HasPrefix(l, "MemTotal:") {
			var kb int
			fmt.Sscanf(l, "MemTotal: %d kB", &kb)
			return kb / 1024
		}
	}
	return 4096
}

func (p Preset) String() string {
	return fmt.Sprintf("%s | threads=%d batch=%d sndbuf=%dMB payload=%dB flood=%d h2=%dt×%ds",
		p.Name, p.Threads, p.Batch, p.Sndbuf>>20, p.PayloadSize,
		p.FloodWorkers, p.H2Threads, p.H2Streams)
}
