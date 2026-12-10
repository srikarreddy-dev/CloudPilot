package scheduler

import "testing"

func TestCapacityCost(t *testing.T) {
    r := Result{Nodes: []Node{{CPUCores: 4, MemoryMiB: 1024, UsedCPU: 1}, {CPUCores: 4, MemoryMiB: 1024}}}
    got, err := EstimateCost(r, 250000)
    if err != nil || got.ActiveNodes != 1 || got.HourlyMicros != 250000 {
        t.Fatalf("unexpected estimate: %+v %v", got, err)
    }
    if _, err := EstimateCost(r, 0); err == nil {
        t.Fatal("zero price accepted")
    }
}
