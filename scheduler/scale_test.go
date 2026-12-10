package scheduler
import "testing"
func TestScaleOut(t *testing.T){
 nodes:=[]Node{{ID:"a",CPUCores:2,MemoryMiB:4}}
 jobs:=[]Prioritized{{Workload:Workload{ID:"a",CPUCores:2,MemoryMiB:4},Priority:2},{Workload:Workload{ID:"b",CPUCores:2,MemoryMiB:4},Priority:1}}
 result,err:=ScaleOut(nodes,jobs,Node{CPUCores:2,MemoryMiB:4},2,BinPack)
 if err!=nil||len(result.AddedNodes)!=1||len(result.Result.Pending)!=0{t.Fatal(result,err)}
 if nodes[0].UsedCPU!=0{t.Fatal("mutated inputs")}
 result,err=ScaleOut(nil,jobs,Node{CPUCores:1,MemoryMiB:4},3,Spread)
 if err!=nil||len(result.AddedNodes)!=0||len(result.Result.Pending)!=2{t.Fatal(result,err)}
}
