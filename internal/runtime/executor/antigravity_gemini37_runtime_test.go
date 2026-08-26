package executor

import (
	"encoding/json"
	"testing"

	"github.com/tidwall/gjson"
)

func TestBuildRequestGemini37UsesTieredRuntimeAndExplicitEffort(t *testing.T) {
	payload := []byte(`{
		"request": {
			"contents": [{"role": "user", "parts": [{"text": "hello"}]}],
			"generationConfig": {"thinkingConfig": {"thinkingLevel": "low"}}
		}
	}`)
	body := buildRequestBodyFromRawPayload(t, "gemini-3.7-flash-high", payload)
	raw, errMarshal := json.Marshal(body)
	if errMarshal != nil {
		t.Fatalf("marshal request body: %v", errMarshal)
	}

	if got := gjson.GetBytes(raw, "model").String(); got != "gemini-3.7-flash-tiered" {
		t.Fatalf("upstream model = %q, want gemini-3.7-flash-tiered; body=%s", got, raw)
	}
	if got := gjson.GetBytes(raw, "request.generationConfig.thinkingConfig.thinkingLevel").String(); got != "low" {
		t.Fatalf("thinkingLevel = %q, want low; body=%s", got, raw)
	}
}
