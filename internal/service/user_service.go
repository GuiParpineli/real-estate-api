package service

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
	"html"
	"real-estate-api/internal/data"
	"real-estate-api/internal/model"
	"log"
	"strings"
)

func VerifyPassword(password, hashedPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

func LoginCheck(username string, password string) (string, error) {
	var err error
	u := model.User{}
	err = data.DB.Model(model.User{}).Where("username = ?", username).Take(&u).Error
	if err != nil {
		return "", err
	}
	err = VerifyPassword(password, u.Password)
	if err != nil && errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return "", err
	}
	token, err := GenerateToken(u.ID)
	if err != nil {
		return "", err
	}
	return token, nil
}

func ChangePassword(u *model.User, newPassword string) error {
	var userSaved = model.User{}
	if err := data.DB.First(&userSaved, u.ID).Error; err != nil {
		log.Printf("Error when found user: %v", err)
		return err
	}
	if err := VerifyPassword(u.Password, userSaved.Password); err != nil {
		log.Printf("Erro ao verificar senha: %v", err)
		return err
	}
	hashedPassword, err :=
		bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Erro ao gerar hash: %v", err)
		return err
	}
	userSaved.Password = string(hashedPassword)
	err = data.DB.Save(&userSaved).Error
	if err != nil {
		log.Printf("Erro ao salvar Usuario: %v", err)
		return err
	}
	return nil
}

func SaveUser(u *model.User) (*model.User, error) {
	var err error
	err = beforeSave(u)
	err = data.DB.Create(&u).Error
	if err != nil {
		log.Printf("Erro ao salvar Usuario: %v", err)
		return &model.User{}, err
	}
	return u, nil
}

func beforeSave(u *model.User) error {
	hashedPassword, err :=
		bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Erro ao gerar hash: %v", err)
		return err
	}
	u.Password = string(hashedPassword)
	u.Username = html.EscapeString(strings.TrimSpace(u.Username))
	return nil
}

func GetUserByID(uid uint) (model.User, error) {
	var u model.User
	if err := data.DB.First(&u, uid).Error; err != nil {
		log.Printf("Erro ao buscar usuario: %v", err)
		return u, errors.New("user not found")
	}
	PrepareGive(&u)
	return u, nil
}

func PrepareGive(u *model.User) {
	u.Password = ""
}

func GetAllUsers() ([]model.User, error) {
	var users []model.User
	if err := data.DB.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}
