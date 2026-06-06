# PollaVAR Backend Architecture

Este documento es la fuente de verdad de arquitectura del backend de PollaVAR. Consolida la arquitectura hexagonal, los modulos funcionales, los flujos principales, la persistencia, la autorizacion y las decisiones tecnicas implementadas hasta ahora.

## Proposito

PollaVAR permite administrar pollas configurables para torneos deportivos. Aunque el seed inicial esta pensado para el Mundial de futbol 2026, el backend fue construido para soportar diferentes deportes y formatos de torneo: fases de grupos, ligas, brackets eliminatorios configurables, rondas con cualquier tamano, byes, desempates manuales y predicciones globales administrables.

El backend expone una API HTTP para dos frontends fisicamente separados dentro del proyecto frontend:

- Administrador: configura torneos, pollas, reglas, resultados, premios, pagos, auditoria y reportes.
- Participantes: se unen a pollas, registran pronosticos, consultan ranking, posiciones y predicciones cerradas visibles.

## Principios De Arquitectura

El backend usa arquitectura hexagonal para mantener el dominio independiente de HTTP, PostgreSQL, configuracion de entorno y proveedores externos.

```mermaid
flowchart LR
    Admin[Admin Frontend] --> BFFAdmin[Next.js BFF Admin]
    Participant[Participant Frontend] --> BFFParticipant[Next.js BFF Participants]
    BFFAdmin --> HTTP[HTTP Adapter]
    BFFParticipant --> HTTP
    HTTP --> UseCases[Core Use Cases]
    UseCases --> Ports[Core Ports]
    Ports --> Postgres[PostgreSQL Adapters]
    Ports --> Memory[Memory Adapters]
    UseCases --> Domain[Domain Model]
    Postgres --> DB[(PostgreSQL)]
```

Las dependencias apuntan hacia el centro:

```txt
cmd/api -> platform/bootstrap -> adapters + core/usecases
adapters/http -> core/ports + core/domain
adapters/persistence/* -> core/domain
core/usecases -> core/domain + core/ports
core/domain -> libreria estandar
```

El `core` no debe importar:

- `net/http`
- drivers de base de datos
- configuracion de entorno
- frameworks web
- adaptadores concretos

## Estructura Del Proyecto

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
|       +-- email
|       +-- security
+-- migrations
+-- scripts
+-- docs
```

## Responsabilidades Por Capa

### `core/domain`

Contiene entidades, value objects, constantes y errores de negocio. Ejemplos:

- Usuarios, sesiones y roles globales.
- Torneos, etapas, grupos, equipos, partidos, reglas de avance y brackets.
- Pollas, participantes, roles de polla, permisos efectivos, temas, pagos y premios.
- Predicciones por partido, posiciones, predicciones globales, resultados oficiales, eventos de puntaje y auditoria.

### `core/ports`

Define contratos de entrada y salida:

- Casos de uso HTTP-consumibles: autenticacion, torneos, pollas y predicciones.
- Repositorios requeridos por el core: auth, sesiones, torneos, pollas y predicciones.

Los puertos evitan que los casos de uso conozcan PostgreSQL o HTTP.

### `core/usecases`

Implementa reglas de negocio:

- Registro, login, perfil, cambio de contrasena y reset por email.
- Creacion y administracion de pollas.
- Configuracion de scoring, predicciones, tema, premios, pagos y desempates.
- Generacion y override de brackets.
- Guardado de predicciones por partido, posiciones de grupos/liga y predicciones globales.
- Registro de resultados oficiales.
- Calculo y recalculo de puntajes.
- Auditoria y reportes administrativos.

### `adapters/http`

Expone la API REST, valida payloads basicos, obtiene el usuario autenticado y traduce errores de dominio a codigos HTTP.

Tambien contiene presenters y encoders CSV para no contaminar el core con detalles de transporte.

### `adapters/persistence/postgres`

Implementa los puertos contra PostgreSQL. Maneja SQL, transacciones y mapeo entre filas y entidades de dominio.

### `adapters/persistence/memory`

Implementacion en memoria usada para pruebas y desarrollo sin infraestructura. Mantiene el mismo contrato que PostgreSQL.

### `platform`

Hace wiring de infraestructura:

- `bootstrap`: conecta repositorios, servicios y API HTTP.
- `config`: lee variables de entorno.
- `email`: implementa envio de correos desacoplado por proveedor.
- `security`: utilidades de hash, tokens y contrasenas.

## Modulos Funcionales Construidos

### Autenticacion Y Perfil

Funcionalidades:

- Registro de usuarios.
- Login con token opaco.
- Perfil autenticado.
- Actualizacion de perfil.
- Cambio de contrasena.
- Recuperacion de contrasena mediante proveedor de correo desacoplado.
- Usuario seed `superadmin` con `must_change_password = true`.
- Bloqueo de endpoints sensibles cuando el usuario debe cambiar contrasena.

Flujo de autenticacion:

```mermaid
sequenceDiagram
    participant Client
    participant HTTP
    participant AuthService
    participant AuthRepository
    participant DB

    Client->>HTTP: POST /api/v1/auth/login
    HTTP->>AuthService: Login(identifier, password)
    AuthService->>AuthRepository: Find user + validate password
    AuthRepository->>DB: users, sessions
    DB-->>AuthRepository: user/session
    AuthRepository-->>AuthService: session token
    AuthService-->>HTTP: AuthResult
    HTTP-->>Client: user, token, expires_at
