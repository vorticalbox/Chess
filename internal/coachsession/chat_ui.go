package coachsession

import "encoding/json"

func marshalPlanCoachUI(planID, level string) (string, error) {
	raw, err := json.Marshal(map[string]any{
		"kind":    "plan_coach",
		"level":   level,
		"plan_id": planID,
	})
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func marshalPlanChatUI() (string, error) {
	raw, err := json.Marshal(map[string]any{
		"kind": "plan_chat",
	})
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func marshalSocraticHintUI(level int, reveal bool) (string, error) {
	raw, err := json.Marshal(map[string]any{
		"kind":   "socratic_hint",
		"level":  level,
		"reveal": reveal,
	})
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func coachUIActionKind(uiJSON string) string {
	if uiJSON == "" || uiJSON == "[]" {
		return ""
	}
	var obj struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal([]byte(uiJSON), &obj); err != nil {
		return ""
	}
	return obj.Kind
}