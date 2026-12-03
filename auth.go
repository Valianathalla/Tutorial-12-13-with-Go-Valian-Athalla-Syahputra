package main

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

// Sessions live in memory: token -> user. A server restart logs everyone out.
var sessions = map[string]User{}
var sessionsLock sync.Mutex // several requests can touch the map at once

func newToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// startSession saves the user on the server and gives the browser a random token.
func startSession(w http.ResponseWriter, user User) {
	token := newToken()
	sessionsLock.Lock()
	sessions[token] = user
	sessionsLock.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    token,
		Path:     "/",
		HttpOnly: true,                 // JavaScript cannot read this cookie
		SameSite: http.SameSiteLaxMode, // other sites cannot send it with a POST
	})
}

// getUser returns the logged-in user for this request, if there is one.
func getUser(r *http.Request) (User, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return User{}, false
	}
	sessionsLock.Lock()
	defer sessionsLock.Unlock()
	user, ok := sessions[cookie.Value]
	return user, ok
}

// needLogin sends visitors without a session to the login page.
func needLogin(w http.ResponseWriter, r *http.Request) (User, bool) {
	user, ok := getUser(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
	return user, ok
}

// needAdmin also checks the role. Staff users get a 403 error.
func needAdmin(w http.ResponseWriter, r *http.Request) (User, bool) {
	user, ok := needLogin(w, r)
	if !ok {
		return user, false
	}
	if user.Role != "admin" {
		http.Error(w, "403 - This page is for admins only.", http.StatusForbidden)
		return user, false
	}
	return user, true
}

// checkLogin compares the password with the stored bcrypt hash.
func checkLogin(username, password string) (User, bool) {
	var user User
	var hash string
	err := db.QueryRow("SELECT id, username, password, role FROM users WHERE username = ?", username).
		Scan(&user.ID, &user.Username, &hash, &user.Role)
	if err != nil {
		return User{}, false
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return User{}, false
	}
	return user, true
}

// createFirstAdmin runs at startup. With an empty users table it adds admin / admin123.
func createFirstAdmin() {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count > 0 {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)",
		"admin", string(hash), "admin")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("First admin created. Username: admin, password: admin123. Change it later.")
}

// ---------- Login and logout pages ----------

func loginHandler(w http.ResponseWriter, r *http.Request) {
	page := Page{}
	if r.Method == "POST" {
		user, ok := checkLogin(r.FormValue("username"), r.FormValue("password"))
		if ok {
			startSession(w, user)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		// The same message for a wrong username and a wrong password.
		page.Error = "Incorrect username or password."
	}
	tpl.ExecuteTemplate(w, "login.html", page)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session_id"); err == nil {
		sessionsLock.Lock()
		delete(sessions, cookie.Value)
		sessionsLock.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
