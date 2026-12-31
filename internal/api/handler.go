package api

import (
	"fmt"
	"net/http"
)

func SearchRelatedLibaries(w http.ResponseWriter, r *http.Request) {
	Parm := r.URL.Query()
	search := Parm.Get("q")
	w.WriteHeader(http.StatusAccepted)
	fmt.Println(search)

}

func SimplfiedDocumentation(w http.ResponseWriter, r *http.Request) {
}
