package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestCreateUserInvalidJSON(t *testing.T) {
	handler := &UserHandler{}

	req := httptest.NewRequest(
		http.MethodPost,
		"/users",
		strings.NewReader("invalid json"),
	)

	rr := httptest.NewRecorder()

	handler.CreateUser(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", rr.Code)
	}

}

func TestCreateUserSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO users").
		WithArgs("Aman", 32).
		WillReturnResult(sqlmock.NewResult(1, 1))

	handler := &UserHandler{db: db}

	body := strings.NewReader(`{"name":"Aman","age":32}`)

	req := httptest.NewRequest(http.MethodPost, "/users", body)

	rr := httptest.NewRecorder()

	handler.CreateUser(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected 201, got %d", rr.Code)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}

}

func TestCreateUserDBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO users").WithArgs("Aman", 32).
		WillReturnError(fmt.Errorf("database error"))

	handler := &UserHandler{db: db}

	body := strings.NewReader(`{"name":"Aman","age":32}`)

	req := httptest.NewRequest(http.MethodPost, "/users", body)

	rr := httptest.NewRecorder()

	handler.CreateUser(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected 500, got %d", rr.Code)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestGetUsersSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "name", "age"}).
		AddRow(1, "Aman", 32).
		AddRow(2, "Alex", 25)

	mock.ExpectQuery("SELECT id, name, age FROM users").
		WillReturnRows(rows)

	handler := &UserHandler{db: db}

	req := httptest.NewRequest(http.MethodGet, "/users", nil)

	rr := httptest.NewRecorder()

	handler.GetUsers(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rr.Code)
	}

	var users []User

	err = json.NewDecoder(rr.Body).Decode(&users)
	if err != nil {
		t.Fatal(err)
	}

	if len(users) != 2 {
		t.Errorf("Expected 2 users, got %d", len(users))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}

}
func TestGetUsersDBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT id, name, age FROM users").
		WillReturnError(fmt.Errorf("database error"))

	handler := &UserHandler{db: db}

	req := httptest.NewRequest(http.MethodGet, "/users", nil)

	rr := httptest.NewRecorder()

	handler.GetUsers(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected 500, got %d", rr.Code)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
