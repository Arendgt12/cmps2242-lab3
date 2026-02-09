package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// homeHandler
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Shapes API"))
}

// healthHandler
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Server is running"))
}

// aboutHandler
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Jael Johnson"))
}

// timeHandler
func timeHandler(w http.ResponseWriter, r *http.Request) {
	currentTime := time.Now().Format(time.RFC1123)
	w.Write([]byte("Current server time: " + currentTime))
}

// QuoteHandler for fun a lines with the February vibe
func quoteHandler(w http.ResponseWriter, r *http.Request) {
	quotes := []string{
		"Love doesn't make the world go 'round. Love is what makes the ride worthwhile. - Franklin P. Jones",
		"Where there is love there is life. - Mahatma Gandhi",
		"Love is composed of a single soul inhabiting two bodies. - Aristotle",
	}

	// Pick a random quote from the list
	randomIndex := rand.Intn(len(quotes))
	w.Write([]byte(quotes[randomIndex]))
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/about", aboutHandler)
	http.HandleFunc("/time", timeHandler)

	//Custom Handler
	http.HandleFunc("/quote", quoteHandler)

	fmt.Println("Server starting on :8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("Error starting server: %s\n", err)
	}
}
