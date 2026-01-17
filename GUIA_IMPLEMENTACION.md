# Guía de Implementación RVIE y RCE según Manual Práctico SUNAT

Esta guía está basada en el manual práctico oficial de SUNAT para el Sistema Integrado de Registros Electrónicos (SIRE).

## 📋 Flujo de Trabajo RCE (Registro de Compras Electrónico)

### 1. Acceso al Sistema
- Autenticación mediante token OAuth2
- Endpoint: `POST /api/sunat/auth/login`

### 2. Generación del Registro de Compras Electrónico

#### 2.1 Consultar Períodos Disponibles
```http
GET /api/sunat/compras/libros/rce/periodos/{codLibro}
```
- `codLibro`: Código del libro (ej: "080000" para RCE)

#### 2.2 Descargar Propuesta del RCE
```http
GET /api/sunat/compras/libros/rce/propuesta/{perTributario}/descargar
```
- `perTributario`: Formato YYYYMM (ej: "202501" para enero 2025)
- Parámetros opcionales: `codTipoArchivo`, `codOrigenEnvio`, filtros de fecha, monto, etc.

### 3. Complementar la Propuesta

#### 3.1 Datos FV621 (Formulario Virtual 621)
Según el PDF, estos datos incluyen:
- **Coeficiente de Prorrata**: Factor de prorrata para crédito fiscal
- **Reintegro del Crédito Fiscal (RCF)**: Monto del reintegro
- **Crédito Fiscal Especial (CFE)**: Monto del crédito fiscal especial

**Endpoints disponibles:**
- `PUT /api/sunat/compras/actualizar-coeficiente-prorrata/{perTributario}`
- `PUT /api/sunat/compras/actualizar-reintegro-credito/{perTributario}`
- `PUT /api/sunat/compras/actualizar-credito-fiscal-especial/{perTributario}`
- `GET /api/sunat/compras/consultar-fv0621?periodoSeleccionado={periodo}&tipoInfo={tipo}`

**Ejemplo de actualización de coeficiente de prorrata:**
```json
{
  "datosFV621": {
    "factProrrata": 0.85,
    "valorRCF": 1000.00,
    "valorCFE": 500.00
  }
}
```

#### 3.2 Tipo de Cambio
Según el PDF, existen dos formas de gestionar tipos de cambio:

**a) Tipo de Cambio Masivo (Importar archivo plano)**
```http
POST /api/sunat/compras/importar-tipo-cambio-masivo/{perTributario}/{codLibro}
Content-Type: multipart/form-data

archivo: [archivo.txt o .csv]
```

**b) Tipo de Cambio Individual (Editar)**
```http
PUT /api/sunat/ventas/editar-tipo-cambio/{perTributario}
Content-Type: application/json

{
  "codCar": "20123456789-01-F001-12345",
  "codMoneda": "USD",
  "mtoTipoCambio": 3.75,
  "mtoCambioMonedaExt": 3.75
}
```

#### 3.3 Actualizar Propuesta
Función que actualiza automáticamente la información del Sistema de Emisión Electrónica (SEE) del período.

**Endpoint:**
```http
POST /api/sunat/compras/reemplazo-propuesta/{perTributario}
```

#### 3.4 Agregar Comprobantes
Agregar comprobantes de pago individuales para complementar la propuesta.

**Endpoint:**
```http
POST /api/sunat/compras/importar-comprobantes-propuesta/{perTributario}
```

#### 3.5 Editar Comprobantes
Editar información de comprobantes existentes en la propuesta.

**Nota:** Esta funcionalidad puede requerir implementación adicional según necesidades específicas.

#### 3.6 Eliminar Comprobantes
Eliminar comprobantes que fueron agregados mediante importación.

**Endpoint:**
```http
DELETE /api/sunat/compras/eliminar-comprobante-propuesta/{perTributario}
Content-Type: application/json

[
  {
    "numSerieCDP": "F001",
    "numCDP": "000123",
    "codCar": "20123456789-01-F001-12345",
    "codTipoCDP": "01"
  }
]
```

#### 3.7 Excluir Comprobantes
Excluir comprobantes de la propuesta que serán propuestos en el siguiente período (excepto notas de contabilidad).

**Endpoint:**
```http
POST /api/sunat/compras/incluir-excluir-propuesta/{perTributario}
```

