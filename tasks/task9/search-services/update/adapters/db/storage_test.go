package db

import (
	"database/sql/driver"
	"errors"
	"log/slog"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"yadro.com/course/update/core"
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
	m.ExpectQuery("information_schema.tables").WithArgs("public", "schema_migrations_update").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	m.ExpectExec("pg_advisory_unlock").WillReturnResult(done)
	m.ExpectExec("pg_advisory_lock").WillReturnResult(done)
	m.ExpectQuery("SELECT version, dirty FROM").WillReturnRows(sqlmock.NewRows([]string{"version", "dirty"}).AddRow(1, false))
	m.ExpectExec("pg_advisory_unlock").WillReturnResult(done)
	require.NoError(t, db.Migrate())
}

func TestComicStorage(t *testing.T) {
	db, m := mockDB(t)
	m.ExpectExec("INSERT INTO update_schema.comics").WithArgs(1, "img", `{"cat"}`).WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, db.Add(t.Context(), core.Comics{ID: 1, URL: "img", Words: []string{"cat"}}))
	m.ExpectQuery("SELECT comics_id").WillReturnRows(sqlmock.NewRows([]string{"comics_id"}).AddRow(1).AddRow(2))
	ids, err := db.IDs(t.Context())
	require.NoError(t, err)
	require.Equal(t, []int{1, 2}, ids)
	m.ExpectQuery("SELECT words").WillReturnRows(sqlmock.NewRows([]string{"words"}).AddRow("{cat,dog}").AddRow("{cat}"))
	stats, err := db.Stats(t.Context())
	require.NoError(t, err)
	require.Equal(t, core.DBStats{WordsTotal: 3, WordsUnique: 2, ComicsFetched: 2}, stats)
	m.ExpectExec("DELETE FROM update_schema.comics").WillReturnResult(sqlmock.NewResult(0, 2))
	require.NoError(t, db.Drop(t.Context()))
}

func TestStatsReadErrors(t *testing.T) {
	db, m := mockDB(t)
	failure := errors.New("read failed")
	m.ExpectQuery("SELECT words").WillReturnError(failure)
	_, err := db.Stats(t.Context())
	require.ErrorIs(t, err, failure)

	rows := sqlmock.NewRows([]string{"words"}).AddRow("{cat}").RowError(0, failure)
	m.ExpectQuery("SELECT words").WillReturnRows(rows).RowsWillBeClosed()
	_, err = db.Stats(t.Context())
	require.ErrorIs(t, err, failure)
}
