package scheduler
import("testing";"fmt")
func TestAdmissionOnlyLowerPriority(t *testing.T){
 nodes:=[]Node{{ID:"n",CPUCores:4,MemoryMiB:8}}
 job:=func(id string,p int)Prioritized{return Prioritized{Workload:Workload{ID:id,CPUCores:2,MemoryMiB:4},Priority:p}}
 running:=[]Running{{Job:job("low",1),NodeID:"n"},{Job:job("high",5),NodeID:"n"}}
 got,err:=Admit(nodes,running,job("new",3));if err!=nil||!got.Admitted||len(got.Evicted)!=1||got.Evicted[0]!="low"{t.Fatal(got,err)}
 got,err=Admit(nodes,running,job("new",1));if err!=nil||got.Admitted{t.Fatal(got,err)}
 if nodes[0].UsedCPU!=0||running[0].Job.Workload.ID!="low"{t.Fatal("mutated")}
}
func TestComparisonAndAbsentLabel(t *testing.T){
 nodes:=[]Node{{ID:"a",CPUCores:8,MemoryMiB:8},{ID:"b",CPUCores:8,MemoryMiB:8}}
 jobs:=[]Prioritized{{Workload:Workload{ID:"one",CPUCores:2,MemoryMiB:2}},{Workload:Workload{ID:"two",CPUCores:2,MemoryMiB:2}}}
 r,err:=Compare(nodes,jobs);if err!=nil||r.BinPack.ActiveNodes!=1||r.Spread.ActiveNodes!=2||r.BinPack.CPUFraction!=.25{t.Fatal(r,err)}
 jobs[0].Workload.RequiredLabels=map[string]string{"missing":""}
 r,err=Compare(nodes,jobs);if err!=nil||r.BinPack.Pending!=1{t.Fatal(r,err)}
}
func BenchmarkCompare(b *testing.B){
 nodes:=make([]Node,100);for i:=range nodes{nodes[i]=Node{ID:fmt.Sprint(i),CPUCores:16,MemoryMiB:64}}
 jobs:=make([]Prioritized,500);for i:=range jobs{jobs[i]=Prioritized{Workload:Workload{ID:fmt.Sprint(i),CPUCores:1,MemoryMiB:2},Priority:i%10}}
 b.ResetTimer();for i:=0;i<b.N;i++{if _,err:=Compare(nodes,jobs);err!=nil{b.Fatal(err)}}
}
