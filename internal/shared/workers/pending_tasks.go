package workers

import (
	"context"
)

// PendingTasks és un slice de funcions
type pendingTask struct {
	ctx context.Context
	run func(context.Context)
}

type PendingTasks []pendingTask

// NewPendingTasks crea una nova cua de pending tasks buida
func NewPendingTasks() PendingTasks {
	return PendingTasks{}
}

// PullFirst treu la primera feina o retorna nil si està buida
func (pt *PendingTasks) PullFirst() *pendingTask {
	if len(*pt) == 0 {
		return nil
	}

	task := (*pt)[0]
	(*pt)[0] = pendingTask{}
	*pt = (*pt)[1:]
	return &task
}

// Push afegeix una feina al final de la cua
func (pt *PendingTasks) Push(ctx context.Context, task func(ctx context.Context)) {
	*pt = append(*pt, pendingTask{ctx: ctx, run: task})
}

func (pt *PendingTasks) Length() int {
	return len(*pt)
}
