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

	_, err = db.Exec(`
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
