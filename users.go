package main

import (
	"log"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func usersHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := needAdmin(w, r)
	if !ok {
		return
	}
	page := Page{User: user}

	if r.Method == "POST" {
		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")
		role := r.FormValue("role")

		if username == "" {
			page.Message = "Username is required."
		} else if len(password) < 6 {
			page.Message = "Password must be at least 6 characters."
		} else if role != "admin" && role != "staff" {
			page.Message = "Invalid role."
		} else {
			// Store the hash. The real password never goes into the database.
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				page.Message = "Password is too long."
			} else {
				_, err = db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)",
					username, string(hash), role)
				if err == nil {
					page.Message = "User added successfully."
					page.Success = true
				} else if strings.Contains(err.Error(), "Duplicate entry") {
					page.Message = "Username is already taken."
				} else {
					log.Println(err)
					page.Message = "Could not add the user."
				}
			}
		}
	}

	// The password column stays out of this query, so it cannot leak into the page.
	rows, err := db.Query("SELECT id, username, role FROM users ORDER BY id")
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Username, &u.Role)
		page.Users = append(page.Users, u)
	}
	tpl.ExecuteTemplate(w, "users.html", page)
}
