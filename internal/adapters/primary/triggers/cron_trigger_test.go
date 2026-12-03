package triggers

import (
	"context"
	"testing"
)

func TestCronTriggerRestartReplacesJob(t *testing.T) {
	trigger := NewCronTrigger()
	defer trigger.cronEngine.Stop()
	ctx := context.Background()
	noop := func(string) {}

	for _, schedule := range []string{"* * * * *", "@daily"} {
		if err := trigger.Start(ctx, "wf", map[string]string{"schedule": schedule}, noop); err != nil {
			t.Fatalf("Start(%s): %v", schedule, err)
		}
	}
	if n := len(trigger.cronEngine.Entries()); n != 1 {
		t.Fatalf("got %d cron entries after restart, want 1", n)
	}

	if err := trigger.Stop(ctx, "wf"); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if n := len(trigger.cronEngine.Entries()); n != 0 {
		t.Errorf("got %d cron entries after stop, want 0", n)
	}
}

func TestCronTriggerInvalidScheduleKeepsJob(t *testing.T) {
	trigger := NewCronTrigger()
	defer trigger.cronEngine.Stop()
	ctx := context.Background()
	noop := func(string) {}

	if err := trigger.Start(ctx, "wf", map[string]string{"schedule": "@daily"}, noop); err != nil {
		t.Fatal(err)
	}
	if err := trigger.Start(ctx, "wf", map[string]string{"schedule": "not a schedule"}, noop); err == nil {
		t.Fatal("expected an error for an invalid schedule")
	}
	if n := len(trigger.cronEngine.Entries()); n != 1 {
		t.Errorf("got %d cron entries, want the previous job kept", n)
	}
}
