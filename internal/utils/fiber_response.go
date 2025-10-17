package utils

import (
	"project-2/internal/logger"
	"project-2/internal/models"

	"github.com/gofiber/fiber/v2"
)

func FiberResponse(c *fiber.Ctx, data *models.Response) error {

	switch data.Status {
	case 0:
		return c.Status(200).JSON(data.Data)

	case 200:
		return c.Status(200).JSON(data.Data)

	case 201:
		return c.Status(201).JSON(data.Data)

	case 400:
		logger.Logger.Err(data.Error)

		return c.Status(400).JSON(models.ResultMessage{
			Tk: models.InvalidInput.Message.Tk,
			Ru: models.InvalidInput.Message.Ru,
			En: data.Error.Error(),
		})

	case 401:
		logger.Logger.Err(data.Error)
		return c.Status(401).JSON(models.ResultMessage{
			Tk: models.Unauthorized.Message.Tk,
			Ru: models.Unauthorized.Message.Ru,
			En: data.Error.Error(),
		})

	case 402:
		logger.Logger.Err(data.Error)
		return c.Status(402).JSON(models.ResultMessage{
			Tk: models.PaymentRequired.Message.Tk,
			Ru: models.PaymentRequired.Message.Ru,
			En: data.Error.Error(),
		})

	case 403:
		logger.Logger.Err(data.Error)
		return c.Status(403).JSON(models.ResultMessage{
			Tk: models.Forbidden.Message.Tk,
			Ru: models.Forbidden.Message.Ru,
			En: data.Error.Error(),
		})

	case 404:
		logger.Logger.Err(data.Error)
		return c.Status(404).JSON(models.ResultMessage{
			Tk: models.NotFound.Message.Tk,
			Ru: models.NotFound.Message.Ru,
			En: data.Error.Error(),
		})

	case 409:
		logger.Logger.Err(data.Error)
		return c.Status(409).JSON(models.ResultMessage{
			Tk: models.Conflict.Message.Tk,
			Ru: models.Conflict.Message.Ru,
			En: data.Error.Error(),
		})

	default:
		logger.Logger.Err(data.Error)
		return c.Status(500).JSON(models.ServerError{
			Message: models.ResultMessage{
				Tk: models.InternalServerError.Message.Tk,
				Ru: models.InternalServerError.Message.Ru,
				En: data.Error.Error(),
			},
		})

	}

}
