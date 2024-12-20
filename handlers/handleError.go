package handlers

import (
	"net/http" // Package for handling HTTP requests and responses
)

// RenderErrorTemplate renders the "errors.html" template with a given status code and error message
func RenderErrorTemplate(w http.ResponseWriter, statusCode int, message string) {
	// Set the HTTP response status code to the provided value
	w.WriteHeader(statusCode)

	// Define the data structure to pass to the template.
	// It contains:
	// - StatusCode: The HTTP status code to display (e.g., 404, 500)
	// - Message: A human-readable error message describing the issue
	data := struct {
		StatusCode int
		Message    string
	}{
		StatusCode: statusCode,
		Message:    message,
	}

	// Attempt to render the "errors.html" template with the data provided
	if err := Templates.ExecuteTemplate(w, "errors.html", data); err != nil {
		// If an error occurs while rendering the template, log a generic error response
		// Send a 500 Internal Server Error with a basic error message
		http.Error(w, "Error rendering error page", http.StatusInternalServerError)
	}
}
