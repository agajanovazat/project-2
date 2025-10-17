package handler

import (
	"net/http"
	"project-2/internal/models"
	"project-2/internal/services"
	"project-2/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	s *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
	h := UserHandler{
		s: service,
	}
	return &h
}

func (h *UserHandler) CreateUserHandler(c *fiber.Ctx) error {
	var req models.CreateUserReq
	err := c.BodyParser(&req)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return utils.FiberResponse(c, &models.Response{
			Error:  err,
			Status: http.StatusBadRequest,
			Data:   nil,
		})
	}
	data := h.s.CreateUser(req)
	return utils.FiberResponse(c, &data)
}

func (h *UserHandler) GetUserProfileHandler(c *fiber.Ctx) error {
	userID := c.Locals("id").(int)
	data := h.s.GetUserProfile(userID)
	return utils.FiberResponse(c, &data)
}

func (h *UserHandler) CreateTaskHandler(c *fiber.Ctx) error {
	var req models.CreateTaskReq
	err := c.BodyParser(&req)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return utils.FiberResponse(c, &models.Response{
			Error:  err,
			Status: http.StatusBadRequest,
		})
	}
	data := h.s.CreateTask(req)
	return utils.FiberResponse(c, &data)
}

func (h *UserHandler) GetUserTasksHandler(c *fiber.Ctx) error {
	userID := c.Locals("id").(int)
	data := h.s.GetUserTasks(userID)
	return utils.FiberResponse(c, &data)
}

func (h *UserHandler) GetTaskByIDHandler(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return utils.FiberResponse(c, &models.Response{
			Error:  err,
			Status: http.StatusBadRequest,
		})
	}
	data := h.s.GetTaskByID(id)
	return utils.FiberResponse(c, &data)
}

func (h *UserHandler) UpdateTaskHandler(c *fiber.Ctx) error {
	var t models.Task
	err := c.BodyParser(&t)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return utils.FiberResponse(c, &models.Response{
			Error:  err,
			Status: http.StatusBadRequest,
		})
	}
	data := h.s.UpdateTask(t)
	return utils.FiberResponse(c, &data)
}

func (h *UserHandler) TaskChangeStatusHandler(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return utils.FiberResponse(c, &models.Response{
			Error:  err,
			Status: http.StatusBadRequest,
		})
	}
	data := h.s.TaskChangeStatus(id)
	return utils.FiberResponse(c, &data)
}

func (h *UserHandler) DeleteTaskHandler(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return utils.FiberResponse(c, &models.Response{
			Error:  err,
			Status: http.StatusBadRequest,
		})
	}
	data := h.s.DeleteTask(id)
	return utils.FiberResponse(c, &data)
}

func (h *UserHandler) GetUserTasksCompletedHandler(c *fiber.Ctx) error {
	userID := c.Locals("id").(int)
	data := h.s.GetUserTasksCompleted(userID)
	return utils.FiberResponse(c, &data)
}
