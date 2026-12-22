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
	eventbus  core.EventBus
	log       *slog.Logger
}

func New(rebuilder core.Rebuilder, eventbus core.EventBus, log *slog.Logger) *Initor {
	return &Initor{
		rebuilder: rebuilder,
		eventbus:  eventbus,
		log:       log,
	}
}

func (init *Initor) work(ctx context.Context, wg *sync.WaitGroup, waitTime time.Duration) error {
	ticker := time.NewTicker(waitTime)
	visit := func(event core.EventType) {
		var err error
		switch event {
		case core.EventTypeUpdate:
			err = init.rebuilder.RebuildIndex(ctx)
		case core.EventTypeDrop:
			err = init.rebuilder.DropIndex(ctx)
		default:
			err = core.ErrUnknownEventType
		}

		if err != nil {
			init.log.Error("init processing event", "error", err)
			return
		}

		ticker.Reset(waitTime)
	}
	sub, err := init.eventbus.Subscribe(core.UpdateServiceID, visit)
	if err != nil {
		init.log.Error("init eventbus subscribe", "error", err)
		return err
	}

	err = init.rebuilder.RebuildIndex(ctx)
	if err != nil {
		init.log.Error("initialize index", "error", err)
	}
	wg.Go(func() {
		defer func() {
			if err := sub.Unsubscribe(); err != nil {
				init.log.Error("init eventbus unsubscribe", "error", err)
			}
		}()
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
	})

	return nil
}

func (init *Initor) Init(ctx context.Context, waitTime time.Duration) (*sync.WaitGroup, error) {
	wg := &sync.WaitGroup{}

	if err := init.work(ctx, wg, waitTime); err != nil {
		return nil, err
	}

	return wg, nil
}
