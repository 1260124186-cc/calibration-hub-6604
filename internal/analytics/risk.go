package analytics

import "sort"

import "calibration-hub/internal/domain"

type RiskAssessment struct {
	Level      string   `json:"level"`
	Score      int      `json:"score"`
	Factors    []string `json:"factors"`
	EscalateTo []string `json:"escalate_to"`
}

func (assessment RiskAssessment) NeedsImmediateAction() bool {
	return assessment.Level == "critical" || assessment.Level == "high"
}

func (assessment RiskAssessment) Summary() string {
	contacts := assessment.EscalationContactCount()
	if assessment.NeedsImmediateAction() {
		if contacts > 1 {
			return "需要立即协调多个责任角色"
		}
		return "需要立即协调质量和设备维护人员"
	}
	if assessment.Level == "medium" {
		return "在下一个实验窗口前完成补充检查"
	}
	return "按常规校准节奏继续跟进"
}

func (assessment RiskAssessment) EscalationContactCount() int {
	return len(assessment.EscalateTo)
}

func AssessRisk(insight ObservationInsight, recommendation Recommendation) RiskAssessment {
	assessment := RiskAssessment{Level: "low", Factors: []string{}, EscalateTo: []string{}}
	if insight.SampleCount == 0 {
		assessment.Score += 35
		assessment.Factors = append(assessment.Factors, "尚未形成任何观测证据")
	}
	if insight.CoveragePercent < 100 {
		assessment.Score += (100 - insight.CoveragePercent) / 4
		assessment.Factors = append(assessment.Factors, "必要步骤尚未全部完成")
	}
	if insight.OutsideTolerance > 0 {
		assessment.Score += insight.OutsideTolerance * 25
		assessment.Factors = append(assessment.Factors, "存在超出设备容差的观测")
	}
	if insight.Stage == domain.StageAccepted && insight.OutsideTolerance > 0 {
		assessment.Score += 10
		assessment.Factors = append(assessment.Factors, "已接受计划出现历史超容差观测")
	}
	if insight.Trend == "mixed_drift" {
		assessment.Score += 15
		assessment.Factors = append(assessment.Factors, "偏差方向不一致，可能存在环境或夹具波动")
	}
	if recommendation.Priority == "high" {
		assessment.Score += 10
		assessment.Factors = append(assessment.Factors, "当前建议要求优先处理")
	}
	if assessment.Score > 100 {
		assessment.Score = 100
	}
	assessment.Level = riskLevel(assessment.Score)
	assessment.EscalateTo = escalationTargets(assessment.Level, recommendation)
	sort.Strings(assessment.Factors)
	sort.Strings(assessment.EscalateTo)
	return assessment
}

func riskLevel(score int) string {
	if score >= 70 {
		return "critical"
	}
	if score >= 40 {
		return "high"
	}
	if score >= 20 {
		return "medium"
	}
	return "low"
}

func escalationTargets(level string, recommendation Recommendation) []string {
	targets := append([]string(nil), recommendation.Owners...)
	if level == "critical" || level == "high" {
		targets = append(targets, "实验主管")
	}
	if level == "critical" {
		targets = append(targets, "设备维护专员")
	}
	unique := map[string]bool{}
	result := []string{}
	for _, target := range targets {
		if target != "" && !unique[target] {
			unique[target] = true
			result = append(result, target)
		}
	}
	return result
}
