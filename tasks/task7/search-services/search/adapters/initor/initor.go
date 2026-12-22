package initor

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"yadro.com/course/search/core"
)

type Initor struct {
	rebuilder core.Rebuilder
	log       *slog.Logger
}

func New(log *slog.Logger, rebuilder core.Rebuilder) *Initor {
	return &Initor{
		rebuilder: rebuilder,
		log:       log,
	}
}

func (init *Initor) work(ctx context.Context, waitTime time.Duration) {
	err := init.rebuilder.RebuildIndex(ctx)
	if err != nil {
		init.log.Error("initialize index", "error", err)
	}
	ticker := time.NewTicker(waitTime)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := init.rebuilder.RebuildIndex(ctx)
			if err != nil {
				init.log.Error("initialize index", "error", err)
			}
		}
	}
}

func (init *Initor) Init(ctx context.Context, waitTime time.Duration) *sync.WaitGroup {
	wg := &sync.WaitGroup{}

	wg.Go(func() {
		init.work(ctx, waitTime)
	})

	return wg
}
