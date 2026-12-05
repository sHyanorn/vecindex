package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/sHyanorn/vecindex/bench/ann"
)

// machine prints what a slot records about the machine. It reads files and
// runs powercfg.exe /getactivescheme, which only reads, where WSL can.
func machine(args []string) error {
	rec := map[string]any{"time": ann.Now(), "go": runtime.Version(), "goarch": runtime.GOARCH, "logical_cpus": runtime.NumCPU()}
	if b, err := os.ReadFile("/proc/version"); err == nil {
		rec["kernel"] = strings.TrimSpace(string(b))
	}
	if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for l := range strings.Lines(string(b)) {
			k, v, _ := strings.Cut(l, ":")
			k, v = strings.TrimSpace(k), strings.TrimSpace(v)
			if k == "model name" && rec["cpu"] == nil {
				rec["cpu"] = v
			}
			if k == "flags" && rec["simd"] == nil {
				var simd []string
				for _, f := range strings.Fields(v) {
					if f == "avx2" || f == "fma" || f == "avx_vnni" || strings.HasPrefix(f, "avx512") {
						simd = append(simd, f)
					}
				}
				rec["simd"] = simd
			}
		}
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		for l := range strings.Lines(string(b)) {
			if v, ok := strings.CutPrefix(l, "MemTotal:"); ok {
				rec["mem_total"] = strings.TrimSpace(v)
			}
		}
	}
	if out, err := exec.Command("powercfg.exe", "/getactivescheme").Output(); err == nil {
		rec["power_scheme"] = strings.TrimSpace(string(out))
	}
	rec["cpus_allowed"] = ann.AllowedCPUs()
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(rec)
}