#### 3.8 Importar
Función que permite agregar o modificar información de manera masiva mediante archivo plano.

**Tipos de importación según PDF:**
- **Importar nuevos comprobantes de pago**: Agregar nuevos comprobantes a la propuesta
- **Importar datos complementarios**: Modificar datos de documentos existentes
- **Importar incluir/excluir**: Incluir/excluir documentos de manera masiva

**Endpoints:**
- `POST /api/sunat/compras/importar-comprobantes-propuesta/{perTributario}` - Nuevos comprobantes
- `POST /api/sunat/compras/importar-complemento-propuesta/{perTributario}` - Datos complementarios
- `POST /api/sunat/compras/incluir-excluir-propuesta/{perTributario}` - Incluir/excluir

#### 3.9 Excluidos
Visualizar documentos excluidos del período.

**Endpoint:**
```http
GET /api/sunat/compras/libros/rce/excluidos/{perTributario}/descargar
```

#### 3.10 Comparar
Comparar archivo de registro de compras con el archivo de la propuesta.

**Nota:** Esta funcionalidad puede requerir implementación adicional.

#### 3.11 Exportar
Descargar la propuesta en archivo TXT o CSV.

**Endpoint:**
```http
GET /api/sunat/compras/libros/rce/propuesta/{perTributario}/descargar?codTipoArchivo={tipo}
```

### 4. Aceptar Propuesta

Una vez complementada la propuesta, se debe aceptar:

```http
POST /api/sunat/compras/aceptarpropuesta/{perTributario}
```

**Respuesta esperada:**
- Retorna un `numTicket` para consultar el estado del proceso

### 5. Generar Registro

Según el PDF, para generar el Registro de Compras Electrónico es necesario:
1. Seleccionar el Registro de Compras y el Registro de Ventas del período correspondiente (de manera correlativa)
2. Presionar el botón "Generar registro"

**Nota:** Esta funcionalidad puede requerir implementación adicional o coordinación con el módulo de RVIE.

**Flujo de generación según PDF:**
1. Se solicita un correo electrónico opcional para notificación
2. Se inicia el proceso de generación con un número de ticket
3. Se envía confirmación al buzón SOL y correo electrónico
4. Al finalizar, se generan los siguientes documentos:
   - Constancia de Recepción de RVIE
   - Archivo de Registro RVIE
   - Archivo XML con Firma Digital RVIE
   - Reporte de Inconsistencias RVIE
   - Reporte de Exportadores RVIE
   - Constancia de Recepción de RCE
   - Archivo de Registro RCE
   - Archivo del RC Operaciones con Sujetos No Domiciliados
   - Archivo XML con Firma Digital RCE
   - Reporte de Inconsistencias RCE
   - Propuesta de Casillas del Formulario Virtual 621

## 📊 Flujo de Trabajo RVIE (Registro de Ventas e Ingresos Electrónico)

### Funcionalidades Principales

#### 1. Consultar Períodos
```http
GET /api/sunat/ventas/periodos/{codLibro}
```

#### 2. Gestión de Propuesta
- `POST /api/sunat/ventas/importar-reemplazo-propuesta/{perTributario}` - Reemplazar propuesta
- `POST /api/sunat/ventas/importar-nuevos-comprobantes/{perTributario}` - Agregar nuevos comprobantes
- `GET /api/sunat/ventas/descargar-propuesta/{perTributario}` - Descargar propuesta
- `POST /api/sunat/ventas/aceptar-propuesta/{perTributario}` - Aceptar propuesta

#### 3. Gestión de Tipo de Cambio
- `POST /api/sunat/ventas/tipo-cambio-masivo/{perTributario}` - Tipo de cambio masivo
- `PUT /api/sunat/ventas/editar-tipo-cambio/{perTributario}` - Tipo de cambio individual

#### 4. Gestión de Comprobantes
- `DELETE /api/sunat/ventas/eliminar-comprobante/{perTributario}` - Eliminar de propuesta
- `PUT /api/sunat/ventas/eliminar-comprobante-preliminar/{perTributario}` - Eliminar de preliminar
- `POST /api/sunat/ventas/exclusion-definitiva/{perTributario}` - Exclusión definitiva

