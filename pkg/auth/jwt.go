package auth

import (
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func CreateToken(id int,role string,
	expiration time.Duration,secret_key string)string{
		unixTime:=time.Now().Add(expiration).Unix()
		token:=jwt.NewWithClaims(jwt.SigningMethodHS256,jwt.MapClaims{
			"id":id,
			"exp":unixTime,
			"role":role,
		})
		tokenString,err:=token.SignedString([]byte(secret_key))
		if err!=nil{
			log.Println("Error tokenSigned_Striing")
			return ""
		}
		return tokenString	
}

func CreateRefreshAccsessToken(id int,role string)(string,string){
	access_Token:=CreateToken(id,role,ENV.ACCESS_TIME,ENV.ACCESS_KEY)
	refresh_Token:=CreateToken(id,role,ENV.REFRESH_TIME,ENV.REFRESH_KEY)

	return access_Token,refresh_Token
}

func HashPassword(password string)string{
	hashedPassword,_:=bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost)

	return string(hashedPassword)
}