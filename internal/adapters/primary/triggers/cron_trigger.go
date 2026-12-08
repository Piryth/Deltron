package triggers

import (
	"context"
	"fmt"
	_ "piryth/ias/internal/core/ports"
	"sync"

	"github.com/robfig/cron/v3"
)

type CronTrigger struct {
	cronEngine *cron.Cron
	jobIDs     map[string]cron.EntryID
	mu         sync.Mutex
}

func NewCronTrigger() *CronTrigger {
	c := cron.New()
	c.Start()
	return &CronTrigger{
		cronEngine: c,
		jobIDs:     make(map[string]cron.EntryID),
	}
}

// Starting a scheduling
func (t *CronTrigger) Start(ctx context.Context, workflowID string, config map[string]string, executeFn func(id string)) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	schedule := config["schedule"]

	// Scheduling job
	entryID, err := t.cronEngine.AddFunc(schedule, func() {
		executeFn(workflowID)
	})

	if err != nil {
		return fmt.Errorf("invalid cron schedule %s: %w", schedule, err)
	}

	// Starting an already scheduled workflow replaces its job instead of
	// leaving an orphan entry nobody can stop.
	if previous, exists := t.jobIDs[workflowID]; exists {
		t.cronEngine.Remove(previous)
	}

	t.jobIDs[workflowID] = entryID
	fmt.Printf("Started Cron trigger for workflow %s on schedule: %s\n", workflowID, schedule)
	return nil
}

func (t *CronTrigger) Stop(ctx context.Context, workflowID string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Checking if the workflow actually has a running cron job
	if entryID, exists := t.jobIDs[workflowID]; exists {
		// Telling the cron engine to unschedule it
		t.cronEngine.Remove(entryID)

		// Removing it from our memory
		delete(t.jobIDs, workflowID)
		fmt.Printf("Successfully stopped cron job for workflow %s\n", workflowID)
	}

	return nil
}
