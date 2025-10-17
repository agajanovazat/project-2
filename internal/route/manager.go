package route

import (
	"context"
	"project-2/internal/handler"
	"project-2/internal/repository"
	"project-2/internal/services"
	"project-2/pkg/auth"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Init(ctx *context.Context, app *fiber.App, dbPool *pgxpool.Pool) {
	userRepo := repository.NewUserRepository(ctx, dbPool)
	userService := services.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)
	userGroup := app.Group("/users")
	initUserRoutes(userGroup,userHandler)

	authRepo:=repository.NewAuthRepository(ctx,dbPool)
	authService:=services.NewAuthService(authRepo)
	authHandler:=handler.NewAuthHandler(authService)
	authGroup:=app.Group("/auth")

	initAuthRoutes(authGroup,authHandler)
}

func initUserRoutes(routeGroup fiber.Router,handler *handler.UserHandler){
	routeGroup.Post("",handler.CreateUserHandler)
	routeGroup.Get("/profile",auth.TokenGuard,handler.GetUserProfileHandler)
	routeGroup.Post("/tasks",auth.TokenGuard,handler.CreateTaskHandler)
	routeGroup.Get("/tasks",auth.TokenGuard,handler.GetUserTasksHandler)
	routeGroup.Get("/tasks/:id",handler.GetTaskByIDHandler)
	routeGroup.Put("/tasks",auth.TokenGuard,handler.UpdateTaskHandler)
	routeGroup.Post("/tasks/:id",auth.TokenGuard,handler.TaskChangeStatusHandler)
	routeGroup.Delete("/tasks/:id",auth.TokenGuard,handler.DeleteTaskHandler)
	routeGroup.Get("/completed",auth.TokenGuard,handler.GetUserTasksCompletedHandler)
}


func initAuthRoutes(routeGroup fiber.Router, handler *handler.AuthHandler) {
	routeGroup.Post("/user-login", handler.UserLogin)
	routeGroup.Post("/user-refresh-token", handler.UserRefreshToken)
}