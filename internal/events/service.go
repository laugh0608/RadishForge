package events

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

type Service struct {
	store      store
	signingKey []byte
	reader     upstream
}

func (s *Service) Run(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			next := time.Second
			if err := s.process(ctx); err != nil && !errors.Is(err, errLeaseChanged) && ctx.Err() == nil {
				slog.Warn("Gitea reconciliation queue operation failed", "instance_id", s.store.source.instance, "error", err)
				next = 5 * time.Second
			}
			timer.Reset(next)
		}
	}
}

func (s *Service) process(ctx context.Context) error {
	claimCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	claimed, err := s.store.claim(claimCtx)
	cancel()
	if err != nil || claimed.id == 0 {
		return err
	}

	readCtx, cancel := context.WithTimeout(ctx, 13*time.Second)
	result := s.reader.read(readCtx)
	cancel()
	if ctx.Err() != nil {
		// The next worker can recover this job after the durable lease expires.
		return ctx.Err()
	}
	completeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return s.store.complete(completeCtx, claimed, result)
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	return s.store.status(ctx)
}

func (s *Service) RequestReconciliation(ctx context.Context) error {
	return s.store.request(ctx)
}
