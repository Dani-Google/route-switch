package gateway

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/goodput-dev/route-switch/internal/utils"
)

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	utils.InitLogger(utils.LoggerConfig{Level: utils.LevelInfo, Output: &buf, JSONFormat: true})
	t.Cleanup(func() {
		utils.InitLogger(utils.LoggerConfig{Level: utils.LevelInfo, Output: os.Stdout, JSONFormat: true})
	})
	return &buf
}

func TestLogChatCompletion_Success(t *testing.T) {
	buf := captureLog(t)
	c := &PromptCombination{ID: "support-mini", TemplateID: "support-reply", Provider: "simllm", Model: "gpt-4o-mini"}
	logChatCompletion(c, http.StatusOK, 123*time.Millisecond, false, 21, 46, 0.0002, nil)

	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("log line is not JSON: %v: %q", err, buf.String())
	}
	want := map[string]any{
		"level": "INFO", "msg": "chat_completion", "combination": "support-mini",
		"template_id": "support-reply", "provider": "simllm", "model": "gpt-4o-mini",
		"status": float64(200), "latency_ms": float64(123), "stream": false,
		"input_tokens": float64(21), "output_tokens": float64(46),
	}
	for k, v := range want {
		if line[k] != v {
			t.Errorf("%s = %v, want %v", k, line[k], v)
		}
	}
	if _, ok := line["error"]; ok {
		t.Error("success line must not carry an error")
	}
}

func TestLogChatCompletion_Error(t *testing.T) {
	buf := captureLog(t)
	c := &PromptCombination{ID: "support-4o", Provider: "simllm", Model: "gpt-4o"}
	logChatCompletion(c, http.StatusInternalServerError, time.Second, true, 0, 0, 0, errors.New("upstream returned HTTP 429"))

	out := buf.String()
	for _, s := range []string{`"level":"WARN"`, `"msg":"chat_completion"`, `"status":500`, `"error":"upstream returned HTTP 429"`, `"stream":true`} {
		if !strings.Contains(out, s) {
			t.Errorf("missing %s in %s", s, out)
		}
	}
}
