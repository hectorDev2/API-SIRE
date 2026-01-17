# Plan de acción para cerrar brechas con los manuales SIRE

Este plan recoge las implementaciones priorizadas que permiten que la API Go cumpla con los servicios y flujos del manual de ventas y del manual práctico SOL.

## 1. Reforzar validaciones de entrada (manuales, errores 1005‑1145)
1. Crear un helper general en `AUTH/service.go` o un paquete nuevo (`internal/validation/` ?) que valide:
   - `perTributario` es `YYYYMM`, compuesto solo por dígitos, no mayor a la fecha actual.
   - `numRuc` tiene 11 dígitos.
   - `codCar` solo contiene números, longitud <=27.
2. Usar ese helper en controladores clave:
   - `VENTAS/controllers.{ImportarReemplazoPropuesta, ImportarNuevosComprobantes, RegistrarPreliminarController, AceptarPropuestaRVIE}`
   - `COMPRAS/controllers.{ReemplazoPropuestaController, RegistrarPreliminarController, EliminarComprobantePropuestaController, CompararDocumentosRCEController, GenerarRegistroCorrelativoController}`
3. Devolver 422 con mensajes consistentes cuando la validación falla para alinear con los códigos de error descritos en el manual (section 5.17 del PDF de ventas). Documentar los mensajes esperados en `docs/analisis/validaciones.md`.

## 2. Asegurar el flujo completo de generación correlativa (manual práctico p. 13‑16)
1. Antes de llamar a `services.GenerarRegistroCorrelativoSUNAT`, comparar la propuesta con el preliminar actual usando la nueva ruta de comparación (`COMPRAS/controllers.CompararDocumentosRCEController`) y abortar si hay duplicados.
2. Extender `services.GenerarRegistroCorrelativoSUNAT` para aceptar un arreglo opcional de `numCar` y `codLibro` y generar logs con número de ticket más detallado (incluir constancias, xml y reportes generados).
3. Crear un script/endpoint `GET /api/sunat/compras/tickets/registrar-registro/:numTicket` que use `services.ConsultarEstadoTicketsSUNAT` (o el equivalente) para saber cuándo descargar los archivos generados (manual p. 16). Documentar esta secuencia en `docs/analisis/flujo-generacion.md`.

## 3. Documentar la trazabilidad de reportes/tickets (manual de ventas p. 4 y manual práctico p. 3)
1. Crear `docs/analisis/reportes-gestion.md` con la tabla que indique qué endpoint (Go path y manual) se usa para: constancias, reportes de inconsistencias, CAR, estadístico, cumplimiento y exportadores.
2. Añadir una guía corta en el README o en `GUIA_IMPLEMENTACION.md` que describe cómo usar el `numTicket` (campo devuelto por importaciones y generación) para descargar el archivo resultante (`VENTAS/controllers.DescargarArchivo`, `COMPRAS/controllers.DescargarArchivoReporte`).
3. Verificar que los endpoints que descargan archivos devuelven `Content-Disposition` y los headers mencionados en el manual (p. 43‑49). Si falta, actualizar `controllers` para setearlos.

## 4. Mejorar el soporte de ajustes masivos y su trazabilidad
1. Registrar en `docs/analisis/ajustes-masivos.md` los pasos exactos necesarios para cada tipo de upload (ajustes posteriores, ajustes anteriores, no domiciliados) y los parámetros de los headers TUS.
2. Añadir un endpoint opcional (por ejemplo `POST /api/sunat/compras/upload-ticket`) que reciba el `numTicket` devuelto por `CargarAjustesPosterioresSUNAT` y devuelva un resumen (estado, tipo de archivo, nombre). Este endpoint debe usar `services.ConsultarEstadoTicketSUNAT`.
3. Validar en los controladores `CargarAjustesPosteriores`, `CargarAjustesNoDomiciliados` que estructuras JSON cumplan con los campos requeridos (por ejemplo `codOrigenEnvio`, `codProceso`, `codLibro`). Documentar en `docs/analisis/validaciones.md` qué campos son necesarios para cada operación masiva.

## 5. Medir cumplimiento del flujo mínimo RVIE+RCE (manual de ventas p. 10‑12 y manual práctico p. 1‑4)
1. Elaborar un checklist en `docs/analisis/flujo-cumplimiento.md` que enumere: `Aceptar propuesta`, `Reemplazar propuesta`, `Registrar preliminar`, `Importar ajustes` (si aplica), `Excluir/complementar`, `Generar registro` y `Descargar reportes`. Para cada paso indicar el endpoint y el archivo Go.
2. Usar ese checklist para definir pruebas manuales o e2e: (a) completar RCE para un período, (b) registrar RVIE, (c) generar reportes finales. Documentar los resultados y cualquier excepción detectada.
3. Considerar automatizar la generación de `perTributario` futuros (ya que manual advierte que no debe ser mayor a la fecha actual) durante pruebas.

> Una vez implementadas estas acciones, la API estará alineada completamente con la sección “Flujo mínimo” y los servicios auxiliares que miden la gestión y las inconsistencias del SIRE.
