package api

import (
	"database/sql"
	"net/http"
)

type Server struct {
	Mux *http.ServeMux
	Db  *sql.DB
}

func NewServer(db *sql.DB) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /lib-query/", SearchRelatedLibaries)
	mux.HandleFunc("GET /lib-doc/", SimplfiedDocumentation)
	mux.HandleFunc("Get /", MainPage)

	return &Server{
		Mux: mux,
		Db:  db,
	}
}
