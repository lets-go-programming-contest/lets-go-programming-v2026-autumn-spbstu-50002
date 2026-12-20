package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/ssealzz/task-6/internal/db"
)

const (
	columnName    = "name"
	nameFirst     = "Alice"
	nameSecond    = "Bob"
	queryNames    = "SELECT name FROM users"
	queryUnique   = "SELECT DISTINCT name FROM users"
	prefixQuery   = "db query"
	prefixScan    = "rows scanning"
	prefixRows    = "rows error"
	failingRowPos = 1
)

var errTest = errors.New("test error")

type fetcher func(service db.DBService) ([]string, error)

func newService(t *testing.T) (db.DBService, sqlmock.Sqlmock) {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() { _ = conn.Close() })

	return db.New(conn), mock
}

func checkSuccess(t *testing.T, query string, fetch fetcher, rows *sqlmock.Rows, want []string) {
	t.Helper()

	service, mock := newService(t)
	mock.ExpectQuery(query).WillReturnRows(rows)

	got, err := fetch(service)

	require.NoError(t, err)
	require.Equal(t, want, got)
	require.NoError(t, mock.ExpectationsWereMet())
}

func checkFailure(
	t *testing.T,
	query string,
	fetch fetcher,
	expectation func(*sqlmock.ExpectedQuery),
	prefix string,
) error {
	t.Helper()

	service, mock := newService(t)
	expectation(mock.ExpectQuery(query))

	got, err := fetch(service)

	require.ErrorContains(t, err, prefix)
	require.Nil(t, got)
	require.NoError(t, mock.ExpectationsWereMet())

	return err
}

func runScenarios(t *testing.T, query string, fetch fetcher) {
	t.Helper()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		rows := sqlmock.NewRows([]string{columnName}).AddRow(nameFirst).AddRow(nameSecond)

		checkSuccess(t, query, fetch, rows, []string{nameFirst, nameSecond})
	})

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()

		rows := sqlmock.NewRows([]string{columnName})

		checkSuccess(t, query, fetch, rows, nil)
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		err := checkFailure(t, query, fetch, func(expected *sqlmock.ExpectedQuery) {
			expected.WillReturnError(errTest)
		}, prefixQuery)

		require.ErrorIs(t, err, errTest)
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		rows := sqlmock.NewRows([]string{columnName}).AddRow(nil)

		err := checkFailure(t, query, fetch, func(expected *sqlmock.ExpectedQuery) {
			expected.WillReturnRows(rows)
		}, prefixScan)

		require.NotErrorIs(t, err, errTest)
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		rows := sqlmock.NewRows([]string{columnName}).
			AddRow(nameFirst).
			AddRow(nameSecond).
			RowError(failingRowPos, errTest)

		err := checkFailure(t, query, fetch, func(expected *sqlmock.ExpectedQuery) {
			expected.WillReturnRows(rows)
		}, prefixRows)

		require.ErrorIs(t, err, errTest)
	})
}

func TestNew(t *testing.T) {
	t.Parallel()

	service, _ := newService(t)

	require.NotNil(t, service.DB)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runScenarios(t, queryNames, db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runScenarios(t, queryUnique, db.DBService.GetUniqueNames)
}
