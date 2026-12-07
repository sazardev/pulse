# 01 · Arquitectura

## Stack

| Capa | Tecnología |
|---|---|
| Lenguaje | Go 1.27 |
| Framework | Laravel for Go `go.laravel.com v0.2.0` (beta, MIT) |
| Base de datos | PostgreSQL |
| Frontend | Inertia.js 3 + React 19 + TypeScript 5.9 + Tailwind CSS 4 |
| Build frontend | Vite Plus (`vp`) |
| WebSockets | Reverb (servidor incluido en el framework, escrito en Go) |
| Colas / workflows | Conductor `database` de Laravel |
| Ingress | Cloudflare Tunnel (`cloudflared`) |

## Cómo arranca la aplicación

```
main.go                      → laravel.Run(bootstrap.Options())
bootstrap/app.go             → declara TODO lo que compone la app
go.laravel.com               → construye la app y arranca el servidor HTTP
```

`bootstrap/app.go` es el punto central de configuración. Su función `Options()` registra:

- **Routes**: `web`, `api`, `channels` (autorización de canales de broadcast) y health check en `/up`.
- **Middleware**: `auth.Session[models.User]{}` (sesión + usuario), `inertia.Middleware{Share: share, ErrorPage: "Error"}` y `m.Proxies` para confiar en el túnel de Cloudflare.
- **Drivers**: `postgres.Driver`.
- **Migrations / Schema / Seeders**: `migrations.All`, `schema.Dumps`, `seeders.All`.
- **Commands / Schedule**: `commands.All` y `commands.Schedule`.
- **Listeners / Jobs / Workflows / Features**: `listeners.All`, `jobs.All`, `workflows.All`, `features.All`.
- **Searchable**: `models.Incident{}` (búsqueda full-text).
- **Head**: título y descripción por defecto de las páginas.
- **Services**: `laravel.BuildServices(services.New)`.

La función `share()` de ese mismo archivo alimenta las props globales de Inertia en cada página:

| Prop | Contenido |
|---|---|
| `name` | Nombre de la app (`APP_NAME`). |
| `status` / `token` | Mensajes flash de la sesión (éxito / token de API recién creado). |
| `auth.user` | Usuario autenticado (id, nombre, email, username, avatar, verificación, onboarding). |
| `unreadNotifications` | Notificaciones internas sin leer. |
| `myTeams` | Equipos a los que pertenece el usuario (con su rol). |
| `currentTeam` | Equipo actual del request (si el middleware lo resolvió). |
| `socialProviders` | Proveedores OAuth configurados (por env). |

## Ciclo de vida de un request

```
HTTP request
  └─ middleware globales (proxies, seguridad, CORS, CSRF en web…)
      └─ grupo web: sesión → auth.Session → inertia
          └─ ruta (grupo con middleware de ruta)
              ├─ auth.Authenticate        (exige sesión; si no, redirige a login)
              └─ teams.Resolve            (carga el equipo actual de la sesión)
                  └─ handler  →  *web.Response
                      ├─ inertia.Render(...)  → app.html + datos JSON de la página
                      ├─ web.Redirect / web.RedirectRoute
                      └─ web.JSON (API)
```

Detalles clave:

- `teams.Resolve` (en `support/teams/teams.go`) lee `team_id` de la sesión, comprueba que el usuario sea miembro y, si no hay equipo, redirige a `/onboarding` o `/teams/create`. El equipo se pasa al resto del request por el **contexto** (`context.WithValue`, patrón oficial de la documentación) y se lee con `teams.FromContext(r)`.
- Los handlers reciben `*web.Request`, que **es** un `context.Context`: se pasa `r` directamente a modelos, servicios y queries.
- Los errores de los handlers se devuelven con `web.Fail(err)`; el framework los convierte en respuesta de error (404, 403, redirección con errores de validación…).

## Mapa de carpetas

```
.
├── main.go                     Entrada de la app
├── bootstrap/app.go            Composición de toda la aplicación
├── routes/
│   ├── web.go                  Rutas HTML/Inertia
│   ├── api.go                  Rutas JSON
│   └── channels.go             Autorización de canales de broadcast
├── models/                     Structs = modelos (sin base type), enums y políticas
├── handlers/<recurso>/         Handlers HTTP, un paquete por recurso
├── actions/                    Operaciones de dominio reutilizables (sin HTTP)
├── events/                     Eventos de dominio (algunos se broadcastean)
├── listeners/                  Listeners registrados en listeners.All
├── jobs/                       Jobs en cola (registrados en jobs.All)
├── workflows/                  Workflows durables (escalado de SLA)
├── mails/                      Mailables (vistas HTML en resources/views/mails)
├── notifications/              Notificaciones nativas (mail, Slack)
├── features/                   Feature flags
├── services/services.go        Servicios de la app (URLs, on-call, webhook, slack…)
├── support/teams/              Middleware de equipo actual + helpers de contexto
├── tasks/sla.go                Barrido de SLA y limpieza programados
├── commands/                   Comandos de consola y schedule
├── database/
│   ├── migrations/             Esquema (21 migraciones) + migrations.All
│   ├── factories/              Factories para tests y seeders
│   ├── seeders/                Datos demo
│   └── schema/                 Dumps opcionales de esquema
├── resources/
│   ├── js/                     Frontend React (pages, layouts, components, types)
│   ├── css/app.css             Tailwind + capa del tema claro
│   └── views/                  app.html (raíz de Inertia) y vistas de mail
├── tests/
│   ├── tests.go                Cliente de test y helpers (Team, Join, Incident, APIToken)
│   └── feature/                84 tests de comportamiento
├── deploy/cloudflare/          Config de referencia del túnel y entorno de producción
└── docs/                       Esta documentación
```

## Convenciones del proyecto

- Un paquete por recurso en `handlers/`, con acciones CRUD (`Index`, `Show`, `Store`, `Update`, `Destroy`). Las operaciones que no encajan crean un sub-recurso propio (por ejemplo `incidentstatuses`, `invitationacceptances`).
- Handlers finos: validar → autorizar → actuar → responder.
- La lógica multi-paso se extrae a `actions/` como funciones planas que reciben `context.Context`.
- Políticas junto al modelo (`models/<modelo>.go`), nunca en el handler.
- Aislamiento entre equipos: `auth.DenyAsNotFound()` para no revelar que un recurso existe.
