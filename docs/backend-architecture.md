# Backend - Arquitectura Hexagonal

El backend de PollaVAR usa una arquitectura hexagonal para mantener el dominio independiente de frameworks, base de datos, HTTP y detalles de infraestructura.

## Capas

```txt
pollavar-back
+-- cmd/api
|   +-- main.go
+-- internal
|   +-- core
|   |   +-- domain
|   |   +-- ports
|   |   +-- usecases
|   +-- adapters
|   |   +-- http
|   |   +-- persistence
|   |       +-- memory
|   |       +-- postgres
|   +-- platform
|       +-- bootstrap
|       +-- config
+-- migrations
+-- scripts
```

## Core

El core contiene la logica de negocio y no debe importar adaptadores.

- `domain`: entidades y errores de negocio.
- `ports`: interfaces de entrada y salida.
- `usecases`: casos de uso que implementan puertos de entrada y consumen puertos de salida.

## Adaptadores

Los adaptadores traducen el mundo externo al lenguaje del core.

- `adapters/http`: expone endpoints HTTP y convierte dominio a DTOs.
- `adapters/persistence/memory`: repositorio temporal en memoria para avanzar sin bloquear la arquitectura.
- `adapters/persistence/postgres`: implementa puertos de lectura usando PostgreSQL.

## Platform

`platform` contiene configuracion y wiring de infraestructura.

- `config`: variables de entorno y parametros de runtime.
- `bootstrap`: conecta adaptadores, casos de uso y repositorios.

## Regla De Dependencias

Las dependencias deben apuntar hacia el centro:

```txt
cmd/api -> platform/bootstrap -> adapters + core/usecases
adapters/http -> core/ports + core/domain
adapters/persistence/* -> core/domain + core/ports
core/usecases -> core/domain + core/ports
core/domain -> libreria estandar
```

El core no debe importar:

- `net/http`
- drivers de base de datos
- configuracion de entorno
- frameworks web
- adaptadores concretos

## Flujo Actual

```txt
HTTP request
-> adapters/http
-> core/ports.TournamentUseCase
-> core/usecases.TournamentService
-> core/ports.TournamentRepository
-> adapters/persistence/postgres si DATABASE_URL esta configurado
-> adapters/persistence/memory si DATABASE_URL esta vacio
```

## Endpoints Iniciales

```txt
GET /ping
GET /api/v1/status
POST /api/v1/auth/register
POST /api/v1/auth/login
GET /api/v1/auth/me
GET /api/v1/tournaments
GET /api/v1/tournaments/{slug}
```

## Persistencia PostgreSQL

El puerto `TournamentRepository` ya tiene una implementacion PostgreSQL en
`adapters/persistence/postgres`. El bootstrap usa este adaptador cuando
`DATABASE_URL` esta configurado y conserva el repositorio en memoria cuando la
variable esta vacia, lo que permite ejecutar pruebas unitarias sin levantar
infraestructura.

El caso de uso y el adaptador HTTP no cambian al alternar entre memoria y
PostgreSQL; solo cambia el wiring de infraestructura.

## Siguiente Evolucion

El siguiente paso tecnico es reemplazar la persistencia en memoria de usuarios y
sesiones por adaptadores PostgreSQL, manteniendo los puertos de autenticacion y
los endpoints HTTP sin cambios.
