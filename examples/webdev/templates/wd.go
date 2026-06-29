package main

import (
	"html/template"
	"net/http"
)

func index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
	}
	ts, _ := template.ParseFiles("./index.html")
	ts.Execute(w, nil)
}

func second(w http.ResponseWriter, r *http.Request) {
	ts, _ := template.ParseFiles("./second.html")
	ts.Execute(w, nil)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", index)
	mux.HandleFunc("/second", second)
	http.ListenAndServe(":8080", mux)
}
