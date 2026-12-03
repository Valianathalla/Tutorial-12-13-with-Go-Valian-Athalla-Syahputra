package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// ---------- Small helpers ----------

func sendJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, map[string]string{"error": message})
}

// apiUser answers 401 in JSON when nobody is logged in.
func apiUser(w http.ResponseWriter, r *http.Request) (User, bool) {
	user, ok := getUser(r)
	if !ok {
		sendError(w, http.StatusUnauthorized, "Login required.")
	}
	return user, ok
}

// apiID reads the {id} part of the address, like /api/students/5.
func apiID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		sendError(w, http.StatusBadRequest, "The id must be a positive number.")
		return 0, false
	}
	return id, true
}

// readStudent reads JSON from the request body.
func readStudent(w http.ResponseWriter, r *http.Request) (Student, bool) {
	var s Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid JSON.")
		return s, false
	}
	if msg := checkStudent(s); msg != "" {
		sendError(w, http.StatusUnprocessableEntity, msg) // 422: valid JSON, wrong data
		return s, false
	}
	return s, true
}

// ---------- Endpoints ----------

func apiLoginHandler(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid JSON.")
		return
	}
	user, ok := checkLogin(in.Username, in.Password)
	if !ok {
		sendError(w, http.StatusUnauthorized, "Incorrect username or password.")
		return
	}
	startSession(w, user)
	sendJSON(w, http.StatusOK, map[string]any{"id": user.ID, "username": user.Username, "role": user.Role})
}

func apiListHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := apiUser(w, r); !ok {
		return
	}
	students, err := listStudents()
	if err != nil {
		log.Println(err)
		sendError(w, http.StatusInternalServerError, "Server error.")
		return
	}
	sendJSON(w, http.StatusOK, students)
}

func apiGetHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := apiUser(w, r); !ok {
		return
	}
	id, ok := apiID(w, r)
	if !ok {
		return
	}
	student, err := getStudent(id)
	if err != nil {
		sendError(w, http.StatusNotFound, "Student not found.")
		return
	}
	sendJSON(w, http.StatusOK, student)
}

func apiCreateHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := apiUser(w, r); !ok {
		return
	}
	s, ok := readStudent(w, r)
	if !ok {
		return
	}
	result, err := db.Exec("INSERT INTO students (nim, name, major_id) VALUES (?, ?, ?)",
		s.NIM, s.Name, s.MajorID)
	if err != nil {
		sendError(w, http.StatusUnprocessableEntity, saveMessage(err))
		return
	}
	newID, _ := result.LastInsertId()
	created, _ := getStudent(int(newID))
	sendJSON(w, http.StatusCreated, created) // 201 Created
}

func apiUpdateHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := apiUser(w, r); !ok {
		return
	}
	id, ok := apiID(w, r)
	if !ok {
		return
	}
	if _, err := getStudent(id); err != nil {
		sendError(w, http.StatusNotFound, "Student not found.")
		return
	}
	s, ok := readStudent(w, r)
	if !ok {
		return
	}
	_, err := db.Exec("UPDATE students SET nim = ?, name = ?, major_id = ? WHERE id = ?",
		s.NIM, s.Name, s.MajorID, id)
	if err != nil {
		sendError(w, http.StatusUnprocessableEntity, saveMessage(err))
		return
	}
	updated, _ := getStudent(id)
	sendJSON(w, http.StatusOK, updated)
}

func apiDeleteHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := apiUser(w, r)
	if !ok {
		return
	}
	if user.Role != "admin" {
		sendError(w, http.StatusForbidden, "Admins only.") // 403: known user, wrong role
		return
	}
	id, ok := apiID(w, r)
	if !ok {
		return
	}
	result, err := db.Exec("DELETE FROM students WHERE id = ?", id)
	if err != nil {
		log.Println(err)
		sendError(w, http.StatusInternalServerError, "Server error.")
		return
	}
	if n, _ := result.RowsAffected(); n == 0 {
		sendError(w, http.StatusNotFound, "Student not found.")
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204: done, nothing to send back
}
