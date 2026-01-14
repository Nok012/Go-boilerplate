package controllers

import (
	"net/http"

	"backend-service/internal/domain"
	"backend-service/pkg/utilities/responses"

	"github.com/labstack/echo/v4"
)

// @Summary      Create Student
// @Description  Create a new student record
// @Tags         Students
// @Accept       json
// @Produce      json
// @Param        student  body      StudentDTO  true  "Student details"
// @Success      201      {object}  responses.Response
// @Failure      400      {object}  responses.ErrorResponse
// @Failure      500      {object}  responses.ErrorResponse
// @Router       /v1/students [post]
// @Security     X-API-Key
func (h *Controller) CreateStudent(c echo.Context) error {
	var studentDTO StudentDTO
	if err := c.Bind(&studentDTO); err != nil {
		return c.JSON(http.StatusBadRequest, responses.Error(http.StatusBadRequest, err.Error()))
	}

	student := domain.Student{
		FirstName: studentDTO.FirstName,
		LastName:  studentDTO.LastName,
		Email:     studentDTO.Email,
	}

	err := h.uc.CreateStudent(student)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, responses.Error(http.StatusInternalServerError, err.Error()))
	} else {
		return c.JSON(http.StatusCreated, responses.Ok(http.StatusCreated, "Successfully save selling items", nil))
	}
}
