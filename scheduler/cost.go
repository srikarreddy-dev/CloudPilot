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
