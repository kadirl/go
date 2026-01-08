package server

import (
	"hw3/internal/handler"
)

type ServerHandlers struct {
	university *handler.Handler
}

func newHandlers(svc *ServerServices) (*ServerHandlers, error) {

	h := &ServerHandlers{}
	h.university = handler.NewHandler(svc.Srv)

	return h, nil
}