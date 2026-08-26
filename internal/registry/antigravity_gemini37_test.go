package registry

import "testing"

func TestWithAntigravityBuiltinsIncludesGemini37LogicalAndCompatibilityModels(t *testing.T) {
	models := WithAntigravityBuiltins(nil)
	want := map[string]bool{
		"gemini-3.7-flash":        false,
		"gemini-3.7-flash-tiered": false,
		"gemini-3.7-flash-low":    false,
		"gemini-3.7-flash-medium": false,
		"gemini-3.7-flash-high":   false,
	}

	for _, model := range models {
		if model == nil {
			continue
		}
		if _, ok := want[model.ID]; !ok {
			continue
		}
		want[model.ID] = true
		if model.Thinking == nil {
			t.Fatalf("%s has no thinking metadata", model.ID)
		}
		if got := model.Thinking.Levels; len(got) != 3 || got[0] != "low" || got[1] != "medium" || got[2] != "high" {
			t.Fatalf("%s thinking levels = %v, want [low medium high]", model.ID, got)
		}
	}

	for id, found := range want {
		if !found {
			t.Errorf("missing Antigravity builtin %s", id)
		}
	}
}
