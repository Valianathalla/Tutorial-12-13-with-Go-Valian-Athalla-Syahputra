package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"
)

// The JOIN adds the major name to each student.
const studentSQL = `
SELECT s.id, s.nim, s.name, s.major_id, m.name
FROM students s
JOIN majors m ON s.major_id = m.id`

func listStudents() ([]Student, error) {
	rows, err := db.Query(studentSQL + " ORDER BY s.id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Student{} // an empty list becomes [] in JSON, not null
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.NIM, &s.Name, &s.MajorID, &s.MajorName); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func getStudent(id int) (Student, error) {
	var s Student
	err := db.QueryRow(studentSQL+" WHERE s.id = ?", id).
		Scan(&s.ID, &s.NIM, &s.Name, &s.MajorID, &s.MajorName)
	return s, err
}

func getMajors() ([]Major, error) {
	rows, err := db.Query("SELECT id, name FROM majors ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Major
	for rows.Next() {
		var m Major
		if err := rows.Scan(&m.ID, &m.Name); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, nil
}

// checkStudent returns an error message, or "" when the data is fine.
func checkStudent(s Student) string {
	if s.NIM == "" {
		return "NIM is required."
	}
	for _, c := range s.NIM {
		if c < '0' || c > '9' {
			return "NIM must be a valid number!"
		}
	}
	if s.Name == "" {
		return "Name is required."
	}
	if s.MajorID == 0 {
		return "Please choose a major."
	}
	return ""
}

// saveMessage turns a database error into text a person can read.
func saveMessage(err error) string {
	if strings.Contains(err.Error(), "foreign key") {
		return "That major does not exist."
	}
	log.Println(err)
	return "Could not save the student."
}

// studentFromForm reads the form fields into a Student.
func studentFromForm(r *http.Request) Student {
	majorID, _ := strconv.Atoi(r.FormValue("major_id"))
	return Student{
		NIM:     strings.TrimSpace(r.FormValue("nim")),
		Name:    strings.TrimSpace(r.FormValue("name")),
		MajorID: majorID,
	}
}

// ---------- Pages ----------

func indexHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := needLogin(w, r)
	if !ok {
		return
	}
	students, err := listStudents()
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	tpl.ExecuteTemplate(w, "index.html", Page{User: user, Students: students})
}

func createHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := needLogin(w, r)
	if !ok {
		return
	}
	majors, _ := getMajors()
	page := Page{User: user, Majors: majors, Title: "Add Student", Action: "/create"}

	if r.Method == "POST" {
		page.Student = studentFromForm(r)
		page.Error = checkStudent(page.Student)
		if page.Error == "" {
			// The ? marks keep user input out of the SQL text. This stops SQL injection.
			_, err := db.Exec("INSERT INTO students (nim, name, major_id) VALUES (?, ?, ?)",
				page.Student.NIM, page.Student.Name, page.Student.MajorID)
			if err == nil {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
			page.Error = saveMessage(err)
		}
	}
	tpl.ExecuteTemplate(w, "form.html", page)
}

func editHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := needLogin(w, r)
	if !ok {
		return
	}
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	student, err := getStudent(id)
	if err != nil {
		http.Error(w, "Student not found.", http.StatusNotFound)
		return
	}
	majors, _ := getMajors()
	page := Page{User: user, Student: student, Majors: majors,
		Title: "Edit Student", Action: "/edit?id=" + strconv.Itoa(id)}

	if r.Method == "POST" {
		page.Student = studentFromForm(r)
		page.Student.ID = id
		page.Error = checkStudent(page.Student)
		if page.Error == "" {
			_, err := db.Exec("UPDATE students SET nim = ?, name = ?, major_id = ? WHERE id = ?",
				page.Student.NIM, page.Student.Name, page.Student.MajorID, id)
			if err == nil {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
			page.Error = saveMessage(err)
		}
	}
	tpl.ExecuteTemplate(w, "form.html", page)
}

// Only admins can delete. The button is hidden for staff, and this check blocks them too.
func deleteHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := needAdmin(w, r); !ok {
		return
	}
	id, _ := strconv.Atoi(r.FormValue("id"))
	if _, err := db.Exec("DELETE FROM students WHERE id = ?", id); err != nil {
		log.Println(err)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
