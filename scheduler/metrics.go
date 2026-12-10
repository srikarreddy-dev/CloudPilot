package scheduler

type Utilization struct {
 Placed int
 Pending int
 ActiveNodes int
 CPUFraction float64
 MemoryFraction float64
}
func Summarize(result Result)Utilization{
 m:=Utilization{Placed:len(result.Placements),Pending:len(result.Pending)}
 var cpu,mem,usedCPU,usedMem float64
 for _,n:=range result.Nodes{
  cpu+=float64(n.CPUCores);mem+=float64(n.MemoryMiB);usedCPU+=float64(n.UsedCPU);usedMem+=float64(n.UsedMemoryMiB)
  if n.UsedCPU>0||n.UsedMemoryMiB>0{m.ActiveNodes++}
 }
 if cpu>0{m.CPUFraction=usedCPU/cpu};if mem>0{m.MemoryFraction=usedMem/mem};return m
}
type Comparison struct{BinPack,Spread Utilization}
func Compare(nodes []Node,jobs []Prioritized)(Comparison,error){
 a,err:=SchedulePriority(nodes,jobs,BinPack);if err!=nil{return Comparison{},err}
 b,err:=SchedulePriority(nodes,jobs,Spread);if err!=nil{return Comparison{},err}
 return Comparison{Summarize(a),Summarize(b)},nil
}
