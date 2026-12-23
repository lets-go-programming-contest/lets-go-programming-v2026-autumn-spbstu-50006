package db_test

import (
	"database/sql"
	"io"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/sfproklyal/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNames(t, db.DBService.GetNames, "SELECT name FROM users", []string{"Anna", "Ivan", "Anna"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNames(t, db.DBService.GetUniqueNames, "SELECT DISTINCT name FROM users", []string{"Anna", "Ivan"})
}

func newService(t *testing.T, query string) (db.DBService, *sqlmock.ExpectedQuery) {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, conn.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(conn), mock.ExpectQuery(query).WithoutArgs()
}

func testNames(t *testing.T, get func(db.DBService) ([]string, error), query string, want []string) {
	t.Helper()

	t.Run("names in query order", func(t *testing.T) {
		t.Parallel()

		service, expected := newService(t, query)
		rows := sqlmock.NewRows([]string{"name"})

		for _, name := range want {
			rows.AddRow(name)
		}

		expected.WillReturnRows(rows).RowsWillBeClosed()

		names, err := get(service)
		require.NoError(t, err)
		require.Equal(t, want, names)
	})

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()

		service, expected := newService(t, query)
		expected.WillReturnRows(sqlmock.NewRows([]string{"name"})).RowsWillBeClosed()

		names, err := get(service)
		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		service, expected := newService(t, query)
		expected.WillReturnError(sql.ErrConnDone)

		names, err := get(service)
		require.ErrorIs(t, err, sql.ErrConnDone)
		require.ErrorContains(t, err, "db query:")
		require.Nil(t, names)
	})

	t.Run("null name", func(t *testing.T) {
		t.Parallel()

		service, expected := newService(t, query)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow(nil)
		expected.WillReturnRows(rows).RowsWillBeClosed()

		names, err := get(service)
		require.ErrorContains(t, err, "rows scanning:")
		require.Nil(t, names)
	})

	t.Run("iteration fails after first row", func(t *testing.T) {
		t.Parallel()

		service, expected := newService(t, query)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Ivan")
		rows.RowError(1, io.ErrUnexpectedEOF)
		expected.WillReturnRows(rows).RowsWillBeClosed()

		names, err := get(service)
		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.ErrorContains(t, err, "rows error:")
		require.Nil(t, names)
	})
}
