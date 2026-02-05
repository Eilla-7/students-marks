package main

import (
	"net/http"
	"strconv"
)

type PageData struct {
	Students []Student
	Error    string
}

func atoi(v string) int {
	i, _ := strconv.Atoi(v)
	return i
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/marks/", http.StatusSeeOther)
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	var data PageData

	if r.Method == http.MethodPost {
		s := Student{
			ID:   r.FormValue("id"),
			Name: r.FormValue("name"),
			Mark: atoi(r.FormValue("mark")),
		}

		if err := InsertStudent(s); err != nil {
			data.Error = "Student ID already exists"
		}
	}

	students, err := GetStudents()
	if err != nil {
		data.Error = "Unable to load student list"
	} else {
		data.Students = students
	}
	tmpl.Execute(w, data)
}
