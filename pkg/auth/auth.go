package auth

import (
	"log"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func TokenGuard(c *fiber.Ctx) error {
	authorization := c.Get("Authorization")
	if authorization == "" {
		return c.Status(http.StatusUnauthorized).JSON(
			ErrorResponse{Message: "not found any token there"},
		)
	}
	bearer := strings.Split(authorization,"Bearer ")
	if len(bearer) < 2 {
		return c.Status(http.StatusUnauthorized).JSON(
			ErrorResponse{Message: "not found any token there"},
		)
	}
	token := bearer[1]
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(token, claims,
		func(t *jwt.Token) (any, error) {
			return []byte(ENV.ACCESS_KEY), nil
		})
	if err != nil {
		log.Println("Error:", err.Error())
		return c.Status(http.StatusUnauthorized	).JSON(
			ErrorResponse{Message: err.Error()},
		)
	}	
	
	c.Locals("id", int(claims["id"].(float64)))
	c.Locals("role", claims["role"].(string))
	return c.Next()
}
func RefreshTokenGuard(c *fiber.Ctx)error{
	authorization:=c.Get("Authorization")
	if authorization==""{
		return c.Status(http.StatusUnauthorized).JSON(
			ErrorResponse{Message: "not found any refreshToken there"},
		)
	}
	bearer:=strings.Split("Bearer",authorization)
	if len(bearer)<2{
		return c.Status(http.StatusUnauthorized).JSON(
			ErrorResponse{Message: "not found any refreshToken there"},
		)
	}
	refreshToken:=bearer[1]
	claims:=jwt.MapClaims{}
	_,err:=jwt.ParseWithClaims(refreshToken,claims,
	func(t *jwt.Token) (any, error) {
		return []byte(ENV.REFRESH_KEY),nil
	})
	if err!=nil{
		log.Fatal("RefreshToken Error:",err.Error())
		return c.Status(http.StatusUnauthorized).JSON(
			ErrorResponse{Message: err.Error()},
		)
	}
	c.Locals("id",int(claims["id"].(float64)))
	c.Locals("role",claims["role"].(string))
	return c.Next()
}

func AdminGuard(c *fiber.Ctx)error{
	role,ok:=c.Locals("role").(string)
	if !ok|| role!="admin"{
		return c.SendStatus(http.StatusUnauthorized)
	}
	return c.Next()
}