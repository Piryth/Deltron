package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"piryth/ias/internal/core/domain"
	"piryth/ias/internal/core/ports"
)

type workflowService struct {
	repo            ports.WorkflowRepository
	registry        *NodeRegistry
	triggerRegistry *TriggerRegistry
}

func NewWorkflowService(repo ports.WorkflowRepository, registry NodeRegistry, triggerRegistry TriggerRegistry) ports.WorkflowService {
	return &workflowService{
		repo:            repo,
		registry:        &registry,
		triggerRegistry: &triggerRegistry,
	}
}

func (s *workflowService) Apply(ctx context.Context, wf domain.Workflow) error {
	// The previous version may use another trigger type: it must be stopped
	// before the new one starts, otherwise both keep firing.
	previous, err := s.repo.GetByID(ctx, wf.ID)
	exists := err == nil
	if err != nil && !errors.Is(err, domain.ErrWorkflowNotFound) {
		return err
	}

	if err := s.repo.Save(ctx, wf); err != nil {
		return err
	}

	if exists {
		if err := s.triggerRegistry.StopTrigger(ctx, previous.Trigger.Type, previous.ID); err != nil {
			return fmt.Errorf("failed to stop previous trigger: %w", err)
		}
	}

	return s.startTrigger(ctx, wf)
}

// ReconcileTriggers starts the trigger of every stored workflow. Triggers only
// live in memory, so the server calls it at startup to match the database.
func (s *workflowService) ReconcileTriggers(ctx context.Context) error {
	wfs, err := s.repo.GetAll(ctx)
	if err != nil {
		return err
	}

	var errs []error
	for _, wf := range wfs {
		if err := s.startTrigger(ctx, wf); err != nil {
			errs = append(errs, fmt.Errorf("workflow %s: %w", wf.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (s *workflowService) startTrigger(ctx context.Context, wf domain.Workflow) error {
	executeCallback := func(wfID string) {
		// Call the Execute phase in a background context
		if err := s.Execute(context.Background(), wfID); err != nil {
			log.Printf("Workflow %s failed: %v", wfID, err)
		}
	}

	return s.triggerRegistry.StartTrigger(
		ctx,
		wf.Trigger.Type,
		wf.ID,
		wf.Trigger.Config,
		executeCallback,
	)
}

func (s *workflowService) Execute(ctx context.Context, id string) error {
	// Fetching workflow
	wf, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Getting entry node
	entryNode := wf.Graph.Nodes[wf.Graph.Entrypoint]

	// Finding the entry node executor
	executor, err := s.registry.Get(entryNode.Type)
	if err != nil {
		return err
	}

	// Node execution
	execCtx := ports.ExecutionContext{WorkflowID: wf.ID, NodeID: entryNode.ID}
	output, err := executor.Execute(ctx, execCtx, entryNode.Config)
	if err != nil {
		return fmt.Errorf("executing node %s: %w", entryNode.ID, err)
	}

	log.Printf("Workflow %s success\nOutput: %s\n", wf.ID, output)
	return nil
}

func (s *workflowService) Delete(ctx context.Context, workflowID string) error {
	// 1. Fetch the workflow to know what trigger it uses
	wf, err := s.repo.GetByID(ctx, workflowID)
	if err != nil {
		return err
	}

	// 2. Stop the active trigger in memory
	if err := s.triggerRegistry.StopTrigger(ctx, wf.Trigger.Type, wf.ID); err != nil {
		return fmt.Errorf("failed to stop trigger: %w", err)
	}

	// 3. Delete from the database
	return s.repo.DeleteByID(ctx, workflowID)
}

func (s *workflowService) List(ctx context.Context) ([]domain.Workflow, error) {
	return s.repo.GetAll(ctx)
}
