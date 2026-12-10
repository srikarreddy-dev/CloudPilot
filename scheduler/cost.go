package scheduler

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "errors"
)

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


// ScenarioProfile uses the same explicit price and limits for both strategies.
type ScenarioProfile struct {
    SchemaVersion int
    Revision int
    HourlyMicros uint64
    MaxHourlyMicros uint64
    MaxPending int
}

type ScenarioReview struct {
    Profile ScenarioProfile
    Comparison CostComparison
    BinPackPassed bool
    SpreadPassed bool
}

func ReviewScenario(nodes []Node, jobs []Prioritized, profile ScenarioProfile) (ScenarioReview, error) {
    if profile.SchemaVersion != 1 || profile.Revision < 1 || profile.HourlyMicros == 0 ||
        profile.MaxPending < 0 {
        return ScenarioReview{}, errors.New("invalid scenario profile")
    }
    comparison, err := CompareCost(nodes, jobs, profile.HourlyMicros)
    if err != nil { return ScenarioReview{}, err }
    passes := func(s ScenarioCost) bool {
        return s.Cost.HourlyMicros <= profile.MaxHourlyMicros && s.Pending <= profile.MaxPending
    }
    return ScenarioReview{profile, comparison, passes(comparison.BinPack), passes(comparison.Spread)}, nil
}


// ScenarioEvidence binds ordered inputs and simulated outcomes to a local digest.
func ScenarioEvidence(nodes []Node, jobs []Prioritized, profile ScenarioProfile) (ScenarioReview, string, error) {
    review, err := ReviewScenario(nodes, jobs, profile)
    if err != nil { return ScenarioReview{}, "", err }
    raw, err := json.Marshal(struct {
        SchemaVersion int
        Nodes []Node
        Jobs []Prioritized
        Review ScenarioReview
    }{1, nodes, jobs, review})
    if err != nil { return ScenarioReview{}, "", err }
    digest := sha256.Sum256(raw)
    return review, hex.EncodeToString(digest[:]), nil
}