#### 5. Preliminares
- `POST /api/sunat/ventas/importar-comprobantes-preliminar/{perTributario}` - Importar a preliminar
- `POST /api/sunat/ventas/registrar-preliminar/{perTributario}` - Registrar preliminar
- `PUT /api/sunat/ventas/eliminapreliminar/{perTributario}` - Eliminar preliminar registrado

#### 6. Ajustes Posteriores
- `POST /api/sunat/ventas/importar-ajustes-posteriores/{perTributario}` - Importar ajustes
- `POST /api/sunat/ventas/importar-ajustes-periodos-anteriores/{perTributario}` - Ajustes de períodos anteriores

#### 7. Consultas y Descargas
- `GET /api/sunat/ventas/constancia-recepcion` - Constancia de recepción
- `GET /api/sunat/ventas/rvie-periodo/{perTributario}` - Descargar RVIE por período
- `GET /api/sunat/ventas/reporte-consolidado-periodo/{perTributario}` - Reporte consolidado
- `GET /api/sunat/ventas/inconsistencias-periodo/{codRegistroLibro}` - Inconsistencias por período
- `GET /api/sunat/ventas/reporte-cumplimiento/{perTributario}/{codLibro}` - Reporte de cumplimiento

## 🔍 Información de Gestión

### Consultas y Descargas

#### Estado de Tickets
```http
GET /api/sunat/compras/libros/rce/tickets/consultar?perIni={periodoIni}&perFin={periodoFin}&page={pagina}&perPage={porPagina}&numTicket={ticket}
```

#### Descargar Archivos de Reporte
```http
GET /api/sunat/compras/libros/rce/archivo/descargar?nomArchivoReporte={nombre}&codTipoArchivoReporte={tipo}
```

### Información Estadística

Los reportes estadísticos están disponibles para:
- Compras por proveedor por período
- NC-ND por proveedor y período
- Compras por día y período
- Compras por CIIU

**Endpoints:**
- `GET /api/sunat/compras/reporte-estadistico-compras`
- `GET /api/sunat/compras/reporte-estadistico-nc-nd`
- `GET /api/sunat/compras/reporte-estadistico-compras-dia`
- `GET /api/sunat/compras/reporte-estadistico-compras-ciiu`

### Reporte de Cumplimiento

Permite visualizar los períodos presentados y pendientes de presentación.

```http
GET /api/sunat/compras/reporte-cumplimiento/{perTributario}/{codLibro}
```

## 📝 Códigos Importantes

### Códigos de Libro
- `140000` - RVIE (Registro de Ventas e Ingresos Electrónico)
- `080000` - RCE (Registro de Compras Electrónico)

### Códigos de Origen de Envío
- `1` - Sistema de Emisión Electrónica (SEE)
- `2` - Importación manual

### Códigos de Proceso
- `40` - Propuesta RCE
- `50` - Preliminar RCE
- `60` - No Domiciliados

### Códigos de Tipo de Archivo
- `TXT` - Archivo de texto plano
- `CSV` - Archivo CSV
- `XLS` - Archivo Excel
- `XLSX` - Archivo Excel moderno

### Códigos de Tipo de Resumen
- `1` - Resumen de comprobantes
- `2` - Resumen de inconsistencias

## ⚠️ Consideraciones Importantes

1. **Formato de Período Tributario**: Siempre usar formato `YYYYMM` (ej: "202501" para enero 2025)

2. **Tokens**: Los tokens OAuth2 expiran en 1 hora. Implementar renovación automática si es necesario.

3. **Tickets**: Muchas operaciones asíncronas retornan un número de ticket. Usar el endpoint de consulta de estado para verificar el progreso.

4. **Archivos de Importación**: Los archivos deben seguir el formato especificado por SUNAT. Consultar la documentación técnica para el formato exacto.

5. **Validaciones**: SUNAT realiza validaciones estrictas. Asegurarse de que todos los datos cumplan con los requisitos antes de enviar.

6. **Generación Correlativa**: Según el PDF, RVIE y RCE deben generarse de manera correlativa en el mismo período.

7. **Datos FV621**: Estos datos son críticos para el cálculo del crédito fiscal. Verificar que se actualicen correctamente antes de aceptar la propuesta.

## 🔗 Referencias

- Manual Práctico SOL - Complementar Propuesta RCE
- Portal de Desarrolladores SUNAT: https://api-developers.sunat.gob.pe/
- Documentación API SUNAT: https://api-sire.sunat.gob.pe/
