package scheduler

import "errors"

// CapacityCost is an assumption-based estimate, not a cloud bill.
type CapacityCost struct {
    ActiveNodes int
    HourlyMicros uint64
}

// EstimateCost uses a uniform per-active-node hourly price in microcurrency units.
func EstimateCost(result Result, hourlyMicros uint64) (CapacityCost, error) {
    count := Summarize(result).ActiveNodes
    if hourlyMicros == 0 {
        return CapacityCost{}, errors.New("hourly price must be positive")
    }
    if count > 0 && hourlyMicros > ^uint64(0)/uint64(count) {
        return CapacityCost{}, errors.New("cost overflow")
    }
    return CapacityCost{count, uint64(count)*hourlyMicros}, nil
}


// ScenarioCost retains placement outcomes so cheaper but incomplete scenarios are visible.
type ScenarioCost struct {
    Cost CapacityCost
    Placed int
    Pending int
}

type CostComparison struct {
    BinPack ScenarioCost
    Spread ScenarioCost
}

// CompareCost uses the same workload and price assumption for both strategies.
func CompareCost(nodes []Node, jobs []Prioritized, hourlyMicros uint64) (CostComparison, error) {
    bin, err := SchedulePriority(nodes, jobs, BinPack)
    if err != nil { return CostComparison{}, err }
    spread, err := SchedulePriority(nodes, jobs, Spread)
    if err != nil { return CostComparison{}, err }
    a, err := EstimateCost(bin, hourlyMicros)
    if err != nil { return CostComparison{}, err }
    b, err := EstimateCost(spread, hourlyMicros)
    if err != nil { return CostComparison{}, err }
    return CostComparison{
        BinPack: ScenarioCost{a, len(bin.Placements), len(bin.Pending)},
        Spread: ScenarioCost{b, len(spread.Placements), len(spread.Pending)},
    }, nil
}
