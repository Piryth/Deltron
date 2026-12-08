package services

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"piryth/ias/internal/core/domain"
)

type memRepo struct {
	wfs map[string]domain.Workflow
}

func newMemRepo(wfs ...domain.Workflow) *memRepo {
	r := &memRepo{wfs: make(map[string]domain.Workflow)}
	for _, wf := range wfs {
		r.wfs[wf.ID] = wf
	}
	return r
}

func (r *memRepo) Save(_ context.Context, wf domain.Workflow) error {
	r.wfs[wf.ID] = wf
	return nil
}

func (r *memRepo) GetByID(_ context.Context, id string) (domain.Workflow, error) {
	wf, ok := r.wfs[id]
	if !ok {
		return domain.Workflow{}, fmt.Errorf("workflow %s: %w", id, domain.ErrWorkflowNotFound)
	}
	return wf, nil
}

func (r *memRepo) GetAll(_ context.Context) ([]domain.Workflow, error) {
	var wfs []domain.Workflow
	for _, wf := range r.wfs {
		wfs = append(wfs, wf)
	}
	return wfs, nil
}

func (r *memRepo) DeleteByID(_ context.Context, id string) error {
	delete(r.wfs, id)
	return nil
}

// recordingTrigger logs calls as "start:<type>:<id>" / "stop:<type>:<id>".
type recordingTrigger struct {
	kind     string
	calls    *[]string
	startErr error
}

func (t recordingTrigger) Start(_ context.Context, id string, _ map[string]string, _ func(string)) error {
	*t.calls = append(*t.calls, "start:"+t.kind+":"+id)
	return t.startErr
}

func (t recordingTrigger) Stop(_ context.Context, id string) error {
	*t.calls = append(*t.calls, "stop:"+t.kind+":"+id)
	return nil
}

func newTestService(repo *memRepo, calls *[]string) *workflowService {
	triggers := NewTriggerRegistry()
	triggers.Register("cron", recordingTrigger{kind: "cron", calls: calls})
	triggers.Register("manual", recordingTrigger{kind: "manual", calls: calls})
	return NewWorkflowService(repo, *NewNodeRegistry(), *triggers).(*workflowService)
}

func testWorkflow(id, triggerType string) domain.Workflow {
	return domain.Workflow{ID: id, Name: id, Trigger: domain.Trigger{Type: triggerType}}
}

func TestApply(t *testing.T) {
	tests := []struct {
		name     string
		existing []domain.Workflow
		applied  domain.Workflow
		want     []string
	}{
		{
			name:    "create starts the trigger",
			applied: testWorkflow("wf", "cron"),
			want:    []string{"start:cron:wf"},
		},
		{
			name:     "update replaces the trigger",
			existing: []domain.Workflow{testWorkflow("wf", "cron")},
			applied:  testWorkflow("wf", "cron"),
			want:     []string{"stop:cron:wf", "start:cron:wf"},
		},
		{
			name:     "trigger type change stops the previous type",
			existing: []domain.Workflow{testWorkflow("wf", "cron")},
			applied:  testWorkflow("wf", "manual"),
			want:     []string{"stop:cron:wf", "start:manual:wf"},
		},
		{
			name:     "other workflows are left untouched",
			existing: []domain.Workflow{testWorkflow("other", "cron")},
			applied:  testWorkflow("wf", "cron"),
			want:     []string{"start:cron:wf"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			repo := newMemRepo(tt.existing...)
			svc := newTestService(repo, &calls)

			if err := svc.Apply(context.Background(), tt.applied); err != nil {
				t.Fatalf("Apply: %v", err)
			}
			if !reflect.DeepEqual(calls, tt.want) {
				t.Errorf("trigger calls = %v, want %v", calls, tt.want)
			}
			if _, err := repo.GetByID(context.Background(), tt.applied.ID); err != nil {
				t.Errorf("applied workflow not saved: %v", err)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	var calls []string
	repo := newMemRepo(testWorkflow("wf", "cron"), testWorkflow("other", "cron"))
	svc := newTestService(repo, &calls)

	if err := svc.Delete(context.Background(), "wf"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if want := []string{"stop:cron:wf"}; !reflect.DeepEqual(calls, want) {
		t.Errorf("trigger calls = %v, want %v", calls, want)
	}
	if _, ok := repo.wfs["wf"]; ok {
		t.Error("workflow still in repo")
	}
	if _, ok := repo.wfs["other"]; !ok {
		t.Error("unrelated workflow was deleted")
	}

	if err := svc.Delete(context.Background(), "missing"); !errors.Is(err, domain.ErrWorkflowNotFound) {
		t.Errorf("Delete(missing) = %v, want ErrWorkflowNotFound", err)
	}
}

func TestReconcileTriggers(t *testing.T) {
	t.Run("starts every stored workflow", func(t *testing.T) {
		var calls []string
		svc := newTestService(newMemRepo(testWorkflow("a", "cron"), testWorkflow("b", "manual")), &calls)

		if err := svc.ReconcileTriggers(context.Background()); err != nil {
			t.Fatalf("ReconcileTriggers: %v", err)
		}
		got := map[string]bool{}
		for _, c := range calls {
			got[c] = true
		}
		if len(calls) != 2 || !got["start:cron:a"] || !got["start:manual:b"] {
			t.Errorf("trigger calls = %v", calls)
		}
	})

	t.Run("one failure does not block the others", func(t *testing.T) {
		var calls []string
		triggers := NewTriggerRegistry()
		triggers.Register("cron", recordingTrigger{kind: "cron", calls: &calls})
		triggers.Register("broken", recordingTrigger{kind: "broken", calls: &calls, startErr: errors.New("boom")})
		repo := newMemRepo(testWorkflow("ok", "cron"), testWorkflow("ko", "broken"), testWorkflow("unknown", "nope"))
		svc := NewWorkflowService(repo, *NewNodeRegistry(), *triggers)

		err := svc.ReconcileTriggers(context.Background())
		if err == nil {
			t.Fatal("expected an error")
		}
		started := false
		for _, c := range calls {
			started = started || c == "start:cron:ok"
		}
		if !started {
			t.Errorf("healthy workflow not started, calls = %v", calls)
		}
	})
}
