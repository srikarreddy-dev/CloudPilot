package scheduler

import (
 "errors"
 "sort"
)

type Running struct {
 Job Prioritized
 NodeID string
}
type Admission struct {
 Admitted bool
 NodeID string
 Evicted []string
 Reason string
}

// Admit simulates one arrival against fixed placements. Only lower-priority jobs
// may be removed; other jobs are never moved. No actual workloads are changed.
func Admit(nodes []Node, running []Running, incoming Prioritized)(Admission,error){
 if _,err:=Schedule(nodes,nil,BinPack);err!=nil{return Admission{},err}
 if incoming.Workload.ID==""||incoming.Workload.CPUCores<=0||incoming.Workload.MemoryMiB<=0{return Admission{},errors.New("invalid incoming job")}
 byNode:=map[string]Node{}
 for _,n:=range nodes{byNode[n.ID]=n}
 ids:=map[string]bool{incoming.Workload.ID:true}
 groups:=map[string][]Running{}
 for _,r:=range running{
  if _,ok:=byNode[r.NodeID];!ok||ids[r.Job.Workload.ID]{return Admission{},errors.New("unknown node or duplicate job")}
  ids[r.Job.Workload.ID]=true
  groups[r.NodeID]=append(groups[r.NodeID],r)
 }
 best:=Admission{Reason:"no feasible node without evicting equal/higher priority jobs"}
 for _,n:=range nodes{
  placed:=groups[n.ID]
  list:=make([]Workload,0,len(placed))
  for _,r:=range placed{list=append(list,r.Job.Workload)}
  current,err:=Schedule([]Node{n},list,BinPack)
  if err!=nil{return Admission{},err}
  if len(current.Pending)>0{return Admission{},errors.New("invalid existing placement")}
  if !labelsMatch(n,incoming.Workload.RequiredLabels){continue}
  victims:=append([]Running(nil),placed...)
  sort.Slice(victims,func(i,j int)bool{if victims[i].Job.Priority!=victims[j].Job.Priority{return victims[i].Job.Priority<victims[j].Job.Priority};return victims[i].Job.Workload.ID<victims[j].Job.Workload.ID})
  removed:=map[string]bool{}
  var evicted []string
  for {
   list=list[:0]
   for _,r:=range placed{if !removed[r.Job.Workload.ID]{list=append(list,r.Job.Workload)}}
   list=append(list,incoming.Workload)
   test,err:=Schedule([]Node{n},list,BinPack);if err!=nil{return Admission{},err}
   if len(test.Pending)==0{
    sort.Strings(evicted)
    if !best.Admitted||len(evicted)<len(best.Evicted)||(len(evicted)==len(best.Evicted)&&n.ID<best.NodeID){
     best=Admission{Admitted:true,NodeID:n.ID,Evicted:evicted}
    }
    break
   }
   found:=false
   for _,r:=range victims{
    if r.Job.Priority>=incoming.Priority{break}
    if !removed[r.Job.Workload.ID]{removed[r.Job.Workload.ID]=true;evicted=append(evicted,r.Job.Workload.ID);found=true;break}
   }
   if !found{break}
  }
 }
 return best,nil
}
