package api

import (
	"fmt"
	"net/http"
)

func SearchRelatedLibaries(w http.ResponseWriter, r *http.Request) {
	Parm := r.URL.Query()
	search := Parm.Get("q")
	language := Parm.Get("l")
	w.WriteHeader(http.StatusAccepted)
	fmt.Println(search)
	fmt.Println(language)

}

func SimplfiedDocumentation(w http.ResponseWriter, r *http.Request) {
}

func MainPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./static/index.html")
}
