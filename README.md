# Dalibra API

REST API modular para administrar el catálogo de ropa de Dalibra. Está construida con Go, GORM y MariaDB/MySQL.

## Arquitectura

```text
cmd/api/                         Punto de entrada
internal/config/                 Variables de entorno
internal/platform/database/      Conexión MariaDB/MySQL
internal/platform/migration/     Registro central de migraciones
internal/server/                 Servidor, rutas y middleware
internal/modules/auth/           Usuarios, bcrypt, JWT y autorización
internal/modules/clothing/
  domain/                        Entidades y contratos
  repository/                    Persistencia GORM
  service/                       Casos de uso y validación
  transport/http/                Handlers y DTOs HTTP
internal/shared/httpx/           Respuestas HTTP compartidas
```

Cada módulo mantiene separadas sus reglas de negocio, persistencia y transporte.

## Requisitos

- Go 1.25+
- Docker y Docker Compose para MariaDB local

## Inicio rápido

1. Crea tu configuración local (solo la primera vez):

   ```bash
   cp .env.example .env
   ```

2. Inicia MariaDB y el API:

   ```bash
   APP_ENV=dev ./run-all.sh
   ```

El script construye las imágenes, espera a que MariaDB esté lista e inicia ambos
servicios mostrando sus logs. Para detenerlos, presiona `Ctrl+C`; los datos de
MariaDB se conservan en el volumen de Docker.

Si Docker está apagado en macOS, el script inicia Docker Desktop en segundo
plano y espera a que esté listo. Mientras Docker ya esté activo, no vuelve a
abrirlo y todo el trabajo permanece en la terminal.

El servidor estará disponible en:

- API: `http://127.0.0.1:8080`
- Health check: `http://127.0.0.1:8080/health`

GORM crea y actualiza las tablas necesarias al iniciar.

### Acceso local de Dalibra Partner

Al iniciar por primera vez se crea un administrador local:

- Correo: `admin@dalibra.local`
- Contraseña: `Dalibra2026!`

Estos valores provienen de `AUTH_ADMIN_EMAIL` y `AUTH_ADMIN_PASSWORD`. Deben
cambiarse junto con `JWT_SECRET` antes de desplegar en producción.

## Migraciones

El API ejecuta las migraciones automáticamente durante el arranque. También
puedes ejecutarlas de forma independiente cuando MariaDB ya esté activa:

```bash
APP_ENV=dev go run ./cmd/migrate
```

También está disponible el atajo:

```bash
APP_ENV=dev make migrate
```

Las migraciones son idempotentes: puedes ejecutar el comando varias veces sin
duplicar las tablas.

## Conexión con Sequel Ace

Con los valores predeterminados de `.env.example`, utiliza una conexión
`Standard` con estos datos:

| Campo | Valor |
| --- | --- |
| Host | `127.0.0.1` |
| Usuario | `dalibra` |
| Contraseña | `dalibra_dev` |
| Base de datos | `dalibra` |
| Puerto | `3307` |

MariaDB debe estar activa mediante `APP_ENV=dev ./run-all.sh` o
`docker compose up -d mariadb`. Si modificas el archivo `.env`, utiliza esos
valores en Sequel Ace.

### Ejecución manual

Si prefieres ejecutar los componentes por separado:

```bash
make db-up
make dev
```

## Endpoints

| Método | Ruta | Descripción |
| --- | --- | --- |
| `GET` | `/health` | Estado del API y la base de datos |
| `GET` | `/api/v1/catalog` | Catálogo público resumido de prendas activas |
| `GET` | `/api/v1/catalog.pdf` | Descarga el catálogo público en PDF |
| `POST` | `/api/v1/auth/login` | Inicia sesión y entrega un JWT |
| `GET` | `/api/v1/auth/me` | Usuario autenticado |
| `GET` | `/api/v1/clothes` | Lista paginada |
| `GET` | `/api/v1/clothes/categories` | Catálogo de categorías |
| `GET` | `/api/v1/clothes/statuses` | Catálogo de estados |
| `GET` | `/api/v1/clothes/sizes` | Catálogo de tallas |
| `GET` | `/api/v1/clothes/{id}` | Obtiene una prenda por ID |
| `GET` | `/api/v1/clothes/slug/{slug}` | Obtiene una prenda por slug |
| `POST` | `/api/v1/clothes` | Crea una prenda |
| `POST` | `/api/v1/uploads/clothes` | Sube una imagen de prenda |
| `PUT` | `/api/v1/clothes/{id}` | Reemplaza una prenda |
| `PATCH` | `/api/v1/clothes/{id}` | Actualiza únicamente los campos enviados |
| `DELETE` | `/api/v1/clothes/{id}` | Realiza borrado lógico |

Las rutas de consulta son públicas. `auth/me`, creación, actualización,
eliminación y carga de imágenes requieren:

```text
Authorization: Bearer <access-token>
```

Filtros disponibles para el listado:

```text
?search=vestido&categoryId=20&statusId=1&active=true&page=1&limit=12
```

El catálogo público acepta `search`, `categoryId`, `statusId`, `page` y
`limit`. Siempre aplica `active=true` y devuelve únicamente los datos
esenciales para mostrar cada prenda:

```text
GET /api/v1/catalog?page=1&limit=24
```

## Crear una prenda

Los precios se almacenan en centavos. Por ejemplo, `$549 MXN` se envía como `54900`.

```bash
curl -X POST http://127.0.0.1:8080/api/v1/clothes \
  -H 'Authorization: Bearer <access-token>' \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "Vestido terracota",
    "categoryId": 20,
    "statusId": 1,
    "sizeId": 4,
    "summary": "Volumen suave y un tono cálido.",
    "description": "Vestido midi con escote cuadrado y cuerpo fruncido.",
    "audience": "Mujer",
    "color": "Terracota",
    "material": "80% algodón, 20% poliéster",
    "careInstructions": "Lavar a mano con agua fría y secar a la sombra.",
    "measurements": "Busto 48 cm, largo 112 cm.",
    "brand": "",
    "priceCents": 54900,
    "currency": "MXN",
    "active": true,
    "images": [
      {
        "url": "/img/clothes/web/vestido-terracota.jpg",
        "altText": "Vestido terracota",
        "position": 0
      }
    ]
  }'
```

El `slug` es opcional; cuando no se envía, se genera a partir del nombre.
Cada registro representa una sola pieza, por lo que las existencias se mantienen
internamente en `1`. Los estados disponibles son `Disponible`, `Apartado` y
`Vendido`.

## Editar una prenda

`PATCH` conserva los campos que no se incluyan en la petición:

```bash
curl -X PATCH http://127.0.0.1:8080/api/v1/clothes/1 \
  -H 'Authorization: Bearer <access-token>' \
  -H 'Content-Type: application/json' \
  -d '{
    "priceCents": 49900,
    "statusId": 2,
    "active": true
  }'
```

Usa `PUT` únicamente cuando quieras enviar y reemplazar la prenda completa.

## Subir una imagen

Las imágenes JPG, PNG o WebP se almacenan en un volumen persistente de Docker.
El límite predeterminado es de 8 MB.

```bash
curl -X POST http://127.0.0.1:8080/api/v1/uploads/clothes \
  -H 'Authorization: Bearer <access-token>' \
  -F 'image=@/ruta/a/mi-prenda.jpg'
```

La respuesta contiene la ruta que debe enviarse dentro de `images` al crear la
prenda. No requiere una migración adicional de base de datos.

## Calidad

```bash
make test
make vet
make build
```
