package chat

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestClaudeToolLoop(t *testing.T) {
	var calls atomic.Int32
	var second map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "test-key" || r.Header.Get("anthropic-version") != anthropicVersion {
			t.Errorf("missing auth/version headers")
		}
		body, _ := io.ReadAll(r.Body)
		n := calls.Add(1)
		if n == 1 {
			var req map[string]any
			_ = json.Unmarshal(body, &req)
			if req["model"] != "claude-haiku-5-5" || len(req["tools"].([]any)) != 4 {
				t.Errorf("unexpected first request: %s", body)
			}
			_, _ = io.WriteString(w, `{"stop_reason":"tool_use","content":[
				{"type":"thinking","thinking":"","signature":"sig-123"},
				{"type":"tool_use","id":"toolu_1","name":"track_order","input":{"ref":"MZO-BAD","phone":"123"}}]}`)
			return
		}
		_ = json.Unmarshal(body, &second)
		_, _ = io.WriteString(w, `{"stop_reason":"end_turn","content":[{"type":"text","text":"I couldn't find that order."}]}`)
	}))
	defer srv.Close()

	c := NewClaude("test-key", "claude-haiku-5-5", &KB{})
	c.url = srv.URL
	text, err := c.Reply(t.Context(), []ChatMessage{{Role: "assistant", Content: "Hi!"}, {Role: "user", Content: "Where is MZO-BAD?"}})
	if err != nil {
		t.Fatal(err)
	}
	if text != "I couldn't find that order." || calls.Load() != 2 {
		t.Fatalf("text=%q calls=%d", text, calls.Load())
	}
	msgs := second["messages"].([]any)
	if len(msgs) != 3 || msgs[0].(map[string]any)["role"] != "user" {
		t.Fatalf("leading assistant turn should be dropped and tool turns appended: %v", msgs)
	}
	asst, _ := json.Marshal(msgs[1])
	if !strings.Contains(string(asst), `"signature":"sig-123"`) {
		t.Fatalf("assistant content (thinking block) must be passed back unchanged: %s", asst)
	}
	res, _ := json.Marshal(msgs[2])
	if !strings.Contains(string(res), `"tool_use_id":"toolu_1"`) || !strings.Contains(string(res), `found`) {
		t.Fatalf("tool_result missing: %s", res)
	}
}

func TestClaudeErrorsFallBack(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"error":{"message":"prompt contents here"}}`)
	}))
	defer srv.Close()
	c := NewClaude("k", "m", &KB{})
	c.url = srv.URL
	_, err := c.Reply(t.Context(), []ChatMessage{{Role: "user", Content: "hi"}})
	if err == nil || strings.Contains(err.Error(), "prompt contents") {
		t.Fatalf("want status-only error, got %v", err)
	}
	if NewClaude("", "m", &KB{}) != nil {
		t.Fatal("no key must mean no Claude client")
	}
}