```

### Torneos Y Formatos

El backend soporta torneos configurables:

- Deportes por metadata del torneo.
- Etapas tipo grupo, liga o knockout.
- Grupos y equipos.
- Partidos con slots fijos o dinamicos.
- Reglas de avance.
- Tiebreakers configurables.
- Brackets generados con seeds, byes y slots manuales.
- Overrides manuales de slots cuando el admin necesita ajustar llaves.

Los brackets no estan limitados a 32, 64 o 128 participantes. Esos numeros son ejemplos comunes; el modelo soporta tamanos configurables siempre que la combinacion de reglas, clasificados y byes sea valida.

### Pollas

Una polla representa una competencia privada sobre un torneo.

Incluye:

- Nombre, descripcion, codigo de invitacion y fee de entrada.
- Participantes y rol por polla.
- Responsable de recaudo.
- Tema visual configurable por polla.
- Reglas de puntaje.
- Configuracion de modo de prediccion.
- Overrides de prediccion por etapa o partido.
- Reglas de premios.
- Politica de desempate de ranking.
- Permisos efectivos expuestos al frontend.

### Predicciones Por Partido

El participante puede pronosticar segun configuracion:

- Marcador exacto.
- Resultado correcto por marcador.
- Local / empate / visitante sin marcador.
- Combinaciones de scoring acumulativo.
- Bonus sorpresa para resultado menos probable.

El cierre de predicciones depende del inicio del partido y `prediction_close_hours_before`.

### Predicciones De Posiciones

Para grupos o ligas, el participante puede pronosticar el orden final de equipos.

El sistema puede sugerir posiciones derivadas de los marcadores pronosticados, pero el usuario puede modificar manualmente el orden aunque no coincida con sus marcadores.

### Predicciones Globales Administrables

El admin puede configurar un catalogo de reglas globales por polla sin depender de codigo nuevo para cada caso.

Tipos soportados:

- `team`
- `player`
- `text`
- `number`
- `number_range`
- `boolean`

Ejemplos:

- Goleador.
- Asistente.
- Total de amarillas.
- Total de rojas.
- Penales cobrados.
- Tercer y cuarto puesto.
- Cualquier regla personalizada como texto o numero.

Se soportan alias para valores textuales, por ejemplo `mbappe`, `mbape` y `kylian mbappe` pueden resolverse como una misma respuesta cuando el admin configura alias.

### Resultados Oficiales Y Puntaje

El admin registra resultados oficiales por partido y resultados globales.

Cuando se registra un resultado:

1. Se valida permiso de admin de polla.
2. Se valida que la prediccion del partido ya este cerrada.
3. Se toman las predicciones afectadas.
4. Se calculan eventos de puntaje por regla.
5. Se reemplazan los eventos anteriores de esa unidad de resultado.
6. Se audita el cambio.

```mermaid
sequenceDiagram
    participant Admin
    participant HTTP
    participant PredictionService
    participant PredictionRepo
    participant DB

    Admin->>HTTP: PUT /pools/{id}/match-results/{match_id}
    HTTP->>PredictionService: SaveMatchResult
    PredictionService->>PredictionRepo: List predictions, rules, bonuses
    PredictionService->>PredictionService: scoreMatchPredictions
    PredictionService->>PredictionRepo: SaveMatchResultWithPointEvents
    PredictionRepo->>DB: transaction: result + point_events + audit_logs
    DB-->>PredictionRepo: saved result
    PredictionRepo-->>PredictionService: MatchResult
    PredictionService-->>HTTP: MatchResult
