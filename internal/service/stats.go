package service

import (
	"sort"
	"time"

	"featureflag/internal/model"
)

type OverviewStats struct {
	FlagTotal        int            `json:"flag_total"`
	FlagStatusCounts map[string]int `json:"flag_status_counts"`
	RuleTotal        int            `json:"rule_total"`
	EvalTotal        int            `json:"eval_total"`
	EvalMatchRate    float64        `json:"eval_match_rate"`
}

func (s *Service) OverviewStats() (*OverviewStats, error) {
	flags := s.store.ListFlags()
	rules := s.store.ListRules()
	evals := s.store.ListEvaluations()

	statusCounts := map[string]int{
		model.FlagActive:   0,
		model.FlagInactive: 0,
		model.FlagArchived: 0,
	}
	for _, f := range flags {
		statusCounts[f.Status]++
	}

	matched := 0
	for _, e := range evals {
		if e.Matched {
			matched++
		}
	}
	matchRate := 0.0
	if len(evals) > 0 {
		matchRate = float64(matched) / float64(len(evals)) * 100
	}

	return &OverviewStats{
		FlagTotal:        len(flags),
		FlagStatusCounts: statusCounts,
		RuleTotal:        len(rules),
		EvalTotal:        len(evals),
		EvalMatchRate:    matchRate,
	}, nil
}

type ChangeRecentItem struct {
	FlagID string `json:"flag_id"`
	Count  int    `json:"count"`
}

func (s *Service) ChangesRecent(n int) ([]*ChangeRecentItem, error) {
	all := s.store.ListChangeLogs()
	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	if n > len(all) {
		n = len(all)
	}
	recent := all[:n]

	counts := make(map[string]int)
	for _, c := range recent {
		counts[c.FlagID]++
	}

	var items []*ChangeRecentItem
	for flagID, count := range counts {
		items = append(items, &ChangeRecentItem{FlagID: flagID, Count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Count > items[j].Count
	})
	return items, nil
}

type FlagEvalSummary struct {
	FlagID     string    `json:"flag_id"`
	FlagKey    string    `json:"flag_key"`
	EvalCount  int       `json:"eval_count"`
	MatchCount int       `json:"match_count"`
	MatchRate  float64   `json:"match_rate"`
	LastEvalAt time.Time `json:"last_eval_at"`
}

func (s *Service) FlagEvalSummaries() ([]*FlagEvalSummary, error) {
	flags := s.store.ListFlags()
	evals := s.store.ListEvaluations()

	flagMap := make(map[string]*model.Flag)
	for _, f := range flags {
		flagMap[f.ID] = f
	}

	summaryMap := make(map[string]*FlagEvalSummary)
	for _, e := range evals {
		sum, ok := summaryMap[e.FlagID]
		if !ok {
			f := flagMap[e.FlagID]
			key := ""
			if f != nil {
				key = f.Key
			}
			sum = &FlagEvalSummary{FlagID: e.FlagID, FlagKey: key}
			summaryMap[e.FlagID] = sum
		}
		sum.EvalCount++
		if e.Matched {
			sum.MatchCount++
		}
		if e.EvaluatedAt.After(sum.LastEvalAt) {
			sum.LastEvalAt = e.EvaluatedAt
		}
	}

	var list []*FlagEvalSummary
	for _, sum := range summaryMap {
		if sum.EvalCount > 0 {
			sum.MatchRate = float64(sum.MatchCount) / float64(sum.EvalCount) * 100
		}
		list = append(list, sum)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].EvalCount > list[j].EvalCount
	})
	return list, nil
}
