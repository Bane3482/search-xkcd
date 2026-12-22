package db

import (
	"database/sql/driver"
	"log/slog"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"yadro.com/course/search/core"
)

type arrayConverter struct{}

func (arrayConverter) ConvertValue(v any) (driver.Value, error) {
	if words, ok := v.([]string); ok {
		return pq.Array(words).Value()
	}
	return driver.DefaultParameterConverter.ConvertValue(v)
}

func mockDB(t *testing.T) (*DB, sqlmock.Sqlmock) {
	t.Helper()
	conn, mock, err := sqlmock.New(sqlmock.ValueConverterOption(arrayConverter{}))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, mock.ExpectationsWereMet()); conn.Close() })
	return &DB{log: slog.Default(), conn: sqlx.NewDb(conn, "pgx")}, mock
}

func TestMigrateAlreadyCurrent(t *testing.T) {
	db, m := mockDB(t)
	done := sqlmock.NewResult(0, 0)
	m.ExpectQuery("SELECT CURRENT_DATABASE").WillReturnRows(sqlmock.NewRows([]string{"db"}).AddRow("testdb"))
	m.ExpectQuery("SELECT CURRENT_SCHEMA").WillReturnRows(sqlmock.NewRows([]string{"schema"}).AddRow("public"))
	m.ExpectExec("pg_advisory_lock").WillReturnResult(done)
	m.ExpectQuery("information_schema.tables").WithArgs("public", "schema_migrations_search").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	m.ExpectExec("pg_advisory_unlock").WillReturnResult(done)
	m.ExpectExec("pg_advisory_lock").WillReturnResult(done)
	m.ExpectQuery("SELECT version, dirty FROM").WillReturnRows(sqlmock.NewRows([]string{"version", "dirty"}).AddRow(1, false))
	m.ExpectExec("pg_advisory_unlock").WillReturnResult(done)
	require.NoError(t, db.Migrate())
}

func TestRankedQueries(t *testing.T) {
	db, m := mockDB(t)
	words := []string{"cat", "dog"}
	for _, indexed := range []bool{false, true} {
		fn := db.Search
		table := "FROM update_schema.comics AS c"
		if indexed {
			fn = db.SearchIndex
			table = "FROM search_schema.keywords AS k"
		}
		m.ExpectQuery(table).WithArgs(`{"cat","dog"}`, 2).WillReturnRows(sqlmock.NewRows([]string{"comics_id", "comics_url"}).AddRow(3, "img"))
		got, err := fn(t.Context(), words, 2)
		require.NoError(t, err)
		require.Equal(t, []core.ComicsInfo{{ID: 3, URL: "img"}}, got)
	}
	m.ExpectExec("TRUNCATE TABLE search_schema.keywords;.*INSERT INTO search_schema.keywords").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, db.RebuildIndex(t.Context()))
	m.ExpectExec("TRUNCATE TABLE search_schema.keywords").WillReturnResult(sqlmock.NewResult(0, 0))
	require.NoError(t, db.DropIndex(t.Context()))
}
