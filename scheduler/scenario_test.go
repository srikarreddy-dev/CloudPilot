package scheduler
import "testing"
func TestPriorityAndFailure(t *testing.T){
 nodes:=[]Node{{ID:"a",CPUCores:2,MemoryMiB:2},{ID:"b",CPUCores:2,MemoryMiB:2}}
 jobs:=[]Prioritized{{Workload:Workload{ID:"low",CPUCores:2,MemoryMiB:2},Priority:1},{Workload:Workload{ID:"high",CPUCores:2,MemoryMiB:2},Priority:10}}
 normal,err:=SchedulePriority(nodes,jobs,BinPack);if err!=nil||len(normal.Placements)!=2{t.Fatal(normal,err)}
 failed,err:=SimulateFailure(nodes,jobs,map[string]bool{"a":true},BinPack)
 if err!=nil||len(failed.Placements)!=1||failed.Placements[0].WorkloadID!="high"||failed.Placements[0].NodeID!="b"||len(failed.Pending)!=1{t.Fatal(failed,err)}
 if jobs[0].Workload.ID!="low"||nodes[0].UsedCPU!=0{t.Fatal("mutated inputs")}
}
