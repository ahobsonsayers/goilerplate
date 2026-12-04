package server

import "context"

//go:generate go tool oapi-codegen -config ../oapi.config.yaml ../schema/openapi.yaml

type Server struct{}

var _ StrictServerInterface = Server{}

func (Server) GetHealth(context.Context, GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Status: Ok}, nil
}

func NewServer() ServerInterface {
	return NewStrictHandler(Server{}, nil)
}
