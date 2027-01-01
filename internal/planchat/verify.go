package planchat

import (
	"strings"

	"github.com/vorticalbox/chess/internal/plancoach"
)

// VerifyPlanChatOutput checks plan-chat coach prose against live board grounding,
// optional active plan facts, optional chat-line facts, and withheld best-move rules.
func VerifyPlanChatOutput(liveFEN string, activePlanFacts, chatLineFacts *plancoach.PlanCoachFacts, allowAnswer bool, text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return []string{"empty coaching text"}
	}
	var errs []string
	errs = append(errs, plancoach.VerifyPlanChatGrounding(liveFEN, activePlanFacts, chatLineFacts, text)...)
	if !allowAnswer {
		if activePlanFacts != nil {
			errs = append(errs, plancoach.VerifyBetterMoveLeak(*activePlanFacts, text)...)
		}
		if chatLineFacts != nil {
			errs = append(errs, plancoach.VerifyBetterMoveLeak(*chatLineFacts, text)...)
		}
	}
	return errs
}