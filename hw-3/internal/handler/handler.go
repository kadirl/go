package handler

import (
	"hw3/internal/service"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type Handlers interface {
	GetStudentByID(ctx echo.Context) error
	GetAllClassSchedule(ctx echo.Context) error
	GetScheduleByGroupID(ctx echo.Context) error
}

type Handler struct {
	svc service.IService
}

func NewHandler(svc service.IService) *Handler {
	return &Handler{
		svc: svc,
	}
}


func (h *Handler) GetStudentByID(ctx echo.Context) error {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid student id",
		})
	}

	student, err := h.svc.GetStudentByID(ctx.Request().Context(), id)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, map[string]string{
			"error": "student not found",
		})
	}

	return ctx.JSON(http.StatusOK, student)
}


func (h *Handler) GetAllClassSchedule(ctx echo.Context) error {
	schedules, err := h.svc.GetAllSchedules(ctx.Request().Context())
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to retrieve schedules",
		})
	}

	return ctx.JSON(http.StatusOK, schedules)
}


func (h *Handler) GetScheduleByGroupID(ctx echo.Context) error {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid group id",
		})
	}

	schedules, err := h.svc.GetSchedulesByGroupID(ctx.Request().Context(), id)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, map[string]string{
			"error": "schedules not found",
		})
	}

	return ctx.JSON(http.StatusOK, schedules)
}