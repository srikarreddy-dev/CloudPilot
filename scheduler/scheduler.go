package scheduler

import (
	"errors"
	"fmt"
	"sort"
)

type Node struct {
	ID string
	CPUCores int64
	MemoryMiB int64
	UsedCPU int64
	UsedMemoryMiB int64
	Labels map[string]string
}

type Workload struct {
	ID string
	CPUCores int64
	MemoryMiB int64
	RequiredLabels map[string]string
	AntiAffinityGroup string
}

type Placement struct {
	WorkloadID string
	NodeID string
}

type Pending struct {
	WorkloadID string
	Reason string
}

type Result struct {
	Placements []Placement
	Pending []Pending
	Nodes []Node
}

type Strategy string

const (
	BinPack Strategy = "binpack"
	Spread Strategy = "spread"
)

func labelsMatch(node Node, required map[string]string) bool {
	for key, value := range required {
		if actual,ok:=node.Labels[key];!ok||actual!=value { return false }
	}
	return true
}

func Schedule(nodes []Node, workloads []Workload, strategy Strategy) (Result, error) {
	if strategy != BinPack && strategy != Spread { return Result{}, fmt.Errorf("unknown strategy %q", strategy) }
	copies := append([]Node(nil), nodes...)
	seenNodes := map[string]bool{}
	for i, n := range copies {
		if n.ID == "" || seenNodes[n.ID] { return Result{}, errors.New("node IDs must be non-empty and unique") }
		seenNodes[n.ID] = true
		if n.CPUCores <= 0 || n.MemoryMiB <= 0 || n.UsedCPU < 0 || n.UsedMemoryMiB < 0 || n.UsedCPU > n.CPUCores || n.UsedMemoryMiB > n.MemoryMiB {
			return Result{}, fmt.Errorf("node %s has invalid capacity or usage", n.ID)
		}
		copies[i] = n
	}
	seenWorkloads := map[string]bool{}
	groups := make([]map[string]bool, len(copies))
	for i := range groups { groups[i] = make(map[string]bool) }
	result := Result{Nodes: copies}
	for _, workload := range workloads {
		if workload.ID == "" || seenWorkloads[workload.ID] { return Result{}, errors.New("workload IDs must be non-empty and unique") }
		seenWorkloads[workload.ID] = true
		if workload.CPUCores <= 0 || workload.MemoryMiB <= 0 { return Result{}, fmt.Errorf("workload %s has non-positive resource request", workload.ID) }
		best := -1
		bestScore := 0.0
		constraintCandidate := false
		for i, node := range result.Nodes {
			if !labelsMatch(node, workload.RequiredLabels) { continue }
			if workload.AntiAffinityGroup != "" && groups[i][workload.AntiAffinityGroup] { continue }
			constraintCandidate = true
			if workload.CPUCores > node.CPUCores-node.UsedCPU || workload.MemoryMiB > node.MemoryMiB-node.UsedMemoryMiB { continue }
			cpu := float64(node.UsedCPU+workload.CPUCores) / float64(node.CPUCores)
			mem := float64(node.UsedMemoryMiB+workload.MemoryMiB) / float64(node.MemoryMiB)
			score := cpu + mem
			if best < 0 || (strategy == BinPack && score > bestScore) || (strategy == Spread && score < bestScore) ||
				(score == bestScore && node.ID < result.Nodes[best].ID) {
				best, bestScore = i, score
			}
		}
		if best < 0 {
			reason := "no node has sufficient remaining CPU and memory"
			if !constraintCandidate { reason = "no node satisfies required labels and anti-affinity constraints" }
			result.Pending = append(result.Pending, Pending{WorkloadID: workload.ID, Reason: reason})
			continue
		}
		result.Nodes[best].UsedCPU += workload.CPUCores
		result.Nodes[best].UsedMemoryMiB += workload.MemoryMiB
		if workload.AntiAffinityGroup != "" { groups[best][workload.AntiAffinityGroup] = true }
		result.Placements = append(result.Placements, Placement{WorkloadID: workload.ID, NodeID: result.Nodes[best].ID})
	}
	sort.Slice(result.Placements, func(i, j int) bool { return result.Placements[i].WorkloadID < result.Placements[j].WorkloadID })
	sort.Slice(result.Pending, func(i, j int) bool { return result.Pending[i].WorkloadID < result.Pending[j].WorkloadID })
	sort.Slice(result.Nodes, func(i, j int) bool { return result.Nodes[i].ID < result.Nodes[j].ID })
	return result, nil
}
