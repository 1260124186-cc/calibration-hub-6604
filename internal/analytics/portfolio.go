package analytics

import "sort"

type Portfolio struct {
	TotalPlans       int            `json:"total_plans"`
	PriorityCounts   map[string]int `json:"priority_counts"`
	ActionCounts     map[string]int `json:"action_counts"`
	HighestPriority  string         `json:"highest_priority"`
	MostCommonAction string         `json:"most_common_action"`
}

func CompilePortfolio(recommendations []Recommendation) Portfolio {
	portfolio := Portfolio{TotalPlans: len(recommendations), PriorityCounts: map[string]int{}, ActionCounts: map[string]int{}, HighestPriority: "low"}
	for _, recommendation := range recommendations {
		portfolio.PriorityCounts[recommendation.Priority]++
		portfolio.ActionCounts[recommendation.Action]++
		if priorityRank(recommendation.Priority) > priorityRank(portfolio.HighestPriority) {
			portfolio.HighestPriority = recommendation.Priority
		}
	}
	portfolio.MostCommonAction = mostCommon(portfolio.ActionCounts)
	return portfolio
}

func priorityRank(priority string) int {
	switch priority {
	case "high":
		return 3
	case "normal":
		return 2
	case "low":
		return 1
	default:
		return 0
	}
}

func mostCommon(counts map[string]int) string {
	if len(counts) == 0 {
		return ""
	}
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	selected := keys[0]
	for _, key := range keys[1:] {
		if counts[key] > counts[selected] {
			selected = key
		}
	}
	return selected
}
