package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
	
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type UserHandler struct {
	db *sql.DB
}

func (h UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := GetUsers(h.db)
	if err != nil {
		http.Error(w, "Failed to get users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(users); err != nil {
		log.Fatal(err)
	}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	err = CreateUser(h.db, user.Name, user.Age)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)

}

func Connect() (*sql.DB, error) {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")
	ssl := os.Getenv("DB_SSLMODE")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, name, ssl,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func CreatTable(db *sql.DB) error {
	query := `
	          CREATE TABLE IF NOT EXISTS users (
			  id SERIAL PRIMARY KEY,
			  name VARCHAR(100) NOT NULL,
			  age INT NOT NULL
			  )
	`
	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	return nil
}

func CreateUser(db *sql.DB, name string, age int) error {
	query := "INSERT INTO users (name, age) VALUES ($1, $2)"

	_, err := db.Exec(query, name, age)
	if err != nil {
		return err
	}

	return nil
}

func GetUsers(db *sql.DB) ([]User, error) {
	users := []User{}
	query := `SELECT id, name, age FROM users`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user User

		err := rows.Scan(&user.ID, &user.Name, &user.Age)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil

}

func main() {
	db, err := Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Database connected successfully!")

	err = CreatTable(db)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Table created successfully!")

	handler := &UserHandler{db: db}

	router := http.NewServeMux()
	router.HandleFunc("GET /users", handler.GetUsers)
	router.HandleFunc("POST /users", handler.CreateUser)

	log.Println("Server started on port 8080")

	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}

}
