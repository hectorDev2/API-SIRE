package controllers

import (
	"net/http"

	"github.com/SwodLore/sire-api/COMPRAS/services"
	"github.com/gin-gonic/gin"
)

// GenerarRegistroCorrelativoController genera los registros RVIE y RCE de manera correlativa
// según el manual práctico de SUNAT. Este endpoint debe ser llamado después de aceptar
// las propuestas de ambos registros.
//
// Según el PDF, este proceso genera múltiples documentos que pueden ser descargados
// posteriormente usando el número de ticket retornado.
func GenerarRegistroCorrelativoController(c *gin.Context) {
	perTributario := c.Param("perTributario")

	if perTributario == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "perTributario es obligatorio"})
		return
	}

	if len(perTributario) != 6 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "perTributario debe tener formato YYYYMM (ej: 202501)"})
		return
	}

	// Email opcional para notificaciones
	email := c.Query("email")

	numTicket, err := services.GenerarRegistroCorrelativoSUNAT(perTributario, email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"numTicket": numTicket,
		"message":   "Proceso de generación de registros iniciado. Use el numTicket para consultar el estado.",
		"nota":      "Los documentos generados estarán disponibles en las próximas horas. Consulte el estado usando el endpoint de consulta de tickets.",
	})
}

// CompararDocumentosRCEController compara el archivo de registro de compras con el archivo de la propuesta
// según sección 2.11 del manual práctico.
func CompararDocumentosRCEController(c *gin.Context) {
	perTributario := c.Param("perTributario")

	if perTributario == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "perTributario es obligatorio"})
		return
	}

	if len(perTributario) != 6 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "perTributario debe tener formato YYYYMM"})
		return
	}

	// Obtener archivos del multipart form
	archivoRegistro, headerRegistro, err := c.Request.FormFile("archivoRegistro")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "archivoRegistro es requerido: " + err.Error()})
		return
	}
	defer archivoRegistro.Close()

	archivoPropuesta, headerPropuesta, err := c.Request.FormFile("archivoPropuesta")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "archivoPropuesta es requerido: " + err.Error()})
		return
	}
	defer archivoPropuesta.Close()

	// Validar que sean archivos de texto
	if headerRegistro.Header.Get("Content-Type") != "text/plain" &&
		headerRegistro.Header.Get("Content-Type") != "text/csv" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "archivoRegistro debe ser un archivo de texto (.txt o .csv)"})
		return
	}

	if headerPropuesta.Header.Get("Content-Type") != "text/plain" &&
		headerPropuesta.Header.Get("Content-Type") != "text/csv" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "archivoPropuesta debe ser un archivo de texto (.txt o .csv)"})
		return
	}

	// Leer contenido de los archivos
	contenidoRegistro := make([]byte, headerRegistro.Size)
	if _, err := archivoRegistro.Read(contenidoRegistro); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al leer archivoRegistro: " + err.Error()})
		return
	}

	contenidoPropuesta := make([]byte, headerPropuesta.Size)
	if _, err := archivoPropuesta.Read(contenidoPropuesta); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al leer archivoPropuesta: " + err.Error()})
		return
	}

	reporte, err := services.CompararDocumentosRCESUNAT(perTributario, contenidoRegistro, contenidoPropuesta)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"reporte": reporte,
	})
}
