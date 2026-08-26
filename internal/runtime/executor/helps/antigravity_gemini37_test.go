package helps

import (
	"testing"

	"github.com/tidwall/gjson"
)

func TestNormalizeAntigravityGemini37Request(t *testing.T) {
	tests := []struct {
		name       string
		model      string
		payload    string
		wantModel  string
		wantLevel  string
		wantBudget bool
	}{
		{name: "canonical uses tiered runtime", model: "gemini-3.7-flash", payload: `{}`, wantModel: antigravityGemini37TieredRuntime},
		{name: "tiered remains tiered", model: antigravityGemini37TieredRuntime, payload: `{}`, wantModel: antigravityGemini37TieredRuntime},
		{name: "legacy low supplies default", model: "gemini-3.7-flash-low", payload: `{}`, wantModel: antigravityGemini37TieredRuntime, wantLevel: "low"},
		{name: "legacy medium supplies default", model: "gemini-3.7-flash-medium", payload: `{}`, wantModel: antigravityGemini37TieredRuntime, wantLevel: "medium"},
		{name: "legacy high supplies default", model: "gemini-3.7-flash-high", payload: `{}`, wantModel: antigravityGemini37TieredRuntime, wantLevel: "high"},
		{name: "explicit effort wins over alias", model: "gemini-3.7-flash-high", payload: `{"request":{"generationConfig":{"thinkingConfig":{"thinkingLevel":"low"}}}}`, wantModel: antigravityGemini37TieredRuntime, wantLevel: "low"},
		{name: "explicit budget is preserved", model: "gemini-3.7-flash-high", payload: `{"request":{"generationConfig":{"thinkingConfig":{"thinkingBudget":2048}}}}`, wantModel: antigravityGemini37TieredRuntime, wantBudget: true},
		{name: "auto budget is omitted", model: "gemini-3.7-flash-tiered", payload: `{"request":{"generationConfig":{"thinkingConfig":{"thinkingBudget":-1}}}}`, wantModel: antigravityGemini37TieredRuntime},
		{name: "other model is untouched", model: "gemini-3.6-flash-high", payload: `{"request":{"generationConfig":{"thinkingConfig":{"thinkingBudget":-1}}}}`, wantModel: "gemini-3.6-flash-high", wantBudget: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model, payload := NormalizeAntigravityGemini37Request(tt.model, []byte(tt.payload))
			if model != tt.wantModel {
				t.Fatalf("model = %q, want %q", model, tt.wantModel)
			}
			if got := gjson.GetBytes(payload, "request.generationConfig.thinkingConfig.thinkingLevel").String(); got != tt.wantLevel {
				t.Fatalf("thinkingLevel = %q, want %q; payload=%s", got, tt.wantLevel, payload)
			}
			if got := gjson.GetBytes(payload, "request.generationConfig.thinkingConfig.thinkingBudget").Exists(); got != tt.wantBudget {
				t.Fatalf("thinkingBudget exists = %v, want %v; payload=%s", got, tt.wantBudget, payload)
			}
		})
	}
}
