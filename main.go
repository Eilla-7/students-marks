package main

import (
	"log"
	"net/http"
)

func main() {
	InitDB()

	http.HandleFunc("/", redirectHandler)
	http.HandleFunc("/marks/", listHandler)
	// http.HandleFunc("/marks/add", addHandler)

	log.Println("Server starting on http://localhost:10055/marks")
	log.Fatal(http.ListenAndServe(":10055", nil))
}
