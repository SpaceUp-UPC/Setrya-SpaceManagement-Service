# Setrya Space Management Service

Microservicio Go del contexto **Space Management** de Sentrya. Administra espacios del hogar, disponibilidad, vínculos con dispositivos IoT, reseñas y solicitudes de instalación entre clientes e implementadores.

## Ejecutar localmente

Requiere Docker con Compose. Inicia el servicio IAM y configura su URL para que Space Management pueda validar los tokens y consultar los roles:

```sh
IAM_BASE_URL=http://host.docker.internal:8080 docker compose up --build
```

En PowerShell:

```powershell
$env:IAM_BASE_URL = "http://host.docker.internal:8080"
docker compose up --build
```

- API: `http://localhost:8081`
- Salud: `GET /health`
- Especificación: `GET /openapi.yaml`
- MySQL: `localhost:3307` (`SPACE_MYSQL_PORT` permite cambiarlo).

Para Render, define `IAM_BASE_URL` con la URL interna o pública del servicio IAM, sin añadir `/api/v1`. Configura `MYSQL_DSN` con las credenciales de MySQL de producción. El servicio escucha en el puerto que Render entrega en `PORT`; si defines `HTTP_ADDR` manualmente, usa `:${PORT}`.

## Autenticación y roles

Los endpoints privados reciben el JWT de IAM en `Authorization: Bearer <token>`. Space Management valida el mismo token llamando a `GET {IAM_BASE_URL}/api/v1/users`, endpoint protegido del IAM, y obtiene de allí el usuario y sus roles. Usa los roles `HOME_OWNER` e `IMPLEMENTER` que devuelve ese servicio.

Los espacios se asocian al `id` numérico del usuario IAM autenticado; el servicio ignora cualquier `ownerId` enviado en el cuerpo al crear un espacio. Al solicitar una instalación, el usuario autenticado debe ser propietario del espacio y el implementador seleccionado debe existir en IAM con rol `IMPLEMENTER`.

## Endpoints principales

En los ejemplos, `<JWT>` es el token devuelto por el inicio de sesión del IAM.

### Espacios

| Método | Ruta | Acceso | Función |
|---|---|---|---|
| `POST` | `/api/v1/spaces` | `HOME_OWNER` | Crea un espacio y asocia como propietario al usuario autenticado. |
| `GET` | `/api/v1/spaces/{spaceId}` | Público | Consulta el espacio; lo usan Payment e IoT para validar referencias. |
| `GET` | `/api/v1/owners/{ownerId}/spaces` | `HOME_OWNER` propietario | Lista espacios propios; el ID debe coincidir con el usuario autenticado. |
| `PUT` | `/api/v1/spaces/{spaceId}` | `HOME_OWNER` propietario | Actualiza nombre, descripción, ubicación y dimensiones. |
| `DELETE` | `/api/v1/spaces/{spaceId}` | `HOME_OWNER` propietario | Da de baja lógicamente el espacio. |
| `PATCH` | `/api/v1/spaces/{spaceId}/pause` | `HOME_OWNER` propietario | Pausa la disponibilidad. |
| `PATCH` | `/api/v1/spaces/{spaceId}/availability` | `HOME_OWNER` propietario | Publica o pausa con `{ "active": true }` o `false`. |
| `POST` | `/api/v1/spaces/{spaceId}/devices` | `HOME_OWNER` propietario | Guarda el vínculo a un dispositivo existente. |
| `GET` | `/api/v1/spaces/{spaceId}/devices` | Público | Lista vínculos del espacio. |
| `PATCH` | `/api/v1/spaces/{spaceId}/devices/{deviceId}/deactivate` | `HOME_OWNER` propietario | Desactiva el vínculo local. |
| `POST` | `/api/v1/spaces/{spaceId}/reviews` | `HOME_OWNER` | Crea una reseña; el autor se toma del token. |
| `GET` | `/api/v1/spaces/{spaceId}/reviews` | Público | Lista reseñas del espacio. |
| `GET` | `/api/v1/projects/{projectId}` | Público | Alias de compatibilidad para validar la referencia usada por Payment Management. |

### Solicitudes e instalaciones

| Método | Ruta | Acceso | Función |
|---|---|---|---|
| `POST` | `/api/v1/installation-requests` | `HOME_OWNER` | Solicita instalación para un espacio propio y un implementador de IAM. |
| `GET` | `/api/v1/owners/me/installation-requests` | `HOME_OWNER` | Consulta las solicitudes propias. |
| `GET` | `/api/v1/implementers/me/installation-requests` | `IMPLEMENTER` | Consulta solicitudes recibidas; admite `?status=pending`. |
| `PATCH` | `/api/v1/installation-requests/{requestId}/decision` | `IMPLEMENTER` asignado | Acepta o rechaza la solicitud. Aceptarla registra una instalación con `spaceId`. |
| `GET` | `/api/v1/implementers/me/installations` | `IMPLEMENTER` | Lista las instalaciones agrupadas por cliente. |

Ejemplo de solicitud:

```http
POST /api/v1/installation-requests
Authorization: Bearer <JWT>
Content-Type: application/json
```

```json
{
  "spaceId": "uuid-del-espacio",
  "implementerId": 42,
  "details": "Instalar sensores de temperatura y humedad"
}
```

Para aceptar una solicitud:

```json
{ "decision": "accept" }
```

El implementador solo puede decidir solicitudes asignadas a su usuario IAM. Las solicitudes aceptadas se guardan en la tabla `installations`, junto con su `clientId`, `implementerId` y `spaceId`.

## Integraciones y límites

- **IAM:** entrega identidad y roles. La integración actual consulta el directorio protegido `GET /api/v1/users` porque el servicio proporcionado no expone una ruta de usuario actual (`/me`).
- **Payment Management:** consulta `/api/v1/projects/{projectId}` para validar una referencia de espacio.
- **IoT Monitoring:** consulta `/api/v1/spaces/{spaceId}`; mantiene la propiedad de dispositivos, lecturas y alertas. Space Management almacena el vínculo local. Para comprobar que un `deviceId` exista en IoT se necesita acordar una API de integración entre servicios.
- **Edge Service:** publica por MQTT a IoT Monitoring y no necesita llamar a Space Management directamente.

## Variables de entorno

| Variable | Predeterminado | Uso |
|---|---|---|
| `HTTP_ADDR` | `:8081` | Dirección HTTP del servicio. |
| `MYSQL_DSN` | `sentrya:sentrya@tcp(localhost:3306)/space_management?parseTime=true` | Conexión MySQL. |
| `IAM_BASE_URL` | Sin valor | URL base del IAM, sin `/api/v1`; requerida para endpoints autenticados. |
| `SPACE_HTTP_PORT` | `8081` | Puerto HTTP publicado por Compose. |
| `SPACE_MYSQL_PORT` | `3307` | Puerto MySQL publicado por Compose. |

Compose ejecuta `001_init.sql` y `002_installations.sql` solo al inicializar un volumen MySQL nuevo. Si el volumen ya existía antes de agregar la segunda migración, ejecútala una vez manualmente contra esa base de datos antes de usar las rutas de instalaciones. No borres el volumen si contiene datos que quieres conservar.
