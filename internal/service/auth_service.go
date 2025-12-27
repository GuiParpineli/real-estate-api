package service

import (
	"log"
	"net/http"
	"real-estate-api/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RegisterInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserPasswordChange struct {
	Username    string `json:"username" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required"`
	OldPassword string `json:"oldPassword" binding:"required"`
	Id          uint   `json:"id"`
}

// Register godoc
// @Summary Register a new user
// @Description Creates a new user account by accepting a username and password.
// @Tags Users
// @Accept json
// @Produce json
// @Param input body RegisterInput true "User registration details"
// @Success 200 {object} map[string]string "message"
// @Failure 400 {object} map[string]string "error"
// @Router /api/v1/public/register/ [post]
func Register(c *gin.Context) {
	var input RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	u := model.User{}

	u.Username = input.Username
	u.Password = input.Password

	_, err := SaveUser(&u)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "validated!"})
}

func RegisterFirstUser() {
	users, err := GetAllUsers()
	if err != nil {
		log.Printf("Falha ao buscar todos usuarios")
	}
	if len(users) == 0 {
		u := model.User{}
		u.Username = "admin"
		u.Password = "123456"
		_, err := SaveUser(&u)
		if err != nil {
			log.Printf("Falha ao salvar usuario")
		}
	}
}

// ChangeUserPassword godoc
// @Summary change a password
// @Description Alter a  password.
// @Tags Users
// @Accept json
// @Produce json
// @Param input body UserPasswordChange true "User registration details"
// @Success 200 {object} map[string]string "message"
// @Failure 400 {object} map[string]string "error"
// @Security BearerAuth
// @Router /api/v1/changePassword/ [post]
func ChangeUserPassword(c *gin.Context) {
	var input = UserPasswordChange{}
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("Error, invalid input: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	user := model.User{
		Username: input.Username,
		Password: input.OldPassword,
		Model:    gorm.Model{ID: input.Id},
	}
	if err := ChangePassword(&user, input.NewPassword); err != nil {
		log.Printf("Error, password not updated: %v", err)
		c.JSON(400, gin.H{"error": "Password not updated"})
		return
	}
	c.JSON(200, gin.H{"message": "Password updated"})
}

// CurrentUser godoc
// @Summary Retrieve current user's information
// @Description Fetches the details of the currently authenticated user based on the provided token.
// @Tags Users
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "message and user data"
// @Failure 400 {object} map[string]string "error"
// @Security BearerAuth
// @Router /api/v1/user/me/ [get]
func CurrentUser(c *gin.Context) {
	userId, err := ExtractTokenID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	u, err := GetUserByID(userId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "success", "data": u})
}

type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login godoc
// @Summary Log in a user
// @Description Verifies the username and password and returns a JWT token if valid.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param input body LoginInput true "Login credentials"
// @Success 200 {object} map[string]string "token"
// @Failure 400 {object} map[string]string "error"
// @Router /api/v1/public/login/ [post]
func Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	u := model.User{}
	u.Username = input.Username
	u.Password = input.Password

	token, err := LoginCheck(u.Username, u.Password)
	if err != nil {
		log.Printf("Erro ao logar: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "username or password is incorrect."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

// VerifyToken godoc
// @Summary Verify Token
// @Description Verifies TOKEN is valid.
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]string "Token is valid"
// @Failure 400 {object} map[string]string "Token is not valid"
// @Router /api/v1/verifyToken/ [get]
func VerifyToken(c *gin.Context) {
	token := c.Request.Header.Get("Authorization")
	if token == "" {
		log.Printf("Token is missing")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Token is missing"})
	}
	if err := VerifyTokenSignature(c); err != nil {
		log.Printf("Erro ao verificar token: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Token is valid"})
}
