# Resumen de los manuales SIRE (Ventas y Compras)

Este documento recoge los servicios, flujos y requisitos obligatorios descritos en:
- `docs/manual-ventas-sire.pdf` (Manual de Servicios Web API - SIRE Ventas)
- `docs/SIRE-ManualPracticoSOL_Complementar_0.pdf` (Manual práctico SOL para complementar propuesta RCE/RVIE)

## 1. Flujo obligatorio de Registro de Ventas (RVIE)
1. **Autenticación y token SOL/SIRE** (p. 21 del manual de ventas y sección 1 del manual práctico) para obtener un `Bearer token` antes de consumir cualquier servicio.
2. **Secuencia mínima**: aceptar propuesta → reemplazar si es necesario → registrar preliminar. Todos esos pasos se describen en la sección "Secuencia de servicios mínimos para registrar preliminar" (págs. 10‑12 del manual de ventas).
3. **Servicios principales** (págs. 23‑38):
   - Descargar propuesta (`GET /descargar-propuesta/{perTributario}`)
   - Aceptar propuesta (`POST /aceptar-propuesta/{perTributario}`)
   - Reemplazar propuesta (`POST /importar-reemplazo-propuesta/{perTributario}`)
   - Registrar preliminar (`POST /registrar-preliminar/{perTributario}`)
   - Exclusive: registrar preliminar `phase 3`, exclusión definitiva, importaciones de ajustes y tipo de cambio
4. **Servicios complementarios** (págs. 13‑33): tipo de cambio, importar comprobantes (propuesta/preliminar), importar ajustes y ajustes de períodos anteriores, eliminar comprobantes, consultar tickets, descargar archivos, reportes de casillas, inconsistencias, RVIE por período, reportes estadísticos, reporte de cumplimiento, reportes exportadores.
5. **Documentación TUS.IO y anexos** (págs. 70‑73): describe cargas masivas y validaciones de parámetros (formato `YYYYMM`, largo de `codCar`, etc.).
6. **Errores típicos** (p. 34): `422` con códigos 1005‑1145; se debe validar `perTributario`, `numRuc`, `codCar`, `mtoTipoCambio`, etc.

## 2. Flujo obligatorio de Registro de Compras (RCE)
1. **Acceso y navegación**: desde el portal SOL se accede a "Gestión de Compras" y se consultan períodos (manual práctico p. 1‑3).
2. **Complementar propuesta** (secciones 2.1‑2.9 del manual práctico):
   - Datos FV621: coeficiente de prorrata, reintegro del crédito fiscal, crédito fiscal especial (p. 5‑6)
   - Tipo de cambio (masivo/individual) (p. 6)
   - Actualizar datos del SEE (p. 6)
   - Agregar, editar, eliminar, excluir comprobantes (p. 7‑9)
   - Importar nuevos comprobantes/Data complementaria/incluir/excluir (p. 9‑10)
3. **Generación del registro** (p. 13‑15): aceptar la propuesta y luego usar el botón "Generar registro" para producir simultáneamente el RVIE y el RCE. Se debe incluir la opción de enviar correo y arroja un `numTicket` con múltiples documentos (constancias, archivos TXT/XML, reportes de inconsistencias, propuesta FV621).
4. **Gestión e información adicional** (sección 3): consultas y descargas de constancias, tickets, reportes de inconsistencias, información estadística y reportes de cumplimiento.
5. **Requisitos operativos**: los períodos deben ser consecutivos, se deben validar duplicados antes de generación y los archivos exportables deben poder descargarse en formatos TXT/CSV.

## 3. Implicaciones para el desarrollo
- Todos los servicios enumerados arriba deben tener un endpoint REST con la validación de `perTributario` (`YYYYMM`), parámetros obligatorios (`numRuc`, `codLibro`, etc.) y manejo de tokens.
- Los flujos mínimos para RVIE y RCE requieren coordinación (aceptar propuesta, reemplazar, registrar preliminar, generar registros) y generación de tickets que deben poder consultarse.
- Se necesita soporte para importaciones masivas (tipo de cambio, complementos, ajustes) y para exportar reportes (inconsistencias, casillas, ajuste posterior, cumplimiento).
- Los códigos de error reportados (1005‑1145) deben reflejarse como validaciones en controladores y no dejar pasar solicitudes mal formadas.

> Referencias: `docs/manual-ventas-sire.pdf`, `docs/SIRE-ManualPracticoSOL_Complementar_0.pdf`.
