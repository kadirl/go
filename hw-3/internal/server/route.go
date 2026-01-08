package server

import (
	"net/http"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

func (s *Server) routeApiV1(r *echo.Echo) {
	apiv1 := r.Group("api/v1")
	apiv1.GET("/student/:id", s.handlers.university.GetStudentByID)
	apiv1.GET("/all_class_schedule", s.handlers.university.GetAllClassSchedule)
	apiv1.GET("/schedule/group/:id", s.handlers.university.GetScheduleByGroupID)
}

func (s *Server) routeSwagger(r *echo.Echo) {
	r.GET("/swagger/*", echoSwagger.WrapHandler)
}

func (s *Server) routeHealth(r *echo.Echo) {
	r.GET("/ready", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})
	r.GET("/live", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})
}