package scheduler
import "sort"

type Prioritized struct {
 Workload Workload
 Priority int
}

func SchedulePriority(nodes []Node, workloads []Prioritized, strategy Strategy)(Result,error){
 ordered:=append([]Prioritized(nil),workloads...)
 sort.SliceStable(ordered,func(i,j int)bool{
  if ordered[i].Priority!=ordered[j].Priority{return ordered[i].Priority>ordered[j].Priority}
  return ordered[i].Workload.ID<ordered[j].Workload.ID
 })
 plain:=make([]Workload,len(ordered))
 for i,w:=range ordered {plain[i]=w.Workload}
 return Schedule(nodes,plain,strategy)
}

func SimulateFailure(nodes []Node, workloads []Prioritized, failed map[string]bool, strategy Strategy)(Result,error){
 survivors:=make([]Node,0,len(nodes))
 for _,n:=range nodes {if !failed[n.ID]{survivors=append(survivors,n)}}
 return SchedulePriority(survivors,workloads,strategy)
}
