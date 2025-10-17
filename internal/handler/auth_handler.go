package handler

import (
	"net/http"
	"project-2/internal/models"
	"project-2/internal/services"
	"project-2/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	s *services.AuthService
}

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	h := AuthHandler{
		s: service,
	}
	return &h
}

func (h *AuthHandler) UserLogin(c *fiber.Ctx) error {
	var req models.LoginUser
	err := c.BodyParser(&req)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return utils.FiberResponse(c, &models.Response{
			Error:  err,
			Status: http.StatusBadRequest,
		})
	}
	data := h.s.LoginUser(req)
	return utils.FiberResponse(c, &data)
}

func (h *AuthHandler) UserRefreshToken(c *fiber.Ctx) error {
	authorization := c.Get("Authorization")
	data := h.s.UserRefreshToken(authorization)
	return utils.FiberResponse(c, data)
}

