package db

import (
	"context"
	"log/slog"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/jmoiron/sqlx"
	"yadro.com/course/search/core"
)

type DB struct {
	conn *sqlx.DB
	log  *slog.Logger
}

func New(log *slog.Logger, address string) (*DB, error) {
	db, err := sqlx.Connect("pgx", address)
	if err != nil {
		log.Error("connection problem", "address", address, "error", err)
		return nil, err
	}

	return &DB{
		log:  log,
		conn: db,
	}, nil
}

func (db *DB) Search(ctx context.Context, keywords []string, limit int) ([]core.ComicsInfo, error) {
	const query = `
		SELECT c.comics_id, c.comics_url
		FROM update_schema.comics AS c
		CROSS JOIN LATERAL unnest(c.words) AS w(keyword)
		WHERE c.words && $1::text[] AND w.keyword = ANY($1)
		GROUP BY c.comics_id
		ORDER BY count(DISTINCT w.keyword) DESC, c.comics_id
		LIMIT $2`
	return db.findComics(ctx, query, keywords, limit)
}

func (db *DB) SearchIndex(ctx context.Context, keywords []string, limit int) ([]core.ComicsInfo, error) {
	const query = `
		SELECT c.comics_id, c.comics_url
		FROM search_schema.keywords AS k
		CROSS JOIN LATERAL unnest(k.ids) AS hit(comics_id)
		JOIN update_schema.comics AS c ON c.comics_id = hit.comics_id
		WHERE k.keyword = ANY($1::text[])
		GROUP BY c.comics_id
		ORDER BY count(DISTINCT k.keyword) DESC, c.comics_id
		LIMIT $2`
	return db.findComics(ctx, query, keywords, limit)
}

func (db *DB) findComics(ctx context.Context, query string, keywords []string, limit int) ([]core.ComicsInfo, error) {
	comics := make([]core.ComicsInfo, 0)
	if err := db.conn.SelectContext(ctx, &comics, query, keywords, limit); err != nil {
		db.log.Error("db client search", "error", err)
		return nil, err
	}
	return comics, nil
}

func (db *DB) RebuildIndex(ctx context.Context) error {
	// Keep both statements in one call so PostgreSQL rolls back the truncation if the insert fails.
	_, err := db.conn.ExecContext(ctx, `
		TRUNCATE TABLE search_schema.keywords;

		INSERT INTO search_schema.keywords (keyword, ids)
		SELECT keyword, array_agg(comics_id ORDER BY comics_id)
		FROM (
			SELECT comics_id, unnest(words) AS keyword
			FROM update_schema.comics
		) AS comics_words
		GROUP BY keyword;
	`)
	return err
}

func (db *DB) DropIndex(ctx context.Context) error {
	_, err := db.conn.ExecContext(ctx, `TRUNCATE TABLE search_schema.keywords;`)
	return err
}
