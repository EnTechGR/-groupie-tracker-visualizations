package main

import (
	"fmt"
	"groupie-tracker/handlers"
	"log"
	"net/http"
	"os"
)

func main() {
	os.Setenv("myData", "https://groupietrackers.herokuapp.com/api/artists")

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/artist/", handlers.HandleArtist)
	http.HandleFunc("/filter", handlers.FilterArtistsHandler)
	// Search route handler - handles search requests from users.
	http.HandleFunc("/search", handlers.SearchHandler)
	// Suggest route handler - provides suggestions for user input (e.g., autocomplete).
	http.HandleFunc("/suggest", handlers.SuggestHandler)
	fmt.Println("Server is running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
