package auth_service

import (
	"fmt"
	"gardener_social_media/models"
	"gardener_social_media/models/users"
	"gardener_social_media/services/user_service"
	"os"

	"github.com/gofrs/uuid/v5"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func CheckLogin(email string, password string) (models.User, error) {
	user, err := users.ReadOneByEmail(email)
	if err != nil {
		return models.User{}, err
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))

	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

func GenerateToken(user models.User) (string, error) {

	key := []byte(os.Getenv("SECRET_KEY"))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"name":  user.Name,
			"email": user.Email,
			"admin": user.Admin,
			"id":    user.Id,
		})
	signedToken, err := token.SignedString(key)

	if err != nil {
		fmt.Println("Key signing err: ", err)
		return "", err
	}

	return signedToken, nil
}

func keyfunc(token *jwt.Token) (any, error) {
	return []byte(os.Getenv("SECRET_KEY")), nil
}

func CheckToken(authorization string) (models.UserDTO, error) {
	token, err := jwt.Parse(
		authorization,
		keyfunc,
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}))
	if err != nil {
		return models.UserDTO{}, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok{
		user := models.UserDTO{}
		if userId,ok := claims["id"].(string); ok{
			convertedUuid, err := uuid.FromString(userId)
			if err == nil {
				user.Id = &convertedUuid
			}
		}
		if email,ok := claims["email"].(string); ok{
			user.Email = email
		}
		if admin,ok := claims["admin"].(bool); ok{
			user.Admin = admin
		}
		if name,ok := claims["name"].(string); ok{
			user.Name = name
		}
		return  user, err
	}
	return models.UserDTO{}, err
}

func RegisterWithToken(partialUser models.User) (string, error) {
	user, err := user_service.CreateUser(partialUser)
	if err != nil {
		return "", err
	}
	return GenerateToken(user)
}

func ChangeWithToken(changedUser models.User, skipHashing bool) (string, error){
	user, err := user_service.Update(changedUser, skipHashing)
	if err != nil {
		return "", err
	}
	return GenerateToken(user)
}
