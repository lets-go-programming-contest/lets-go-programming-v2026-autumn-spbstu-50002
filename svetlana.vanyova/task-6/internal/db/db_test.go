package db

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

const (
	namesQuery       = "SELECT name FROM users"
	uniqueNamesQuery = "SELECT DISTINCT name FROM users"
)

func setupDB(t *testing.T) (DBService, sqlmock.Sqlmock) {
	t.Helper()
	conn, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = conn.Close()
	})
	t.Cleanup(func() {
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return New(conn), mock
}

func TestNew(t *testing.T) {
	conn, _, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = conn.Close()
	})

	require.Same(t, conn, New(conn).DB)
}

func TestGetNamesSuccess(t *testing.T) {
	service, mock := setupDB(t)

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Mila").
		AddRow("Denis").
		AddRow("Mila")

	mock.ExpectQuery(namesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Mila", "Denis", "Mila"}, names)
}

func TestGetNamesEmpty(t *testing.T) {
	service, mock := setupDB(t)

	mock.ExpectQuery(namesQuery).
		WillReturnRows(sqlmock.NewRows([]string{"name"})).
		RowsWillBeClosed()

	names, err := service.GetNames()

	require.NoError(t, err)
	require.Nil(t, names)
}

func TestGetNamesQueryError(t *testing.T) {
	service, mock := setupDB(t)

	failure := errors.New("query failed")

	mock.ExpectQuery(namesQuery).
		WillReturnError(failure)

	names, err := service.GetNames()

	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "db query:")
	require.Nil(t, names)
}

func TestGetNamesScanError(t *testing.T) {
	service, mock := setupDB(t)

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow(nil)

	mock.ExpectQuery(namesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := service.GetNames()

	require.ErrorContains(t, err, "rows scanning:")
	require.Nil(t, names)
}

func TestGetNamesRowsError(t *testing.T) {
	service, mock := setupDB(t)

	failure := errors.New("read failed")
	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Mila").
		RowError(0, failure)

	mock.ExpectQuery(namesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := service.GetNames()

	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "rows error:")
	require.Nil(t, names)
}

func TestGetUniqueNamesSuccess(t *testing.T) {
	service, mock := setupDB(t)

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Mila").
		AddRow("Denis")

	mock.ExpectQuery(uniqueNamesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := service.GetUniqueNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Mila", "Denis"}, names)
}

func TestGetUniqueNamesEmpty(t *testing.T) {
	service, mock := setupDB(t)

	mock.ExpectQuery(uniqueNamesQuery).
		WillReturnRows(sqlmock.NewRows([]string{"name"})).
		RowsWillBeClosed()

	names, err := service.GetUniqueNames()

	require.NoError(t, err)
	require.Nil(t, names)
}

func TestGetUniqueNamesQueryError(t *testing.T) {
	service, mock := setupDB(t)

	failure := errors.New("query failed")

	mock.ExpectQuery(uniqueNamesQuery).
		WillReturnError(failure)

	names, err := service.GetUniqueNames()

	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "db query:")
	require.Nil(t, names)
}

func TestGetUniqueNamesScanError(t *testing.T) {
	service, mock := setupDB(t)

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow(nil)

	mock.ExpectQuery(uniqueNamesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := service.GetUniqueNames()

	require.ErrorContains(t, err, "rows scanning:")
	require.Nil(t, names)
}

func TestGetUniqueNamesRowsError(t *testing.T) {
	service, mock := setupDB(t)

	failure := errors.New("read failed")
	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Mila").
		RowError(0, failure)

	mock.ExpectQuery(uniqueNamesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := service.GetUniqueNames()

	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "rows error:")
	require.Nil(t, names)
}
