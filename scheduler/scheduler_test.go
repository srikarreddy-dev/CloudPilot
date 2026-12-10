package scheduler

import "testing"

func TestBinPackAndSpread(t *testing.T) {
	nodes := []Node{{ID:"a", CPUCores:8, MemoryMiB:8192}, {ID:"b", CPUCores:8, MemoryMiB:8192}}
	workloads := []Workload{{ID:"one", CPUCores:2, MemoryMiB:2048}, {ID:"two", CPUCores:2, MemoryMiB:2048}}
	bin, err := Schedule(nodes, workloads, BinPack)
	if err != nil { t.Fatal(err) }
	if bin.Placements[0].NodeID != "a" || bin.Placements[1].NodeID != "a" { t.Fatalf("binpack placements: %+v", bin.Placements) }
	spread, err := Schedule(nodes, workloads, Spread)
	if err != nil { t.Fatal(err) }
	if spread.Placements[0].NodeID == spread.Placements[1].NodeID { t.Fatalf("spread did not distribute: %+v", spread.Placements) }
}

func TestPendingWhenNoNodeFits(t *testing.T) {
	result, err := Schedule([]Node{{ID:"small", CPUCores:1, MemoryMiB:512}}, []Workload{{ID:"large", CPUCores:2, MemoryMiB:1024}}, BinPack)
	if err != nil { t.Fatal(err) }
	if len(result.Pending) != 1 || len(result.Placements) != 0 { t.Fatalf("unexpected result: %+v", result) }
}

func TestInputValidationAndNoMutation(t *testing.T) {
	nodes := []Node{{ID:"a", CPUCores:4, MemoryMiB:4096}}
	_, err := Schedule(nodes, []Workload{{ID:"bad", CPUCores:0, MemoryMiB:1}}, BinPack)
	if err == nil { t.Fatal("expected invalid workload") }
	if nodes[0].UsedCPU != 0 { t.Fatal("input nodes were mutated") }
	_, err = Schedule([]Node{{ID:"a", CPUCores:1, MemoryMiB:1}, {ID:"a", CPUCores:1, MemoryMiB:1}}, nil, BinPack)
	if err == nil { t.Fatal("expected duplicate node rejection") }
	_, err = Schedule(nil, nil, Strategy("random"))
	if err == nil { t.Fatal("expected unknown strategy rejection") }
}

func TestNoOvercommit(t *testing.T) {
	nodes := []Node{{ID:"a", CPUCores:4, MemoryMiB:4096}}
	workloads := []Workload{{ID:"1", CPUCores:3, MemoryMiB:3000}, {ID:"2", CPUCores:2, MemoryMiB:1000}}
	result, err := Schedule(nodes, workloads, BinPack)
	if err != nil { t.Fatal(err) }
	if result.Nodes[0].UsedCPU > result.Nodes[0].CPUCores || result.Nodes[0].UsedMemoryMiB > result.Nodes[0].MemoryMiB { t.Fatal("resource overcommit") }
	if len(result.Pending) != 1 { t.Fatalf("expected one pending workload: %+v", result) }
}

func TestRequiredLabelsAndAntiAffinity(t *testing.T) {
	nodes := []Node{
		{ID:"a", CPUCores:8, MemoryMiB:8192, Labels:map[string]string{"zone":"east","disk":"ssd"}},
		{ID:"b", CPUCores:8, MemoryMiB:8192, Labels:map[string]string{"zone":"west","disk":"ssd"}},
	}
	workloads := []Workload{
		{ID:"api-1", CPUCores:1, MemoryMiB:512, RequiredLabels:map[string]string{"zone":"east"}, AntiAffinityGroup:"api"},
		{ID:"api-2", CPUCores:1, MemoryMiB:512, RequiredLabels:map[string]string{"zone":"east"}, AntiAffinityGroup:"api"},
		{ID:"db", CPUCores:1, MemoryMiB:512, RequiredLabels:map[string]string{"disk":"hdd"}},
	}
	result, err := Schedule(nodes, workloads, BinPack)
	if err != nil { t.Fatal(err) }
	if len(result.Placements) != 1 || len(result.Pending) != 2 { t.Fatalf("unexpected constrained placement: %+v", result) }
	if result.Pending[0].Reason == "" { t.Fatal("pending reason should be explicit") }
}