```

### Ranking, Desempates Y Premios

El ranking se calcula a partir de `point_events`.

El backend soporta:

- Totales por usuario.
- Detalle de puntos por usuario.
- Ranking general.
- Desempates automaticos configurables.
- Desempates manuales con bitacora.
- Politica de empate para premios.
- Reglas de premios por posicion y porcentaje.
- Vista previa de premios con recaudo confirmado.
- Division de premios cuando la politica permite empate.

### Pagos Y Recaudo

El admin o responsable de recaudo puede gestionar pagos:

- Monto.
- Moneda.
- Metodo.
- Referencia.
- Estado: pendiente, confirmado o rechazado.
- Confirmador y fecha de confirmacion.

El reporte de ranking y pagos cruza ranking, premios estimados y estado de pago.

### Auditoria Y Reportes

El backend registra auditoria para operaciones sensibles:

- Resultados de partido.
- Posiciones oficiales.
- Desempates manuales de ranking.
- Overrides de slots.
- Alias globales.
- Solicitudes de recalculo manual.

Reportes administrativos:

- `GET /api/v1/pools/{id}/reports/predictions.csv`
- `GET /api/v1/pools/{id}/reports/ranking-payments.csv`
- `GET /api/v1/pools/{id}/audit-logs`
- `POST /api/v1/pools/{id}/recalculations`

El recalculo manual vuelve a generar eventos de puntaje para resultados de partido y resultados globales existentes, y luego registra en bitacora los conteos procesados.

Los CSV se generan en el adaptador HTTP y usan sanitizacion contra CSV injection para celdas que empiezan con `=`, `+`, `-` o `@`.

## Modelo De Datos Principal

```mermaid
erDiagram
    users ||--o{ sessions : owns
    users ||--o{ pool_participants : joins
    tournaments ||--o{ stages : has
    tournaments ||--o{ teams : has
    stages ||--o{ tournament_groups : has
    stages ||--o{ matches : has
    pools ||--o{ pool_participants : has
    pools ||--o{ scoring_rules : configures
    pools ||--o{ prize_rules : configures
    pools ||--o{ payments : tracks
    pools ||--o{ predictions : contains
    pools ||--o{ standing_predictions : contains
    pools ||--o{ global_predictions : contains
    pools ||--o{ point_events : scores
    matches ||--o{ predictions : predicted_by
    matches ||--o{ match_results : resolved_by
    predictions ||--o{ point_events : generates
    standing_predictions ||--o{ point_events : generates
    global_predictions ||--o{ point_events : generates
```

## Autorizacion

PollaVAR usa dos niveles de autorizacion:

- Rol global: almacenado en `users.role`.
- Rol por polla: almacenado en `pool_participants.role`.

El backend es la fuente de verdad de autorizacion. El frontend puede ocultar o mostrar botones segun permisos efectivos, pero eso solo mejora UX y no reemplaza validaciones del backend.

### Roles

| Rol | Alcance | Significado |
| --- | --- | --- |
| `participant` | Global y polla | Rol global por defecto y rol normal dentro de una polla. |
| `pool_admin` | Polla | Usuario que puede configurar y operar una polla especifica. |
| `collection_responsible` | Responsabilidad de polla | Usuario configurado como responsable de recaudo de una polla. |
| `superadmin` | Global | Operador de plataforma. Reservado para administracion global. |

Los roles globales estan limitados a `participant` y `superadmin`. La administracion de una polla siempre se decide con `pool_participants.role` para la polla objetivo.

### Matriz De Permisos

| Capacidad | Participant | Pool admin | Collection responsible | Superadmin |
| --- | --- | --- | --- | --- |
| Ver polla vinculada | Si | Si | Si, si es miembro | Solo plataforma cuando exista endpoint explicito |
| Enviar predicciones propias antes del cierre | Si | Si | Si, si es miembro | Sin acceso implicito a pollas |
| Ver ranking, reglas y premios | Si | Si | Si, si es miembro | Sin acceso implicito a pollas |
| Configurar reglas de puntaje | No | Si | No | Sin acceso implicito a pollas |
| Configurar predicciones | No | Si | No | Sin acceso implicito a pollas |
| Configurar tema de polla | No | Si | No | Sin acceso implicito a pollas |
| Configurar premios | No | Si | No | Sin acceso implicito a pollas |
| Gestionar pagos | No | Si | Si | Sin acceso implicito a pollas |
| Cargar resultados oficiales | No | Si | No | Sin acceso implicito a pollas |
| Generar snapshots de predicciones cerradas | No | Si | No | Sin acceso implicito a pollas |
| Exportar reportes administrativos | No | Si | No | Sin acceso implicito a pollas |
| Consultar auditoria filtrable | No | Si | No | Sin acceso implicito a pollas |
| Recalcular puntos manualmente | No | Si | No | Sin acceso implicito a pollas |
| Configurar brackets/tiebreakers de torneo | No | No | No | Si |

### Semantica De Errores

| Escenario | Error |
| --- | --- |
| Sesion faltante o invalida | `401 unauthorized` |
| Usuario autenticado sin permiso | `403 forbidden` |
| Usuario no miembro de una polla | El repositorio evita filtrar detalles y devuelve error seguro segun contrato del endpoint. |
| Usuario debe cambiar contrasena | `403 password_change_required` |
| Payload invalido o regla de negocio invalida | `400 invalid_input` |
| Prediccion o resultado aun abierto | `409 prediction_open` |

## Seguridad

Controles implementados:

- Tokens opacos persistidos en `sessions`.
- Hash de contrasenas en capa de seguridad.
- Reset de contrasena con token y proveedor de correo desacoplado.
- `must_change_password` para primer acceso de superadmin seed.
- Autorizacion centralizada en casos de uso.
- Validacion de pertenencia a polla antes de consultar o modificar recursos.
- Sanitizacion de CSV para evitar formula injection.
- CORS y headers basicos desde adaptador HTTP.
- Transacciones PostgreSQL para operaciones que combinan resultados, puntos y auditoria.

## Persistencia Y Migraciones

La base de datos se crea desde cero con migraciones incrementales. La regla actual del proyecto es modificar la migracion original cuando una tabla aun no ha sido publicada de forma estable, evitando migraciones correctivas innecesarias para una base nueva.

PostgreSQL se usa como base principal. Los repositorios en memoria siguen existiendo para pruebas unitarias y desarrollo aislado.

Entidades persistidas relevantes:

- `users`, `sessions`, `password_reset_tokens`
- `tournaments`, `stages`, `teams`, `tournament_groups`, `matches`
- `pools`, `pool_participants`
- `scoring_rules`, `prediction_settings_overrides`
- `predictions`, `standing_predictions`, `global_predictions`
- `match_results`, `official_standings`, `global_prediction_results`
- `point_events`
- `payments`, `prize_rules`
- `audit_logs`

## API Principal

La especificacion completa vive en `docs/specs/openapi.yaml`. A nivel arquitectonico, las familias principales son:

```txt
GET  /ping
GET  /api/v1/status

POST /api/v1/auth/register
POST /api/v1/auth/login
GET  /api/v1/auth/me
PUT  /api/v1/auth/me
PUT  /api/v1/auth/password
POST /api/v1/auth/password-reset
PUT  /api/v1/auth/password-reset

GET  /api/v1/tournaments
GET  /api/v1/tournaments/{slug}
PUT  /api/v1/tournaments/{id}/tiebreakers
PUT  /api/v1/tournaments/{id}/matches/{match_id}/slots
POST /api/v1/tournaments/{id}/brackets/generate

POST /api/v1/pools
GET  /api/v1/pools
POST /api/v1/pools/join
GET  /api/v1/pools/{id}

GET  /api/v1/pools/{id}/scoring-rules
PUT  /api/v1/pools/{id}/scoring-rules
PUT  /api/v1/pools/{id}/prediction-settings
PUT  /api/v1/pools/{id}/theme

GET  /api/v1/pools/{id}/predictions
GET  /api/v1/pools/{id}/predictions/summary
GET  /api/v1/pools/{id}/predictions/statuses
PUT  /api/v1/pools/{id}/predictions/{match_id}

GET  /api/v1/pools/{id}/standing-predictions
PUT  /api/v1/pools/{id}/standing-predictions/{group_id}

GET  /api/v1/pools/{id}/global-prediction-templates
PUT  /api/v1/pools/{id}/global-prediction-templates/{template_code}
GET  /api/v1/pools/{id}/global-prediction-definitions
PUT  /api/v1/pools/{id}/global-prediction-definitions
GET  /api/v1/pools/{id}/global-predictions
PUT  /api/v1/pools/{id}/global-predictions/{definition_code}
GET  /api/v1/pools/{id}/global-results
PUT  /api/v1/pools/{id}/global-results/{definition_code}

PUT  /api/v1/pools/{id}/match-results/{match_id}
GET  /api/v1/pools/{id}/match-results/{match_id}/audit-logs
GET  /api/v1/pools/{id}/official-standings
PUT  /api/v1/pools/{id}/official-standings

GET  /api/v1/pools/{id}/ranking
GET  /api/v1/pools/{id}/ranking/{user_id}/points
GET  /api/v1/pools/{id}/ranking/{user_id}/closed-predictions

GET  /api/v1/pools/{id}/payments
PUT  /api/v1/pools/{id}/payments/{user_id}
GET  /api/v1/pools/{id}/payments.csv

GET  /api/v1/pools/{id}/reports/predictions.csv
GET  /api/v1/pools/{id}/reports/ranking-payments.csv
GET  /api/v1/pools/{id}/audit-logs
POST /api/v1/pools/{id}/recalculations
```

## Integraciones Externas

Implementado:

- Correo desacoplado para recuperacion de contrasena. El proveedor puede cambiar sin afectar casos de uso.

Planeado para etapas posteriores:

- Servicio externo de resultados deportivos.
- Servicio externo de cuotas/apuestas para sugerir probabilidades y bonus sorpresa por mayor cuota.

El diseno actual permite sumar estos proveedores como adaptadores externos detras de puertos del core.

## Testing Y Validacion

Estrategia actual:

- Tests unitarios de dominio y casos de uso.
- Tests de adaptadores HTTP.
- Tests de repositorios memory y PostgreSQL con fakes.
- Repositorios en memoria para validar comportamiento sin infraestructura.

Comandos habituales:

```txt
GOCACHE=/private/tmp/pollavar-go-cache go test ./...
go fmt ./...
```

## Decisiones Relevantes

- Separacion fisica de frontend y backend en repos distintos: `pollavar-front` y `pollavar-back`.
- Backend con arquitectura hexagonal.
- PostgreSQL como base principal.
- Migraciones dentro del backend.
- Seeds separados en scripts para ejecucion controlada.
- Reglas globales administrables para evitar codigo nuevo por cada pronostico especial.
- Brackets completamente configurables, no amarrados al Mundial 2026.
- Autorizacion efectiva calculada en backend y consumida por frontend.
- Reportes administrativos en CSV como formato inicial compatible con Excel.

## Glosario

| Termino | Significado |
| --- | --- |
| Polla | Competencia privada de pronosticos sobre un torneo. |
| Pool admin | Administrador de una polla especifica. |
| Superadmin | Operador global de plataforma. |
| Bye | Pase directo en un bracket cuando no todos los seeds juegan en la primera ronda. |
| Seed | Posicion inicial usada para ordenar participantes o equipos en una llave. |
| Point event | Evento granular de puntaje generado por una regla acertada. |
| Snapshot | Foto de predicciones cerradas para auditoria. |
| Bonus sorpresa | Puntos extra por acertar el resultado menos probable. |
| Prediccion global | Pronostico que aplica a toda la polla o torneo, no a un partido especifico. |
