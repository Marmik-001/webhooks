package main

import (
	"fmt"
	"html"
	"net/http"
)

func main() {

	mux := http.NewServeMux()

	http.HandleFunc("/bar", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, %q", html.EscapeString(r.URL.Path))
	})

	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}

}
