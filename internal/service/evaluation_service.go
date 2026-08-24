package service

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"
	"strconv"
	"strings"
	"time"

	"featureflag/internal/model"
	"featureflag/pkg/idgen"
)

func (s *Service) CreateEvaluation(input model.Evaluation) (*model.Evaluation, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	e := &model.Evaluation{
		ID:          idgen.Hex(),
		FlagID:      input.FlagID,
		TargetKey:   input.TargetKey,
		Matched:     input.Matched,
		Result:      input.Result,
		RuleID:      input.RuleID,
		EvaluatedAt: now,
		CreatedAt:   now,
	}
	if err := s.store.CreateEvaluation(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) GetEvaluation(id string) (*model.Evaluation, error) {
	return s.store.GetEvaluation(id)
}

func (s *Service) ListEvaluations(filter model.EvaluationFilter, page, size int) ([]*model.Evaluation, int, error) {
	all := s.store.ListEvaluations()
	matched := make([]*model.Evaluation, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Evaluation{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

type EvaluateResult struct {
	FlagID    string `json:"flag_id"`
	TargetKey string `json:"target_key"`
	Matched   bool   `json:"matched"`
	Result    string `json:"result"`
	RuleID    string `json:"rule_id,omitempty"`
}

func (s *Service) Evaluate(flagID, targetKey string) (*EvaluateResult, error) {
	flag, err := s.store.GetFlag(flagID)
	if err != nil {
		return nil, err
	}
	if flag.Status != model.FlagActive {
		return nil, model.NewValidationError("flag", "开关未激活")
	}

	allRules := s.store.ListRules()
	var flagRules []*model.Rule
	for _, r := range allRules {
		if r.FlagID == flagID && r.Status == model.RuleActive {
			flagRules = append(flagRules, r)
		}
	}
	sort.Slice(flagRules, func(i, j int) bool {
		return flagRules[i].Priority > flagRules[j].Priority
	})

	var matchedRule *model.Rule
	for _, r := range flagRules {
		if s.matchRule(r, targetKey) {
			matchedRule = r
			break
		}
	}

	res := &EvaluateResult{
		FlagID:    flagID,
		TargetKey: targetKey,
		Matched:   matchedRule != nil,
	}
	if matchedRule != nil {
		res.RuleID = matchedRule.ID
		res.Result = matchedRule.TargetValue
	} else {
		res.Result = flag.DefaultValue
	}

	_ = s.store.CreateEvaluation(&model.Evaluation{
		ID:          idgen.Hex(),
		FlagID:      flagID,
		TargetKey:   targetKey,
		Matched:     res.Matched,
		Result:      res.Result,
		RuleID:      res.RuleID,
		EvaluatedAt: time.Now().UTC(),
		CreatedAt:   time.Now().UTC(),
	})
	return res, nil
}

func (s *Service) matchRule(r *model.Rule, targetKey string) bool {
	switch r.TargetType {
	case model.RuleTargetPercentage:
		return s.matchPercentage(r.TargetValue, targetKey)
	case model.RuleTargetUser:
		return s.matchValue(r.Operator, r.TargetValue, targetKey)
	case model.RuleTargetGroup:
		g, err := s.store.GetGroupByName(r.TargetValue)
		if err != nil {
			return false
		}
		return g.HasMember(targetKey)
	}
	return false
}

func (s *Service) matchPercentage(percentStr, targetKey string) bool {
	p, err := strconv.ParseFloat(strings.TrimSpace(percentStr), 64)
	if err != nil || p < 0 || p > 100 {
		return false
	}
	h := sha256.Sum256([]byte(targetKey))
	v := binary.BigEndian.Uint64(h[:8])
	return float64(v%10000) < p*100
}

func (s *Service) matchValue(op, expected, actual string) bool {
	switch op {
	case model.RuleOpEq:
		return actual == expected
	case model.RuleOpNe:
		return actual != expected
	case model.RuleOpIn:
		for _, v := range strings.Split(expected, ",") {
			if strings.TrimSpace(v) == actual {
				return true
			}
		}
		return false
	case model.RuleOpNotIn:
		for _, v := range strings.Split(expected, ",") {
			if strings.TrimSpace(v) == actual {
				return false
			}
		}
		return true
	case model.RuleOpGte:
		a, err1 := strconv.ParseFloat(actual, 64)
		e, err2 := strconv.ParseFloat(expected, 64)
		if err1 != nil || err2 != nil {
			return actual >= expected
		}
		return a >= e
	case model.RuleOpLte:
		a, err1 := strconv.ParseFloat(actual, 64)
		e, err2 := strconv.ParseFloat(expected, 64)
		if err1 != nil || err2 != nil {
			return actual <= expected
		}
		return a <= e
	}
	return false
}

func (s *Service) EvaluateFlagByKey(key, targetKey string) (*EvaluateResult, error) {
	flag, err := s.store.GetFlagByKey(key)
	if err != nil {
		return nil, err
	}
	return s.Evaluate(flag.ID, targetKey)
}
