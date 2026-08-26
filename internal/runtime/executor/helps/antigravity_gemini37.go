package helps

import (
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const antigravityGemini37TieredRuntime = "gemini-3.7-flash-tiered"

// NormalizeAntigravityGemini37Request maps Gemini 3.7 Flash logical and
// compatibility model IDs to the single tiered Antigravity runtime. Explicit
// thinking configuration wins; legacy low/medium/high IDs only provide a
// default when the request does not already select an effort.
func NormalizeAntigravityGemini37Request(modelName string, payload []byte) (string, []byte) {
	modelID := strings.ToLower(strings.TrimSpace(modelName))
	impliedLevel := ""
	switch modelID {
	case "gemini-3.7-flash", antigravityGemini37TieredRuntime:
	case "gemini-3.7-flash-low":
		impliedLevel = "low"
	case "gemini-3.7-flash-medium":
		impliedLevel = "medium"
	case "gemini-3.7-flash-high":
		impliedLevel = "high"
	default:
		return modelName, payload
	}

	thinkingPath := "request.generationConfig.thinkingConfig"
	levelPath := thinkingPath + ".thinkingLevel"
	budgetPath := thinkingPath + ".thinkingBudget"
	level := gjson.GetBytes(payload, levelPath)
	budget := gjson.GetBytes(payload, budgetPath)

	// Gemini 3.7 tiered uses level-based thinking. Omit the legacy dynamic
	// budget sentinel so the upstream runtime can apply its native default.
	if budget.Exists() && budget.Type == gjson.Number && budget.Int() == -1 {
		payload, _ = sjson.DeleteBytes(payload, budgetPath)
		budget = gjson.Result{}
	}

	if impliedLevel != "" && !level.Exists() && !budget.Exists() {
		payload, _ = sjson.SetBytes(payload, levelPath, impliedLevel)
	}

	return antigravityGemini37TieredRuntime, payload
}
