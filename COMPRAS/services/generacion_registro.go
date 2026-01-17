package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/go-resty/resty/v2"
)

// GenerarRegistroCorrelativoSUNAT genera los registros RVIE y RCE de manera correlativa
// según el manual práctico de SUNAT. Esta función debe ser llamada después de aceptar
// las propuestas de ambos registros.
//
// Parámetros:
//   - perTributario: Período tributario en formato YYYYMM (ej: "202501")
//   - email: Email opcional para recibir notificaciones del proceso
//
// Retorna:
//   - numTicket: Número de ticket para consultar el estado del proceso
//   - error: Error si ocurre algún problema
//
// Nota: Según el PDF, este proceso genera:
//   - Constancia de Recepción de RVIE
//   - Archivo de Registro RVIE
//   - Archivo XML con Firma Digital RVIE
//   - Reporte de Inconsistencias RVIE
//   - Reporte de Exportadores RVIE
//   - Constancia de Recepción de RCE
//   - Archivo de Registro RCE
//   - Archivo del RC Operaciones con Sujetos No Domiciliados
//   - Archivo XML con Firma Digital RCE
//   - Reporte de Inconsistencias RCE
//   - Propuesta de Casillas del Formulario Virtual 621
func GenerarRegistroCorrelativoSUNAT(perTributario, email string) (string, error) {
	client := resty.New()
	token := os.Getenv("TOKEN")

	if token == "" {
		return "", fmt.Errorf("TOKEN no configurado")
	}

	if len(perTributario) != 6 {
		return "", fmt.Errorf("perTributario debe tener formato YYYYMM (ej: 202501)")
	}

	// URL según documentación SUNAT para generación correlativa
	url := fmt.Sprintf("https://api-sire.sunat.gob.pe/v1/contribuyente/migeigv/libros/rvierce/gestionlibro/web/registroslibros/%s/generarregistro", perTributario)

	// Preparar body con email opcional
	body := map[string]interface{}{}
	if email != "" {
		body["email"] = email
	}

	resp, err := client.R().
		SetHeader("Content-Type", "application/json").
		SetHeader("Accept", "application/json").
		SetHeader("Authorization", "Bearer "+token).
		SetBody(body).
		Post(url)

	if err != nil {
		return "", fmt.Errorf("error en petición HTTP: %v", err)
	}

	if resp.StatusCode() != 200 && resp.StatusCode() != 201 {
		return "", fmt.Errorf("error SUNAT [%d]: %s", resp.StatusCode(), string(resp.Body()))
	}

	// Intentar extraer numTicket de la respuesta
	var response map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &response); err == nil {
		if numTicket, ok := response["numTicket"].(string); ok && numTicket != "" {
			return numTicket, nil
		}
		if numTicket, ok := response["numTicket"].(float64); ok {
			return fmt.Sprintf("%.0f", numTicket), nil
		}
	}

	// Si no hay numTicket en la respuesta, retornar el body como string
	bodyStr := string(resp.Body())
	if bodyStr != "" {
		return bodyStr, nil
	}

	return fmt.Sprintf("Success-%d", resp.StatusCode()), nil
}

// CompararDocumentosRCE compara el archivo de registro de compras con el archivo de la propuesta
// según sección 2.11 del manual práctico.
//
// Parámetros:
//   - perTributario: Período tributario en formato YYYYMM
//   - archivoRegistro: Contenido del archivo de registro de compras
//   - archivoPropuesta: Contenido del archivo de propuesta
//
// Retorna:
//   - reporteComparacion: Reporte de la comparación
//   - error: Error si ocurre algún problema
func CompararDocumentosRCESUNAT(perTributario string, archivoRegistro, archivoPropuesta []byte) (map[string]interface{}, error) {
	client := resty.New()
	token := os.Getenv("TOKEN")

	if token == "" {
		return nil, fmt.Errorf("TOKEN no configurado")
	}

	if len(perTributario) != 6 {
		return nil, fmt.Errorf("perTributario debe tener formato YYYYMM")
	}

	url := fmt.Sprintf("https://api-sire.sunat.gob.pe/v1/contribuyente/migeigv/libros/rce/propuesta/web/propuesta/%s/comparar", perTributario)

	// Preparar multipart form data
	resp, err := client.R().
		SetHeader("Accept", "application/json").
		SetHeader("Authorization", "Bearer "+token).
		SetFileReader("archivoRegistro", "registro.txt", bytes.NewReader(archivoRegistro)).
		SetFileReader("archivoPropuesta", "propuesta.txt", bytes.NewReader(archivoPropuesta)).
		Post(url)

	if err != nil {
		return nil, fmt.Errorf("error en petición HTTP: %v", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("error SUNAT [%d]: %s", resp.StatusCode(), string(resp.Body()))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("error parseando respuesta: %v", err)
	}

	return result, nil
}
