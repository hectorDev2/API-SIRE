package auth

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

// LoginRequest estructura para recibir credenciales en el body
type LoginRequest struct {
	RUC        string `json:"ruc" binding:"required"`
	UsuarioSol string `json:"usuarioSol" binding:"required"`
	ClaveSol   string `json:"claveSol" binding:"required"`
}

// LoginController maneja POST /api/sunat/auth/login
func LoginController(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos: " + err.Error()})
		return
	}

	// Obtener client_id y client_secret de variables de entorno
	clientID := os.Getenv("CLIENT_ID")
	clientSecret := os.Getenv("CLIENT_SECRET")

	if clientID == "" || clientSecret == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Faltan variables de entorno CLIENT_ID o CLIENT_SECRET"})
		return
	}

	token, err := ObtenerTokenService(clientID, clientSecret, req.RUC, req.UsuarioSol, req.ClaveSol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"access_token": token})
}

func ObtenerTokenController(c *gin.Context) {
	clientID := os.Getenv("CLIENT_ID")
	clientSecret := os.Getenv("CLIENT_SECRET")
	ruc := os.Getenv("RUC")
	usuario := os.Getenv("USUARIO")
	claveSOL := os.Getenv("CLAVE_SOL")

	if clientID == "" || clientSecret == "" || ruc == "" || usuario == "" || claveSOL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Faltan variables de entorno"})
		return
	}

	token, err := ObtenerTokenService(clientID, clientSecret, ruc, usuario, claveSOL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"access_token": token})
}
