package main

import (
	"fmt"
	"net/http"
	"text/template"
)

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/ascii", ascii)
	fmt.Println("server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)

}

func home(res http.ResponseWriter, req *http.Request) {
	if req.URL.Path != "/" {
		http.Error(res, "404 not found", http.StatusNotFound)
		return
	}

	if req.Method != "GET" {
		http.Error(res, "404 not found", 404)
		return
	}

	temp, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(res, "server error", http.StatusInternalServerError)
		return
	}

	temp.Execute(res, nil)

}

func ascii(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "bad request", 400)
		return
	}

	if req.Method == "POST" {
		user := req.FormValue("texting")
		input_banner := req.FormValue("banner")

		if user == "" || input_banner == "" {
			http.Error(res, "missing text or banner", 400)
			return
		}

		banner, err := LoadBanner(input_banner)
		if err != nil {
			http.Error(res, err.Error(), 404)
			return
		}

		result := GenerateArt(user, banner)

		fmt.Fprintln(res, result)

	}
}
