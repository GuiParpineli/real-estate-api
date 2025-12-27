package middlewares

import (
	"github.com/gin-gonic/gin"
	"real-estate-api/internal/service"
	"log"
	"net/http"
)

func JwtAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		err := service.VerifyTokenSignature(c)
		if err != nil {
			log.Printf("Erro ao verificar token: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		c.Next()
	}
}
