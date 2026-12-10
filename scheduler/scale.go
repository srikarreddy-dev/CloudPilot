package scheduler

import (
 "errors"
 "fmt"
)

type ScaleResult struct {
 Result Result
 AddedNodes []string
}

// ScaleOut recomputes placement from the supplied baseline on each iteration.
func ScaleOut(nodes []Node, jobs []Prioritized, template Node, maxAdded int, strategy Strategy)(ScaleResult,error){
 if maxAdded<0||maxAdded>1000||template.CPUCores<=0||template.MemoryMiB<=0||template.UsedCPU!=0||template.UsedMemoryMiB!=0{return ScaleResult{},errors.New("invalid scale configuration")}
 working:=append([]Node(nil),nodes...)
 ids:=map[string]bool{}
 for _,n:=range nodes{ids[n.ID]=true}
 result:=ScaleResult{}
 for i:=0;;i++{
  placement,err:=SchedulePriority(working,jobs,strategy)
  if err!=nil{return ScaleResult{},err}
  result.Result=placement
  if len(placement.Pending)==0||i==maxAdded{return result,nil}
  // Stop when no pending workload could fit a new node even in isolation.
  pending:=map[string]bool{}
  for _,p:=range placement.Pending{pending[p.WorkloadID]=true}
  possible:=false
  for _,job:=range jobs{
   w:=job.Workload
   if pending[w.ID]&&w.CPUCores<=template.CPUCores&&w.MemoryMiB<=template.MemoryMiB&&labelsMatch(template,w.RequiredLabels){possible=true;break}
  }
  if !possible{return result,nil}
  n:=template
  for suffix:=i;;suffix++{n.ID=fmt.Sprintf("scale-%d",suffix);if !ids[n.ID]{break}}
  ids[n.ID]=true
  working=append(working,n)
  result.AddedNodes=append(result.AddedNodes,n.ID)
 }
}
