package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
}

var db *sql.DB

func main() {
	var err error
	dsn := "root:@tcp(127.0.0.1:3306)/go_crud"
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	http.HandleFunc("/books", handleBooks)
	http.HandleFunc("/create", handleCreate)
	http.HandleFunc("/update", handleUpdate)
	http.HandleFunc("/delete", handleDelete)

	fmt.Println("Server running at http://localhost:8000")
	http.ListenAndServe(":8000", nil)
}

// CORS helper
func setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// GET all books
func handleBooks(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	rows, err := db.Query("SELECT id, title, author FROM books")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var b Book
		rows.Scan(&b.ID, &b.Title, &b.Author)
		books = append(books, b)
	}

	json.NewEncoder(w).Encode(books)
}

// CREATE book
func handleCreate(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	var b Book
	json.NewDecoder(r.Body).Decode(&b)
	res, err := db.Exec("INSERT INTO books(title, author) VALUES(?, ?)", b.Title, b.Author)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id, _ := res.LastInsertId()
	b.ID = int(id)
	json.NewEncoder(w).Encode(b)
}

// UPDATE book
func handleUpdate(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	id := r.URL.Query().Get("id")
	var b Book
	json.NewDecoder(r.Body).Decode(&b)

	_, err := db.Exec("UPDATE books SET title=?, author=? WHERE id=?", b.Title, b.Author, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	b.ID = atoi(id)
	json.NewEncoder(w).Encode(b)
}

// DELETE book
func handleDelete(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == "OPTIONS" {
		return
	}
	id := r.URL.Query().Get("id")
	_, err := db.Exec("DELETE FROM books WHERE id=?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func atoi(s string) int {
	var i int
	fmt.Sscanf(s, "%d", &i)
	return i
}
