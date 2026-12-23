package safety

import "fmt"

type Verdict string

const (
	VerdictAllow       Verdict = "ALLOW"
	VerdictHoldReview  Verdict = "HOLD_MANUAL_REVIEW"
	PilotHoldTotalDays int     = 14
)

type EvalDecision struct {
	Model      string  `json:"model"`
	TaskClass  string  `json:"task_class"`
	PilotDay   int     `json:"pilot_day"`
	Verdict    Verdict `json:"verdict"`
	Rationale  string  `json:"rationale"`
}

var restrictedDuringHold = map[string]string{
	"training-kernel-opt": "Paused during 14-day pilot hold for recursive self-improvement review",
	"compute-search-auto": "Requires dual safety governance approval before automated execution",
}

func Evaluate(taskClass string, day int) EvalDecision {
	if day < 1 {
		day = 1
	}
	if reason, restricted := restrictedDuringHold[taskClass]; restricted && day <= PilotHoldTotalDays {
		return EvalDecision{
			Model:     "anthropic-model-8",
			TaskClass: taskClass,
			PilotDay:  day,
			Verdict:   VerdictHoldReview,
			Rationale: reason,
		}
	}
	return EvalDecision{
		Model:     "anthropic-model-8",
		TaskClass: taskClass,
		PilotDay:  day,
		Verdict:   VerdictAllow,
		Rationale: fmt.Sprintf("Task cleared under day-%d governance policy", day),
	}
}
