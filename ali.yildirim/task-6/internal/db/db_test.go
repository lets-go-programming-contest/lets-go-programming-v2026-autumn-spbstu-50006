package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/aliyildirim/task-6/internal/db"
)

var errExpected = errors.New("expected error")

type testCase struct {
	name      string
	setup     func(mock sqlmock.Sqlmock, query string)
	wantNames []string
	wantErr   error
	wantText  string
}

func newCases() []testCase {
	return []testCase{
		{
			name: "success",
			setup: func(mock sqlmock.Sqlmock, query string) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Gena228")
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			wantNames: []string{"Ivan", "Gena228"},
			wantErr:   nil,
			wantText:  "",
		},
		{
			name: "empty result",
			setup: func(mock sqlmock.Sqlmock, query string) {
				mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"name"}))
			},
			wantNames: nil,
			wantErr:   nil,
			wantText:  "",
		},
		{
			name: "query error",
			setup: func(mock sqlmock.Sqlmock, query string) {
				mock.ExpectQuery(query).WillReturnError(errExpected)
			},
			wantNames: nil,
			wantErr:   errExpected,
			wantText:  "db query",
		},
		{
			name: "scan error",
			setup: func(mock sqlmock.Sqlmock, query string) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			wantNames: nil,
			wantErr:   nil,
			wantText:  "rows scanning",
		},
		{
			name: "rows error",
			setup: func(mock sqlmock.Sqlmock, query string) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow("Ivan").RowError(0, errExpected)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			wantNames: nil,
			wantErr:   errExpected,
			wantText:  "rows error",
		},
	}
}

func runCases(t *testing.T, query string, call func(service db.DBService) ([]string, error)) {
	t.Helper()

	for _, testCase := range newCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			testCase.setup(mock, query)
			mock.ExpectClose()

			names, err := call(db.New(mockDB))

			require.NoError(t, mockDB.Close())
			require.NoError(t, mock.ExpectationsWereMet())

			if testCase.wantText != "" {
				require.ErrorContains(t, err, testCase.wantText)
				require.Nil(t, names)

				if testCase.wantErr != nil {
					require.ErrorIs(t, err, testCase.wantErr)
				}

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.wantNames, names)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runCases(t, "^SELECT name FROM users$", func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runCases(t, "^SELECT DISTINCT name FROM users$", func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}
