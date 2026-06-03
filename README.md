# pollavar-back

Backend de PollaVAR en Go con arquitectura hexagonal.

## Estructura

```txt
cmd/api                  Punto de entrada HTTP
internal/core            Dominio, puertos y casos de uso
internal/adapters        Adaptadores HTTP y persistencia
internal/platform        Configuracion y wiring
migrations               Migraciones SQL
scripts                  Scripts manuales de datos
docs                     Documentacion tecnica del backend
```

## Desarrollo Local

Crear `.env` desde `.env.example` si necesitas cambiar valores.
Cuando `DATABASE_URL` esta configurado, el repositorio de torneos usa
PostgreSQL. Si `DATABASE_URL` esta vacio, el backend conserva el repositorio en
memoria para desarrollo o pruebas sin infraestructura.

Levantar PostgreSQL:

```sh
docker compose up -d postgres
```

Levantar API:

```sh
go run ./cmd/api
```

Ejecutar tests:

```sh
go test ./...
```

## Seed Manual

El seed del Mundial 2026 carga grupos, equipos y fixture de fase de grupos. Se puede re-ejecutar para actualizar horarios, sedes y equipos del fixture sin duplicar partidos. Se ejecuta manualmente contra el Postgres local:

```sh
./scripts/run-worldcup-2026-seed.sh
```

El SQL esta en:

```txt
scripts/seed-worldcup-2026.sql
```

## Migraciones

Las migraciones usan archivos separados por direccion:

```txt
migrations/001_create_users.up.sql
migrations/001_create_users.down.sql
```

Cada tabla debe tener su propia migracion. La numeracion usa tres digitos.

## Endpoints Iniciales

```txt
GET /ping
GET /api/v1/status
POST /api/v1/auth/register
POST /api/v1/auth/login
GET /api/v1/auth/me
GET /api/v1/tournaments
GET /api/v1/tournaments/{slug}
POST /api/v1/pools
GET /api/v1/pools
GET /api/v1/pools/{id}
POST /api/v1/pools/join
```

La especificacion OpenAPI esta en:

```txt
docs/specs/openapi.yaml
```
