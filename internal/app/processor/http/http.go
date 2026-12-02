package rprocessor

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"github.com/PrototypeSirius/catalog-service/internal/app/config/section"
	rhandler "github.com/PrototypeSirius/catalog-service/internal/app/handler/http"
)

type httpProc struct {
	server http.Server
	addr   string
}

func NewHTTP(hHealth rhandler.Health, cfg section.ProcessorWebServer) *httpProc {
	r := mux.NewRouter()
	r.NotFoundHandler = http.HandlerFunc(handlerNotFound)
	vGenericRegHealthCheck(r, hHealth)
	_ = r.Walk(walkRouter)
	p := httpProc{addr: fmt.Sprintf(":%d", cfg.ListenPort)}
	p.server.Addr = p.addr
	p.server.Handler = r
	return &p
}

func (p *httpProc) ServerRun() error {
	log.Printf("Strting HTTP server on %s", p.addr)
	return p.server.ListenAndServe()
}
