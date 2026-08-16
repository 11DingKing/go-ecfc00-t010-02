package service

import (
	"errors"
	"testing"

	"github.com/qilian/patrol/internal/domain"
	"github.com/qilian/patrol/internal/store"
)

var testRoute = []domain.RoutePoint{
	{Lat: 38.0, Lng: 100.0, Seq: 1},
	{Lat: 38.001, Lng: 100.001, Seq: 2},
}

// TestDispatchTaskRejectsUnknownGrid covers dispatching against a grid id that
// was never registered: the caller must be told the grid does not exist and no
// task order may be created.
func TestDispatchTaskRejectsUnknownGrid(t *testing.T) {
	s, _ := newSvc(t)

	got, err := s.DispatchTask("grid-never-registered", testRoute)
	if err == nil {
		t.Fatalf("expected an error for an unknown grid, got task %+v", got)
	}
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("errors.Is(err, store.ErrNotFound) = false for %#v; an unknown grid must be reported as missing", err)
	}
	if got.ID != "" {
		t.Fatalf("no task order may be returned for an unknown grid, got %+v", got)
	}
	if tasks := s.store.ListTasks(); len(tasks) != 0 {
		t.Fatalf("no task order may be persisted for an unknown grid, got %+v", tasks)
	}
	if tasks := s.store.TasksByGrid("grid-never-registered"); len(tasks) != 0 {
		t.Fatalf("unknown grid must hold no task order, got %+v", tasks)
	}
}

// TestDispatchTaskOnUnknownGridDoesNotBlockLaterDispatch covers the follow-up
// effect: a rejected dispatch must not leave an active task behind that makes a
// later, legitimate dispatch for the same grid id look busy.
func TestDispatchTaskOnUnknownGridDoesNotBlockLaterDispatch(t *testing.T) {
	s, _ := newSvc(t)

	if _, err := s.DispatchTask("grid-typo", testRoute); err == nil {
		t.Fatal("expected the dispatch against the unknown grid to be rejected")
	}
	if _, err := s.DispatchTask("grid-typo", testRoute); err == nil {
		t.Fatal("expected the repeated dispatch against the unknown grid to be rejected too")
	}
	if tasks := s.store.TasksByGrid("grid-typo"); len(tasks) != 0 {
		t.Fatalf("rejected dispatches must leave no task order behind, got %+v", tasks)
	}

	// Register the grid for real; dispatching now has to work.
	g := grid(t, s)
	task, err := s.DispatchTask(g.ID, testRoute)
	if err != nil {
		t.Fatalf("dispatch on a registered grid: %v", err)
	}
	if task.GridID != g.ID {
		t.Fatalf("task grid = %q, want %q", task.GridID, g.ID)
	}
	if tasks := s.store.ListTasks(); len(tasks) != 1 {
		t.Fatalf("expected exactly one task order in total, got %+v", tasks)
	}
}

// TestDispatchTaskOnRegisteredGridStillEnforcesOneActiveTask pins the existing
// rule: a registered grid accepts one active task order at a time and frees up
// again once the patrol is completed.
func TestDispatchTaskOnRegisteredGridStillEnforcesOneActiveTask(t *testing.T) {
	s, _ := newSvc(t)
	g := grid(t, s)

	task, err := s.DispatchTask(g.ID, testRoute)
	if err != nil {
		t.Fatalf("first dispatch: %v", err)
	}
	if _, err := s.DispatchTask(g.ID, testRoute); !errors.Is(err, ErrGridBusy) {
		t.Fatalf("second dispatch on a busy grid: got %v, want ErrGridBusy", err)
	}

	if _, err := s.ConfirmTask(task.ID, "o1"); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	if _, err := s.StartTask(task.ID, "o1"); err != nil {
		t.Fatalf("start: %v", err)
	}
	if _, err := s.CompleteTask(task.ID, "o1"); err != nil {
		t.Fatalf("complete: %v", err)
	}
	if _, err := s.DispatchTask(g.ID, testRoute); err != nil {
		t.Fatalf("dispatch after completion should succeed: %v", err)
	}
}
