package api

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Server struct {
	e    *echo.Echo
	port string
}

func (s *Server) Start() (*echo.Echo, error) {
	s.e = echo.New()
	router := NewRouter(s.e)
	router.InitRoutes()
	go func() {
		if err := s.e.Start(":" + s.port); err != http.ErrServerClosed {
			s.e.Logger.Fatal(err)
		}
	}()
	return s.e, nil

}

func NewServer(port string) *Server {
	return &Server{port: port}
}
