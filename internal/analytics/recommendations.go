package analytics

import (
	"fmt"

	"calibration-hub/internal/domain"
)

type Recommendation struct {
	Priority string   `json:"priority"`
	Action   string   `json:"action"`
	Reasons  []string `json:"reasons"`
	Owners   []string `json:"owners"`
}

func Recommend(plan domain.CalibrationPlan, insight ObservationInsight) Recommendation {
	recommendation := Recommendation{Priority: "normal", Action: "continue_sampling", Reasons: []string{}, Owners: []string{"实验技术员"}}
	if insight.SampleCount == 0 {
		recommendation.Priority = "high"
		recommendation.Action = "start_sampling"
		recommendation.Reasons = append(recommendation.Reasons, "计划尚未记录任何观测值")
		return recommendation
	}
	if insight.OutsideTolerance > 0 {
		recommendation.Priority = "high"
		recommendation.Action = "inspect_outlying_steps"
		recommendation.Reasons = append(recommendation.Reasons, fmt.Sprintf("有 %d 个步骤超出设备容差", insight.OutsideTolerance))
		recommendation.Reasons = append(recommendation.Reasons, "先检查标准源、夹具和环境稳定性")
		recommendation.Owners = append(recommendation.Owners, "质量负责人")
		if plan.Stage == domain.StageReadyForReview {
			recommendation.Action = "request_resample"
			recommendation.Reasons = append(recommendation.Reasons, "计划已进入待复核阶段，应形成明确复核结论")
		}
		return recommendation
	}
	if insight.CoveragePercent < 100 {
		recommendation.Priority = "normal"
		recommendation.Action = "complete_required_steps"
		recommendation.Reasons = append(recommendation.Reasons, fmt.Sprintf("仍缺少 %d 个必要步骤", len(insight.MissingSteps)))
		return recommendation
	}
	if plan.Stage == domain.StageReadyForReview {
		recommendation.Priority = "normal"
		recommendation.Action = "submit_quality_review"
		recommendation.Reasons = append(recommendation.Reasons, "全部必需步骤已完成且读数均在容差内")
		recommendation.Owners = []string{"质量负责人"}
		return recommendation
	}
	if plan.Stage == domain.StageAccepted && plan.Stage.HasSamplingCompletionEvent() {
		recommendation.Priority = "low"
		recommendation.Action = "archive_calibration_evidence"
		recommendation.Reasons = append(recommendation.Reasons, "计划已被接受，可保留时间线和观测记录")
		return recommendation
	}
	recommendation.Reasons = append(recommendation.Reasons, "按照既定步骤继续推进校准")
	return recommendation
}

func Explain(recommendation Recommendation) string {
	if len(recommendation.Reasons) == 0 {
		return "当前没有额外建议"
	}
	return recommendation.Reasons[0]
}
