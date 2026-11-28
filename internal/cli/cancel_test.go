package cli

import (
	"strings"
	"testing"

	"github.com/RL-Charles/sherpa/internal/model"
)

func TestCancelRequiresReason(t *testing.T) {
	s := project(t)
	err := shp(t, "agent:claude", "cancel", "T-0001")
	if err == nil || !strings.Contains(err.Error(), "reason") {
		t.Fatalf("cancel without reason should fail: %v", err)
	}
	if got := get(t, s, "T-0001"); got.Status == model.Cancelled {
		t.Fatalf("status should not change on refused cancel")
	}
}

func TestAgentCancelsTicketWithReason(t *testing.T) {
	s := project(t)
	mustShp(t, "agent:claude", "cancel", "T-0001", "--reason", "superseded by Universe v2")
	got := get(t, s, "T-0001")
	if got.Status != model.Cancelled {
		t.Fatalf("status = %s, want cancelled", got.Status)
	}
	if got.CancelReason != "superseded by Universe v2" {
		t.Fatalf("cancel_reason = %q, want %q", got.CancelReason, "superseded by Universe v2")
	}
	if !strings.Contains(got.Now, "superseded by Universe v2") {
		t.Fatalf("now = %q, want reason included", got.Now)
	}
}

func TestOnlyHumansCancelStories(t *testing.T) {
	s := project(t)
	err := shp(t, "agent:claude", "cancel", "S-001", "-m", "obsolete")
	if err == nil || !strings.Contains(err.Error(), "human") {
		t.Fatalf("agent should not cancel a story: %v", err)
	}
	mustShp(t, "human:charles", "cancel", "S-001", "-m", "obsolete")
	if got := get(t, s, "S-001"); got.Status != model.Cancelled {
		t.Fatalf("human should cancel story, got %s", got.Status)
	}
}

func TestParseStatusCancelledAliases(t *testing.T) {
	for _, raw := range []string{"cancelled", "canceled", "CANCELLED"} {
		st, err := model.ParseStatus(raw)
		if err != nil || st != model.Cancelled {
			t.Fatalf("ParseStatus(%q) = (%q, %v), want (cancelled, nil)", raw, st, err)
		}
	}
}
