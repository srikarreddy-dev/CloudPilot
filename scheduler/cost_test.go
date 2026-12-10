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


func TestCompareCost(t *testing.T) {
    nodes := []Node{{ID:"a", CPUCores:4, MemoryMiB:4}, {ID:"b", CPUCores:4, MemoryMiB:4}}
    jobs := []Prioritized{
        {Workload:Workload{ID:"x", CPUCores:1, MemoryMiB:1}},
        {Workload:Workload{ID:"y", CPUCores:1, MemoryMiB:1}},
    }
    got, err := CompareCost(nodes, jobs, 100)
    if err != nil || got.BinPack.Placed != 2 || got.Spread.Placed != 2 {
        t.Fatalf("invalid comparison: %+v %v", got, err)
    }
    if got.BinPack.Cost.HourlyMicros != 100 || got.Spread.Cost.HourlyMicros != 200 {
        t.Fatalf("unexpected costs: %+v", got)
    }
    if nodes[0].UsedCPU != 0 || jobs[0].Workload.ID != "x" {t.Fatal("mutated inputs")}
    if _, err := CompareCost(nodes, jobs, 0); err == nil {t.Fatal("accepted zero price")}
}


func TestScenarioProfile(t *testing.T) {
    nodes := []Node{{ID:"a", CPUCores:4, MemoryMiB:4}, {ID:"b", CPUCores:4, MemoryMiB:4}}
    jobs := []Prioritized{
        {Workload:Workload{ID:"x", CPUCores:1, MemoryMiB:1}},
        {Workload:Workload{ID:"y", CPUCores:1, MemoryMiB:1}},
    }
    profile := ScenarioProfile{SchemaVersion:1, Revision:2, HourlyMicros:100, MaxHourlyMicros:100, MaxPending:0}
    report, err := ReviewScenario(nodes, jobs, profile)
    if err != nil || !report.BinPackPassed || report.SpreadPassed {t.Fatal(report,err)}
    profile.MaxHourlyMicros=200
    report,err=ReviewScenario(nodes,jobs,profile)
    if err!=nil||!report.BinPackPassed||!report.SpreadPassed {t.Fatal(report,err)}
    profile.Revision=0
    if _,err:=ReviewScenario(nodes,jobs,profile);err==nil {t.Fatal("invalid revision accepted")}
}


func TestScenarioEvidence(t *testing.T) {
    nodes := []Node{{ID:"a", CPUCores:4, MemoryMiB:4}, {ID:"b", CPUCores:4, MemoryMiB:4}}
    jobs := []Prioritized{{Workload:Workload{ID:"x", CPUCores:1, MemoryMiB:1}}}
    profile := ScenarioProfile{SchemaVersion:1, Revision:2, HourlyMicros:100, MaxHourlyMicros:200}
    _, digest, err := ScenarioEvidence(nodes,jobs,profile)
    if err!=nil||len(digest)!=64 {t.Fatal(digest,err)}
    _, same, err := ScenarioEvidence(nodes,jobs,profile)
    if err!=nil||same!=digest {t.Fatal(same,err)}
    jobs[0].Workload.ID="y"
    _, changed, err := ScenarioEvidence(nodes,jobs,profile)
    if err!=nil||changed==digest {t.Fatal(changed,err)}
}
