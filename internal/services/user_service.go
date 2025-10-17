package services

import (
	"net/http"

	"project-2/internal/models"
	"project-2/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	s := UserService{
		repo: repo,
	}
	return &s
}

func (s *UserService) CreateUser(req models.CreateUserReq) models.Response {
	hashedPassword,err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}
	req.Password = string(hashedPassword)
	err= s.repo.CreateUser(req)

	if err != nil {
		return models.Response{
			Error:  err,
			Status: http.StatusInternalServerError,
			Data: nil,
		}
	}
	return models.Response{
		Status: http.StatusOK,
		Data:   models.SuccessfulyCreated,
	}
}

func (s *UserService) GetUserProfile(id int) models.Response {
	data, err := s.repo.GetUserProfile(id)
	if err != nil {
		return models.Response{
			Error:  err,
			Status: http.StatusInternalServerError,
		}
	}
	return models.Response{
		Status: http.StatusOK,
		Data:   data,
	}
}

func (s *UserService) CreateTask(req models.CreateTaskReq) models.Response {
	err := s.repo.CreateTask(req)
	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}
	return models.Response{
		Status: 200,
		Data:   req,
	}
}

func (s *UserService) GetUserTasks(userID int) models.Response {
	data, err := s.repo.GetUserTasks(userID)
	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}
	return models.Response{
		Status: 200,
		Data:   data,
	}
}

func (s *UserService) GetTaskByID(id int) models.Response {
	data, err := s.repo.GetTaskByID(id)
	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}
	return models.Response{
		Status: 200,
		Data:   data,
	}
}

func (s *UserService) UpdateTask(t models.Task) models.Response {
	err := s.repo.UpdateTask(t)
	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}
	return models.Response{
		Status: 200,
		Data:   t,
	}
}

func (s *UserService) TaskChangeStatus(id int) models.Response {
	err := s.repo.TaskChangeStatus(id)
	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}
	return models.Response{
		Status: 200,
		Data:   id,
	}
}

func (s *UserService) DeleteTask(id int) models.Response {
	err := s.repo.DeleteTask(id)
	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}
	return models.Response{
		Status: 200,
		Data:   id,
	}
}

func (s *UserService) GetUserTasksCompleted(userID int) models.Response {
	data, err := s.repo.GetUserTasksCompleted(userID)
	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}
	return models.Response{
		Status: 200,
		Data:   data,
	}
}
