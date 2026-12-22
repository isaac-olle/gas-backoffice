package event_handlers_test

import "context"

type adjustment struct{ op, table, group, id string }

// totalsSpy records every adjustment and fails the ones matching failGroup.
type totalsSpy struct {
	got       []adjustment
	gotCtx    []context.Context
	failGroup string
	err       error
}

func (s *totalsSpy) adjust(ctx context.Context, op, table, group, id string) error {
	s.got = append(s.got, adjustment{op, table, group, id})
	s.gotCtx = append(s.gotCtx, ctx)
	if group == s.failGroup {
		return s.err
	}
	return nil
}

func (s *totalsSpy) Total(context.Context, string, string, string) (int64, error) { return 0, nil }

func (s *totalsSpy) Increment(ctx context.Context, table, group, id string) error {
	return s.adjust(ctx, "increment", table, group, id)
}

func (s *totalsSpy) Decrement(ctx context.Context, table, group, id string) error {
	return s.adjust(ctx, "decrement", table, group, id)
}

type unitOfWork struct {
	txCtx context.Context
	calls int
}

func (u *unitOfWork) Do(_ context.Context, fn func(context.Context) error) error {
	u.calls++
	return fn(u.txCtx)
}

type userAuthors struct {
	author string
	err    error
}

func (u userAuthors) UserAuthor(context.Context, string) (string, error) { return u.author, u.err }
