package core

import (
	"context"
	"log/slog"
)

type Service struct {
	log      *slog.Logger
	db       DB
	words    Words
	eventbus EventBus
}

func NewService(
	log *slog.Logger,
	db DB,
	words Words,
) (*Service, error) {
	return &Service{
		log:   log,
		db:    db,
		words: words,
	}, nil
}

type Task func(context.Context) error

func (s *Service) Search(ctx context.Context, phrase string, limit int) ([]ComicsInfo, error) {
	return s.search(ctx, phrase, limit, s.db.Search)
}

func (s *Service) SearchIndex(ctx context.Context, phrase string, limit int) ([]ComicsInfo, error) {
	return s.search(ctx, phrase, limit, s.db.SearchIndex)
}

type searcher func(context.Context, []string, int) ([]ComicsInfo, error)

func (s *Service) search(ctx context.Context, phrase string, limit int, search searcher) ([]ComicsInfo, error) {
	keywords, err := s.words.Norm(ctx, phrase)
	if err != nil {
		s.log.Error("search service norm", "error", err)
		return nil, err
	}

	if len(keywords) == 0 {
		return []ComicsInfo{}, nil
	}
	return search(ctx, keywords, limit)
}
