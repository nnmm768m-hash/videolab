package main

import (
	"fmt"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/index.html")
}

func about(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/about.html")
}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/about", about)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web"))))
	fmt.Println("Сервер запущен: http://127.0.0.1:8000")
	fmt.Println(http.ListenAndServe("127.0.0.1:8000", nil))
}
