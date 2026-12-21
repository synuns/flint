package ops

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestNudgeNoPendingExhortation(t *testing.T) {
	t.Run("Stop JSON 지시문", func(t *testing.T) {
		t.Setenv("FLINT_CONFIG_DIR", t.TempDir())
		if err := WriteTypedMarker(MarkerKindDistill, "s-1", "compact"); err != nil {
			t.Fatalf("distill 마커 오류: %v", err)
		}
		cap := &counterCaptureV{}
		f := &fakeStore{queryFn: cap.fn}
		var out bytes.Buffer
		stdin := `{"hook_event_name":"Stop","session_id":"s-1","stop_hook_active":false}`
		if code := RunNudge(context.Background(), f, nil, strings.NewReader(stdin), &out); code != 0 {
			t.Fatalf("exit=%d, want 0", code)
		}
		var got struct {
			HookSpecificOutput struct {
				HookEventName     string `json:"hookEventName"`
				AdditionalContext string `json:"additionalContext"`
			} `json:"hookSpecificOutput"`
		}
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("유효 JSON 아님 %q: %v", out.String(), err)
		}
		if got.HookSpecificOutput.HookEventName != "Stop" {
			t.Errorf("hookEventName=%q, want Stop", got.HookSpecificOutput.HookEventName)
		}
		if !strings.Contains(got.HookSpecificOutput.AdditionalContext, "flint nudge") {
			t.Errorf("additionalContext=%q, 지시문 누락", got.HookSpecificOutput.AdditionalContext)
		}
		if got := cap.sum("fired_nudge_distill"); got != 1 {
			t.Errorf("fired_nudge_distill 증분=%d, want 1", got)
		}
	})
	t.Run("SessionStart 무발화", func(t *testing.T) {
		t.Setenv("FLINT_CONFIG_DIR", t.TempDir())
		if err := WriteTypedMarker(MarkerKindDistill, "s-1", "compact"); err != nil {
			t.Fatalf("distill 마커 오류: %v", err)
		}
		cap := &counterCaptureV{}
		f := &fakeStore{queryFn: cap.fn}
		var out bytes.Buffer
		stdin := `{"hook_event_name":"SessionStart","session_id":"s-1"}`
		if code := RunNudge(context.Background(), f, nil, strings.NewReader(stdin), &out); code != 0 {
			t.Fatalf("exit=%d, want 0", code)
		}
		if out.String() != "" {
			t.Fatalf("out=%q, want 무출력(증류 안내·read 힌트·리밋 문구 전부 폐지)", out.String())
		}
		if got := cap.sum("fired_nudge_distill"); got != 0 {
			t.Errorf("fired_nudge_distill 증분=%d, want 0", got)
		}
	})
}

func TestNudgeOtherMarkersUnchanged(t *testing.T) {
	t.Run("recall Stop 무발화·마커 불변", func(t *testing.T) {
		t.Setenv("FLINT_CONFIG_DIR", t.TempDir())
		if err := WriteTypedMarker(MarkerKindRecall, "s-1", NudgeReasonRecall); err != nil {
			t.Fatalf("recall 마커 오류: %v", err)
		}
		cap := &counterCaptureV{}
		f := &fakeStore{queryFn: cap.fn}
		var out bytes.Buffer
		stdin := `{"hook_event_name":"Stop","session_id":"s-1","stop_hook_active":false}`
		if code := RunNudge(context.Background(), f, nil, strings.NewReader(stdin), &out); code != 0 {
			t.Fatalf("exit=%d, want 0", code)
		}
		if out.String() != "" {
			t.Fatalf("out=%q, want 무출력(recall은 SessionStart 전용)", out.String())
		}
		if _, err := os.Stat(RecallMarkerFile()); err != nil {
			t.Fatalf("recall 마커가 Stop에서 소진됨: %v", err)
		}
	})
	t.Run("recall SessionStart 발화·소진·카운터", func(t *testing.T) {
		t.Setenv("FLINT_CONFIG_DIR", t.TempDir())
		if err := WriteTypedMarker(MarkerKindRecall, "s-1", NudgeReasonRecall); err != nil {
			t.Fatalf("recall 마커 오류: %v", err)
		}
		cap := &counterCaptureV{}
		f := &fakeStore{queryFn: cap.fn}
		var out bytes.Buffer
		stdin := `{"hook_event_name":"SessionStart","session_id":"s-1"}`
		if code := RunNudge(context.Background(), f, nil, strings.NewReader(stdin), &out); code != 0 {
			t.Fatalf("exit=%d, want 0", code)
		}
		if strings.TrimSpace(out.String()) != NudgeRecallStartLine {
			t.Fatalf("out=%q, want recall 문구", out.String())
		}
		if _, err := os.Stat(RecallMarkerFile()); !os.IsNotExist(err) {
			t.Fatalf("recall 마커 미소진: %v", err)
		}
		if got := cap.sum("fired_nudge_recall"); got != 1 {
			t.Errorf("fired_nudge_recall 증분=%d, want 1", got)
		}
	})
}
