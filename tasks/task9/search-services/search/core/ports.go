package core

import (
	"context"
	"time"
)

type Words interface {
	Norm(ctx context.Context, phrase string) ([]string, error)
}

type DB interface {
	Search(ctx context.Context, keywords []string, limit int) ([]ComicsInfo, error)
	SearchIndex(ctx context.Context, keywords []string, limit int) ([]ComicsInfo, error)
}

type Subscription interface{ Unsubscribe() error }

type EventBus interface {
	Subscribe(subj string, visit func(EventType)) (Subscription, error)
}

var UpdateServiceID = "update"

type Event string

const (
	EventUpdate Event = "EventUpdate"
	EventDrop   Event = "EventDrop"
)

type Rebuilder interface {
	RebuildIndex(ctx context.Context) error
	DropIndex(ctx context.Context) error
}

type Updater interface {
	Get(ctx context.Context) ([]*Comics, error)
}

type Searcher interface {
	Search(ctx context.Context, phrase string, limit int) ([]ComicsInfo, error)
	SearchIndex(ctx context.Context, phrase string, limit int) ([]ComicsInfo, error)
}

type Initor interface {
	Init(ctx context.Context, waitTime time.Duration) error
}
