package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/srikarreddy-dev/CloudPilot/scheduler"
)

func main() {
	nodes := []scheduler.Node{{ID:"node-a", CPUCores:8, MemoryMiB:16384}, {ID:"node-b", CPUCores:8, MemoryMiB:16384}}
	workloads := []scheduler.Workload{{ID:"api-1", CPUCores:2, MemoryMiB:2048}, {ID:"worker-1", CPUCores:2, MemoryMiB:4096}, {ID:"db-1", CPUCores:4, MemoryMiB:8192}}
	result, err := scheduler.Schedule(nodes, workloads, scheduler.BinPack)
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil { os.Exit(1) }
}
