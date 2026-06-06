# pollavar-back

Backend de PollaVAR construido en Go con arquitectura hexagonal.

PollaVAR es una plataforma para administrar pollas configurables de torneos deportivos. El seed inicial esta pensado para el Mundial 2026, pero el dominio soporta otros formatos: grupos, ligas, brackets eliminatorios, byes, predicciones globales, pagos, premios, auditoria y reportes.

## Stack

- Go 1.25
- PostgreSQL 16 para persistencia local/productiva
- `pgx` como driver PostgreSQL
- Docker Compose para levantar PostgreSQL local
- API HTTP con libreria estandar de Go

## Estructura

```txt
cmd/api                  Punto de entrada HTTP
internal/core/domain     Entidades, value objects y errores de negocio
internal/core/ports      Interfaces de entrada y salida
internal/core/usecases   Casos de uso y reglas de negocio
internal/adapters/http   API HTTP, presenters y CSV encoders
internal/adapters/persistence
  memory                 Repositorios en memoria para tests/desarrollo
  postgres               Repositorios PostgreSQL
internal/platform        Configuracion, bootstrap, email y seguridad
migrations               Migraciones SQL
scripts                  Seeds y scripts manuales
docs                     Arquitectura y especificacion OpenAPI
```

## Requisitos

- Go 1.25 o compatible con el `go.mod`
- Docker y Docker Compose
- PostgreSQL, si no se usa Docker

## Variables De Entorno

Copia el ejemplo:

```sh
cp .env.example .env
```

Variables principales:

```txt
APP_ENV=development
API_ADDR=:8080
DATABASE_URL=postgres://pollavar:pollavar@localhost:5432/pollavar?sslmode=disable
EMAIL_PROVIDER=log
APP_PUBLIC_URL=http://localhost:3001
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://127.0.0.1:3000,http://localhost:3001,http://127.0.0.1:3001
PASSWORD_RESET_TOKEN_TTL_MINUTES=30
```

Notas:

- Si `DATABASE_URL` esta configurado, el backend usa PostgreSQL.
- Si `DATABASE_URL` esta vacio, se usan repositorios en memoria para desarrollo sin infraestructura.
- `EMAIL_PROVIDER=log` imprime correos en logs. Es util para desarrollo local.
- `APP_PUBLIC_URL` se usa para construir enlaces publicos, por ejemplo recuperacion de contrasena.
- `CORS_ALLOWED_ORIGINS` define los origenes web permitidos para llamar la API desde navegador.

## Ejecutar Localmente

1. Levantar PostgreSQL:

```sh
docker compose up -d postgres
```

2. Ejecutar migraciones.

Este repositorio contiene migraciones SQL en `migrations/`. Ejecutalas con la herramienta que uses localmente para migraciones o desde tu cliente PostgreSQL respetando el orden numerico de los archivos `*.up.sql`.

3. Cargar seed del Mundial 2026, opcional pero recomendado para probar la aplicacion:

```sh
./scripts/run-worldcup-2026-seed.sh
```

4. Cargar seed de super administrador:

```sh
./scripts/run-superadmin-seed.sh
```

5. Levantar API:

```sh
go run ./cmd/api
```

La API queda disponible en:

```txt
http://localhost:8080
```

Health checks:

```txt
GET /ping
GET /api/v1/status
```

## Super Admin Local

El proyecto incluye seed de super administrador con cambio de contrasena obligatorio. Luego del primer login, el backend bloquea endpoints sensibles hasta que se cambie la contrasena.

Ejecutar seed:

```sh
./scripts/run-superadmin-seed.sh
```

Credenciales locales iniciales:

```txt
Usuario: superadmin
Contrasena temporal: Superadmin123!
```

Puedes revisar o ajustar el SQL en `scripts/seed-superadmin.sql` antes de ejecutarlo.

## Scripts Y Comandos

Ejecutar API:

```sh
go run ./cmd/api
```

Formatear:

```sh
go fmt ./...
```

Tests:

```sh
go test ./...
```

En este workspace se suele usar cache temporal:

```sh
GOCACHE=/private/tmp/pollavar-go-cache go test ./...
```

Levantar PostgreSQL:

```sh
docker compose up -d postgres
```

Seed de super admin:

```sh
./scripts/run-superadmin-seed.sh
```

Seed del Mundial 2026:

```sh
./scripts/run-worldcup-2026-seed.sh
```

Detener PostgreSQL:

```sh
docker compose down
```

## Modulos Implementados

- Autenticacion, perfil, cambio y recuperacion de contrasena.
- Super admin seed con `must_change_password`.
- Torneos, grupos, equipos, partidos, brackets y tiebreakers.
- Pollas con tema, participantes, roles y permisos efectivos.
- Predicciones por partido y por posiciones de grupo/liga.
- Predicciones globales administrables.
- Resultados oficiales por partido y globales.
- Puntajes, ranking, desempates automaticos y manuales.
- Premios y pagos.
- Snapshots de predicciones cerradas.
- Auditoria filtrable.
- Exportes CSV de predicciones, pagos, ranking y premios.
- Recalculo manual de puntos con bitacora.

## Documentacion

- Arquitectura backend: `docs/backend-architecture.md`
- Especificacion OpenAPI: `docs/specs/openapi.yaml`

## Relacion Con El Frontend

El frontend vive en otro repositorio local:

```txt
../pollavar-front
```

Las aplicaciones Next.js consumen el backend mediante sus rutas BFF:

```txt
POLLAVAR_BACKEND_URL=http://localhost:8080
```

Para desarrollo completo, primero levanta este backend y luego las aplicaciones del frontend.
