package rprocessor

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func reg(r *mux.Router, method, path string, handler http.Handler) {
	r.Methods(method).Path(path).Handler(handler)
}

func walkRouter(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
	method, err := route.GetMethods()
	if err != nil {
		return err
	}
	path, err := route.GetPathTemplate()
	if err != nil {
		return err
	}
	log.Printf("%v %s", method, path)
	return nil
}
