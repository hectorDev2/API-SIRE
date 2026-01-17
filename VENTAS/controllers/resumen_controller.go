package controllers

import (
	"net/http"

	"github.com/SwodLore/sire-api/VENTAS/services"
	"github.com/gin-gonic/gin"
)

// ResumenComprobantesController GET /api/sunat/ventas/resumen-comprobantes/:perTributario
func ResumenComprobantesController(c *gin.Context) {
	token := c.GetHeader("Authorization")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token no proporcionado"})
		return
	}

	// Remover "Bearer " si viene incluido
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	perTributario := c.Param("perTributario")
	codTipoResumen := c.DefaultQuery("codTipoResumen", "1")

	result, err := services.ObtenerResumenComprobantes(token, perTributario, codTipoResumen)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
