package handlers

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

type mockRouter struct {
	writeCalled bool
	readCalled  bool
	writeDB     *sql.DB
	readDB      *sql.DB
}

func (m *mockRouter) Write() *sql.DB {
	m.writeCalled = true
	return m.writeDB
}

func (m *mockRouter) Read() *sql.DB {
	m.readCalled = true
	return m.readDB
}

func newMockRouter(t *testing.T) (*mockRouter, sqlmock.Sqlmock, sqlmock.Sqlmock) {
	t.Helper()

	masterDB, masterMock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}

	slaveDB, slaveMock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}

	router := &mockRouter{
		writeDB: masterDB,
		readDB:  slaveDB,
	}

	t.Cleanup(func() {
		masterDB.Close()
		slaveDB.Close()
	})

	return router, masterMock, slaveMock
}

func TestCreateItem_CallsWrite(t *testing.T) {
	router, masterMock, _ := newMockRouter(t)
	h := NewHandler(router)

	masterMock.ExpectQuery(`INSERT INTO items`).
		WithArgs("test-item", "test description").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "created_at"}).
			AddRow(1, "test-item", "test description", time.Now()))

	body := `{"name":"test-item","description":"test description"}`
	req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateItem(rec, req)

	if !router.writeCalled {
		t.Error("expected Write() to be called")
	}
	if router.readCalled {
		t.Error("expected Read() NOT to be called")
	}

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rec.Code)
	}

	if err := masterMock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet master mock expectations: %v", err)
	}
}

func TestListItems_CallsRead(t *testing.T) {
	router, _, slaveMock := newMockRouter(t)
	h := NewHandler(router)

	slaveMock.ExpectQuery(`SELECT id, name, description, created_at FROM items`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "created_at"}))

	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	rec := httptest.NewRecorder()

	h.ListItems(rec, req)

	if !router.readCalled {
		t.Error("expected Read() to be called")
	}
	if router.writeCalled {
		t.Error("expected Write() NOT to be called")
	}

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	if err := slaveMock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet slave mock expectations: %v", err)
	}
}

func TestCreateItem_InvalidJSON(t *testing.T) {
	router, _, _ := newMockRouter(t)
	h := NewHandler(router)

	req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateItem(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}

	if router.writeCalled {
		t.Error("expected Write() NOT to be called for invalid JSON")
	}
}

