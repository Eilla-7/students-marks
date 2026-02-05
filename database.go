package main

import (
	"database/sql"
	"html/template"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
)

type Student struct {
	ID   string
	Name string
	Mark int
}

var db *sql.DB
var tmpl = template.Must(template.ParseFiles("statics/index.html"))

func InitDB() {
	cfg := mysql.NewConfig()
	cfg.User = os.Getenv("DBUSER")
	cfg.Passwd = os.Getenv("DBPASS")
	cfg.Net = "tcp"
	cfg.Addr = "127.0.0.1:3306"
	cfg.DBName = os.Getenv("DBNAME")

	var err error
	db, err = sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}

	pingErr := db.Ping()
	if pingErr != nil {
		log.Fatal(pingErr)
	}
	_, err = db.Exec("CREATE DATABASE IF NOT EXISTS studentsDb")
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec("USE studentsDb")
	if err != nil {
		log.Fatal(err)
	}
	createTables()

}

func createTables() {
	_, err := db.Exec(`
    CREATE TABLE IF NOT EXISTS marks (
        id VARCHAR(50) NOT NULL PRIMARY KEY,
        name VARCHAR(100) NOT NULL,
        mark INT NOT NULL
    	)
	`)
	if err != nil {
		log.Fatal(err)
	}
}

func InsertStudent(s Student) error {
	_, err := db.Exec(
		"INSERT INTO marks (id, name, mark) VALUES (?, ?, ?)",
		s.ID, s.Name, s.Mark,
	)
	return err
}

func GetStudents() ([]Student, error) {
	rows, err := db.Query("SELECT id, name, mark FROM marks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student

	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Name, &s.Mark); err != nil {
			return nil, err
		}
		students = append(students, s)
	}

	return students, nil
}
