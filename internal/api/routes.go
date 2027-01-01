package api

import (
	"database/sql"
	"net/http"
)

type Server struct {
	Mux *http.ServeMux
	Db  *sql.DB
}

func NewServer() *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/lib-query/", SearchRelatedLibaries)
	mux.HandleFunc("/lib-doc/", SimplfiedDocumentation)

	return &Server{
		Mux: mux,
	}
}
