package app

import (
	"fmt"
	"strings"
	"testing"
)

func TestAutoCompactMessagesKeepsSystemAndRecentHistory(t *testing.T) {
	messages := []map[string]interface{}{
		{"role": "system", "content": "Keep this system instruction."},
	}
	for i := 0; i < 12; i++ {
		messages = append(messages,
			map[string]interface{}{"role": "user", "content": fmt.Sprintf("old turn %02d %s", i, strings.Repeat("x", 70000))},
			map[string]interface{}{"role": "assistant", "content": fmt.Sprintf("answer %02d %s", i, strings.Repeat("y", 70000))},
		)
	}
	messages = append(messages, map[string]interface{}{"role": "user", "content": "latest request"})

	compacted := autoCompactMessages(messages, nil, nil)
	if len(compacted) >= len(messages) {
		t.Fatalf("expected old turns to be compacted: %d >= %d", len(compacted), len(messages))
	}
	if got := getStr(compacted[0], "content"); got != "Keep this system instruction." {
		t.Fatalf("system instruction was not preserved: %q", got)
	}
	if got := latestUserMessage(compacted); got != "latest request" {
		t.Fatalf("latest request was not preserved: %q", got)
	}
	if !strings.Contains(buildPrompt(compacted, nil, nil), compactedHistoryNotice) {
		t.Fatal("compaction notice missing")
	}
	if got := len(buildPrompt(compacted, nil, nil)); got > autoCompactPromptLimit() {
		t.Fatalf("compacted prompt still exceeds safe size: %d", got)
	}
}

func TestAutoCompactMessagesLeavesSingleOversizedMessage(t *testing.T) {
	messages := []map[string]interface{}{
		{"role": "user", "content": strings.Repeat("z", defaultAutoCompactPromptBytes+1)},
	}
	if got := autoCompactMessages(messages, nil, nil); len(got) != 1 || getStr(got[0], "content") != getStr(messages[0], "content") {
		t.Fatal("single oversized message should be handled by existing length checks")
	}
}
