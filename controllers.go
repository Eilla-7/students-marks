package main

import "net/http"

type PageData struct {
	Students []Student
	Error    string
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/marks/", http.StatusSeeOther)
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	var data PageData

	if r.Method == http.MethodPost {
		id := r.FormValue("id")
		name := r.FormValue("name")
		mark := r.FormValue("mark")

		_, err := db.Exec(
			"INSERT INTO marks (id, name, mark) VALUES (?, ?, ?)",
			id, name, mark,
		)

		if err != nil {
			data.Error = "Student ID already exists"
		}
	}

	rows, err := db.Query("SELECT id, name, mark FROM marks")
	if err != nil {
		data.Error = "Unable to load student list"
		tmpl.Execute(w, data)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Name, &s.Mark); err != nil {
			data.Error = "Error reading data"
			break
		}
		data.Students = append(data.Students, s)
	}

	tmpl.Execute(w, data)
}
