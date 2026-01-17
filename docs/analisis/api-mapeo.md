# Mapeo de la API Go contra los servicios de los manuales SIRE

## Registro de Ventas (RVIE)
| Servicio descrito en el manual | Endpoint Go actual | Controlador/Archivo | Notas |
| --- | --- | --- | --- |
| Autenticación y obtención de token | `GET /api/sunat/auth/obtener-token`, `POST /api/sunat/auth/login` | `AUTH/service.go` | Token necesario para todos los servicios; ya existe en el módulo `AUTH`. |
| Consultar períodos disponibles | `GET /api/sunat/ventas/periodos/:codLibro` | `VENTAS/controllers.GetPeriodos` (`VENTAS/services/ConsultarPeriodos`) | Servicio p. 22 manual ventas. |
| Descargar propuesta | `GET /api/sunat/ventas/descargar-propuesta/:perTributario` | `VENTAS/controllers.DescargarPropuesta` | Implementa filtros opcionales (monto, fechas, RUC). |
| Aceptar propuesta | `POST /api/sunat/ventas/aceptar-propuesta/:perTributario` | `VENTAS/controllers.AceptarPropuestaRVIE` | Llama a `services.AceptarPropuestaRVIESUNAT`. |
| Reemplazar propuesta | `POST /api/sunat/ventas/importar-reemplazo-propuesta/:perTributario` | `VENTAS/controllers.ImportarReemplazoPropuesta` | Usa headers de metadata. |
| Importar nuevos comprobantes | `POST /api/sunat/ventas/importar-nuevos-comprobantes/:perTributario` | `VENTAS/controllers.ImportarNuevosComprobantes` | Similar a reemplazo. |
| Registrar preliminar | `POST /api/sunat/ventas/registrar-preliminar/:perTributario` | `VENTAS/controllers.RegistrarPreliminarController` | Llama a `RegistrarPreliminarSUNAT`. |
| Tipo de cambio masivo | `POST /api/sunat/ventas/tipo-cambio-masivo/:perTributario` | `VENTAS/controllers.TipoCambioMasivoController` | Endpoint con validaciones. |
| Tipo de cambio individual | `PUT /api/sunat/ventas/editar-tipo-cambio/:perTributario` | `VENTAS/controllers.EditarTipoCambioController` | Usa `models.TipoCambioIndividualRequest`. |
| Eliminación (propuesta/preliminar/exclusiones) | Multiples rutas: `DELETE /eliminar-comprobante`, `PUT /eliminar-comprobante-preliminar`, `POST /exclusion-definitiva`, etc. | `VENTAS/controllers` (secciones 13‑15, 18‑21) | Cubren exclusión definitiva, ajustes posteriores, tickets e inconsistencias. |
| Descargas y reportes (constancias, RVIE, reportes estadísticos) | Varias rutas (`/constancia-recepcion`, `/rvie-periodo`, `/reporte-consolidado-periodo`, `/inconsistencias-*`, `/reporte-cumplimiento`, `/reporte-exportadores`, etc.) | `VENTAS/controllers` y `services` | Permiten descargar archivos y reportes referenciados en secciones 4‑5 del manual. |

## Registro de Compras (RCE)
| Servicio descrito | Endpoint Go actual | Controlador/Archivo | Notas |
| --- | --- | --- | --- |
| Consultar períodos | `GET /api/sunat/compras/libros/rce/periodos/:codLibro` | `COMPRAS/controllers.ConsultarPeriodosRCE` → `services.ConsultarPeriodosRCESUNAT` | Cubre sección inicial del manual práctico (p. 1‑3). |
| Descargar propuesta | `GET /api/sunat/compras/libros/rce/propuesta/:perTributario/descargar` | `COMPRAS/controllers.DescargarPropuestaRCE` | Permite filtros (fechas, montos, codCar). |
| Aceptar propuesta | `POST /api/sunat/compras/aceptarpropuesta/:perTributario` | `COMPRAS/controllers.AceptarPropuestaController` → `services.AceptarPropuestaService` | Genera resultado con `numTicket`. |
| Reemplazo de propuesta | `POST /api/sunat/compras/reemplazo-propuesta/:perTributario` | `COMPRAS/controllers.ReemplazoPropuestaController` | Usa `SetFormData` de Resty. |
| Registrar preliminar | `POST /api/sunat/compras/registrar-preliminar/:perTributario` | `COMPRAS/controllers.RegistrarPreliminarController` | Llama a `RegistrarPreliminarService`. |
| Datos FV621 | `PUT /actualizar-coeficiente-prorrata`, `/actualizar-reintegro-credito`, `/actualizar-credito-fiscal-especial` | `COMPRAS/controllers` y `services` dedicados | Implementan propuesta de FV621 (coeficiente, RCF, CFE) descrita en p.5. |
| Importaciones complementarias y ajustes | Rutas `/importar-comprobantes-propuesta`, `/importar-complemento-propuesta`, `/importar-comprobantes-preliminar`, `/cargar-ajustes-posteriores`, `/enviar-ajustes-posteriores`, `/cargar-ajustes-periodos-anteriores`, etc. | `COMPRAS/controllers` (5‑29) | Cubren funciones import/export del manual (secciones 2.1‑2.11). |
| Comparación de documentos | `/api/sunat/compras/comparar-documentos/:perTributario` | Nuevo controlador y servicio (`generacion_controller.go`, `generacion_registro.go`) | Implementa sección 2.11.
| Generación correlativa de registros (RVIE+RCE) | `/api/sunat/compras/generar-registro-correlativo/:perTributario` | Nuevo controlador y servicio | Implementa requerimiento de la sección 2.14 y 2.15 del manual práctico. |
| Reportes y descargas | Varias rutas (`/descargar-resumen`, `/descargar-excluidos`, `/descargar-ajustes-posteriores`, `/reporte-casillas`, `/reporte-consolidado`, `/constancia-recepcion`, `/reporte-cumplimiento`, etc.) | `COMPRAS/controllers` y `services` | Reflejan las secciones 3.1‑3.3 del manual. |

## Observaciones iniciales
- Los servicios clave del flujo mínimo (aceptar/reemplazar/registrar) están implementados, aunque algunos nombres de rutas difieren ligeramente del manual oficial.
- Los nuevos endpoints añadidos (`comparar-documentos`, `generar-registro-correlativo`) cubren partes críticas (secciones 2.11 y 2.14) que antes no existían.
- Falta confirmar si todos los reportes opcionales (estadísticos, CAR, exportadores) en el manual de ventas se consumen en la API; los endpoints están presentes pero habrá que validar parámetros y respuestas reales.
- Debemos comprobar que todas las validaciones de parámetros (texto, formato `YYYYMM`, codCar, numRuc, etc.) se aplican antes de llamar a SUNAT.

> Referencias: Archivos Go listados arriba y las secciones indicadas de los manuales PDF.
