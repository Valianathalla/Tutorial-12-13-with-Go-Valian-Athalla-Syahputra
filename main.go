package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

// ---------- Data types ----------

type User struct {
	ID       int
	Username string
	Role     string
}

type Major struct {
	ID   int
	Name string
}

// Student works for web pages and for JSON. The json tags set the field names.
type Student struct {
	ID        int    `json:"id"`
	NIM       string `json:"nim"`
	Name      string `json:"name"`
	MajorID   int    `json:"major_id"`
	MajorName string `json:"major"`
}

// Page holds everything a template might need. Each page fills in what it uses.
type Page struct {
	User     User
	Students []Student
	Student  Student
	Majors   []Major
	Users    []User
	Title    string
	Action   string
	Error    string
	Message  string
	Success  bool
}

// ---------- Shared setup ----------

var db *sql.DB

// The template "inc" function turns 0 into 1, so row numbers start at 1.
var tpl = template.Must(
	template.New("").Funcs(template.FuncMap{
		"inc": func(i int) int { return i + 1 },
	}).ParseGlob("templates/*.html"))

func main() {
	// XAMPP default: user root, no password, port 3306.
	var err error
	db, err = sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/db_school?charset=utf8mb4")
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("Cannot reach MySQL. Is it running in XAMPP? ", err)
	}

	createFirstAdmin()

	// Web pages
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/logout", logoutHandler)
	http.HandleFunc("GET /{$}", indexHandler)
	http.HandleFunc("/create", createHandler)
	http.HandleFunc("/edit", editHandler)
	http.HandleFunc("POST /delete", deleteHandler)
	http.HandleFunc("/users", usersHandler)

	// JSON API
	http.HandleFunc("POST /api/login", apiLoginHandler)
	http.HandleFunc("GET /api/students", apiListHandler)
	http.HandleFunc("GET /api/students/{id}", apiGetHandler)
	http.HandleFunc("POST /api/students", apiCreateHandler)
	http.HandleFunc("PUT /api/students/{id}", apiUpdateHandler)
	http.HandleFunc("DELETE /api/students/{id}", apiDeleteHandler)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
