package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ObtenerResumenComprobantes consulta el resumen de comprobantes RVIE
func ObtenerResumenComprobantes(token, perTributario, codTipoResumen string) (map[string]interface{}, error) {
	url := fmt.Sprintf(
		"https://api-sire.sunat.gob.pe/v1/contribuyente/migeigv/libros/rvierce/resumen/web/resumen/%s/resumencomprobantes/rvie/?codTipoResumen=%s",
		perTributario,
		codTipoResumen,
	)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error SUNAT %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}
