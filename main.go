package main

import (
	"log"
	"net/http"
)

func main() {
	InitDB()

	http.HandleFunc("/", redirectHandler)
	http.HandleFunc("/marks/", listHandler)

	log.Println("Server starting on http://localhost:10055/marks")
	log.Fatal(http.ListenAndServe(":10055", nil))
}
