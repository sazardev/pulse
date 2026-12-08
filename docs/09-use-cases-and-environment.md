# 09 · Laravel Go en todo el entorno: casos de uso

Este documento investiga **dónde y cómo se aplica Laravel for Go**: el modelo de procesos en que vive, los entornos que atraviesa y los casos de uso para los que encaja (y los que no). Cada afirmación está contrastada con la documentación instalada del framework (`go.laravel.com v0.2.0`) y con el código de Pulse.

## 1 · El modelo de ejecución: una app, varios procesos

Laravel for Go no es "un servidor": es **una aplicación compilada a un binario** que se ejecuta en distintos roles. Pulse los corre todos:

| Proceso | Comando | Qué hace | En Pulse |
|---|---|---|---|
| Servidor HTTP | `laravel serve` / `app serve` | Atiende requests (web, API, WebSockets de Reverb si se arranca) | `pulse-app.service` |
| Worker de colas | `laravel queue:work` | Ejecuta jobs, listeners en cola, broadcast, mail, workflows | `pulse-app.service` |
| Scheduler | `laravel schedule:work` (o cron `schedule:run`) | Dispara tareas programadas | `check-slas` (5 min), `prune-notifications` (diario) |
| Servidor WebSocket | `laravel reverb:start` | Mantiene conexiones y publica broadcasts | `pulse-app.service` |
| CLI | `laravel <comando>` | Migraciones, seeders, consola propia, mantenimiento | `laravel migrate`, `token:issue`… |
| Tests | `go test ./...` | Aplicación aislada por test | 110 tests |

Consecuencia práctica: **el código no asume que corre dentro de un request**. Un handler, un job, un comando y un listener comparten el mismo estilo (`ctx context.Context` primero), pero un job no tiene usuario logueado ni sesión: se le pasa el contexto que necesita (`auth.WithUser`, IDs en el struct del job).

## 2 · Matriz de entornos

| Entorno | Servidor | Base de datos | Cola | Broadcast | Mail |
|---|---|---|---|---|---|
| **Local** (`laravel dev`) | 127.0.0.1:8000 | Postgres local | `database` | `reverb` | `log` |
| **Testing** (`tests.New`) | cliente de test | transacción sobre la BD de test | `sync` | `discard` | `log` |
| **Producción** (`run.sh`) | 127.0.0.1:8000 tras Cloudflare | Postgres | `database` | `reverb` (wss público) | `log` o proveedor |
| **CI** (GitHub Actions) | cliente de test | servicio Postgres 17 | `sync` | `discard` | `log` |

Regla: la **configuración** cambia por entorno, el **código no**. Todo lo variable vive en `.env` (o en `laraveltest.Env` en tests), y `bootstrap/app.go` solo decide estructura.

## 3 · Casos de uso: dónde encaja y qué usar

### 3.1 SaaS multi-tenant de equipos ✅ (es Pulse)

- **Piezas**: `auth.Session`, políticas por modelo, middleware propio de tenant (`support/teams`), `models` con `team_id`, `inertia` para la UI.
- **Claves**: el tenant se resuelve una vez por request y viaja en contexto; 404 en vez de 403 entre tenants; roles en la tabla puente, no en el user.
- **Límite**: no trae un paquete de "tenancy" mágico; lo construyes (como aquí) o usas subdominios con middleware.

### 3.2 API JSON / backend móvil ✅

- **Piezas**: `routes/api.go` (grupo API sin sesión), `auth.Via` con un guard de token propio, `web.JSON`, `r.Validate` (responde 422 JSON), `r.Page` + `Paginate`, `middleware.ThrottlePerMinute`.
- **Claves**: tokens hasheados; el mismo modelo y validación que la web.
- **Límite**: si necesitas OAuth2/OpenID completo, montas el servidor de autorización tú (solo hay guard funcional y login social de consumidor).

### 3.3 Colaboración en tiempo real ✅ (Pulse: chat, notificaciones)

- **Piezas**: `broadcast` + canales privados (`routes/channels.go`), Reverb incluido, `inertia` **live props**, `useEcho` en React.
- **Claves**: evento de dominio con `BroadcastOn()`; el canal autoriza por membresía; la UI refresca props parciales, no hace polling. Para avisos a un usuario concreto: canal `users.{id}`.
- **Límite**: eventos de cliente (`whisper`, p. ej. "escribiendo…") existen pero no se prueban en servidor; el orden lo da Reverb, no la app.

### 3.4 Trabajo asíncrono y procesos largos ✅ (Pulse: mail, webhook, SLA, escalado)

- **Piezas**: `queue` (jobs como structs con `Handle(ctx)`), `workflow` (pasos durables, `run.Sleep`, `run.Step`), `schedule`, `event.Dispatch` a listeners.
- **Claves**: lo lento fuera del request; jobs serializables (IDs, nunca conexiones); workflows para esperas de horas o días; `escalated_at` para idempotencia.
- **Límite**: necesitas un worker vivo y una cola que soporte delays (`database`, `redis`, `sqs`).

### 3.5 Integraciones salientes ✅ (Pulse: mail, SMS, Slack, webhook)

- **Piezas**: `mail`, `sms`, `slack` (vía `notification`), `httpclient`, `notifications` con canales.
- **Claves**: transportes gated por env (`log` sin credenciales), fakes en tests (`mailtest`, `smstest`, `slacktest`, `httpclienttest`).
- **Límite**: Slack pide app propia; SMS reales piden proveedor (Telnyx).

### 3.6 Herramientas internas / back-office ✅

- **Piezas**: auth de sesión, Inertia + React, políticas, comandos de consola, `exports` CSV, tablas de auditoría.
- **Claves**: pocos usuarios, mucha lógica de permisos y trazabilidad; el despliegue de un binario es trivial.
- **Límite**: si el frontend necesita mucha interactividad offline-first, Inertia no es la mejor herramienta.

### 3.7 Páginas públicas ✅ (Pulse: landing, status page)

- **Piezas**: rutas fuera de `auth.Authenticate`, `inertia.Render`, `head` para metadatos SEO, templates `views` si quieres HTML puro.
- **Claves**: no cargar props privadas; `share()` solo consulta datos si hay usuario. Cache para páginas calientes (`cache.Remember`).
- **Límite**: no es un generador estático; si el tráfico es enorme, cachea en borde (Cloudflare) o pre-renderiza.

### 3.8 CLI y herramientas de datos 🟡

- **Piezas**: `console` (comandos con `Arguments`, `Flags`, `c.Args`), `process` para invocar binarios, `db` para consultas, `artisan`-style `laravel list`.
- **Claves**: útil cuando ya tienes una app Laravel Go y quieres tareas administrativas (`token:issue`).
- **Límite**: para un CLI puro, Go plano con `flag`/`cobra` pesa menos que arrastrar el framework.

### 3.9 Backend para agentes de IA 🟡

- **Piezas**: `httpclient` para llamar a APIs de modelos, `search` (texto y vectorial semántico), `queue`/`workflow` para runs largos, `task.Run` para paralelizar llamadas, skills del framework para que los agentes escriban código idiomático.
- **Claves**: el framework está pensado para guardar conversaciones, ejecutar tool calls en cola y exponer herramientas HTTP.
- **Límite**: el SDK de modelos y la orquestación de agentes los trae tu código; aquí solo hay las piezas de infraestructura.

### 3.10 Paquetes reutilizables 🟡

- **Piezas**: `packages` (un paquete puede añadir rutas, middleware, vistas, assets, migraciones, comandos, canales…). Se registra en `Options.Packages`.
- **Claves**: extraer dominios (p. ej. el chat) a un paquete con `Register`.
- **Límite**: para este proyecto sería sobre-ingeniería; tiene sentido al compartir código entre apps.

## 4 · Mapa subsistema → necesidad

| Necesidad | Paquete(s) de Laravel Go | Ejemplo en Pulse |
|---|---|---|
| Peticiones y respuestas | `routing`, `requests`, `responses`, `handlers`, `middleware` | Todo `handlers/` |
| Autenticación | `auth` (+ `auth/social`) | `handlers/sessions`, `sociallogin` |
| Permisos | `auth` políticas | `models/team.go`, `models/incident.go` |
| Validación | `validation`, `web.Validate` | Formularios de todos los handlers |
| Datos | `models`, `db`, `migrations`, `schema`, `factories`, `seeding` | `models/`, `database/` |
| UI server-driven | `inertia`, `head`, `vite`, `views`, `templates` | `resources/` |
| Tiempo real | `broadcasting`, `websockets` | `events/`, `routes/channels.go` |
| Fondo | `queues`, `workflows`, `scheduling`, `tasks` | `jobs/`, `workflows/`, `tasks/` |
| Comunicación saliente | `mail`, `sms`, `slack`, `notifications`, `http-client` | `mails/`, `notifications/` |
| Almacenamiento | `storage`, `filesystem` | Avatares, adjuntos |
| Búsqueda | `search` (+ vector) | `models/incident.go` |
| Caché / límites | `cache`, `rate-limiting` | Stats 30 s, login 5/min |
| Configuración / contexto | `config`, `context`, `services` | `bootstrap/app.go` |
| Seguridad cripto | `crypt`, `hash`, `csrf`, `cookies` | Contraseñas, CSRF de Inertia |
| Consola / operación | `console`, `processes` | `token:issue`, `down`/`up` |
| Observabilidad | `tracing` (OTel), `logging` | `.env` OTLP (opcional) |
| Testing | `laraveltest` + fakes (`queuetest`, `mailtest`…) | `tests/` |

## 5 · Dónde NO aplica

- **Frontend SPA puro o JAMstack**: Laravel Go brilla sirviendo páginas; si el backend es mínimo, un framework JS es más directo.
- **Servicios con estado pesado en memoria o ML**: el modelo de ejecución es stateless por request; el estado va a la base de datos.
- **Proyectos que necesitan el ecosistema PHP de Laravel**: esto es Laravel *for Go*, no Laravel PHP; los paquetes PHP no aplican.
- **Scripts de un solo uso**: el framework añade ceremonia que un `go run` no necesita.

## 6 · Receta para un caso nuevo

1. **¿Hay usuarios y permisos?** → `auth.Session` + políticas + tenant check.
2. **¿Hay datos estructurados?** → modelos + migraciones + factories desde el día uno.
3. **¿Hay trabajo lento?** → cola; si espera horas/días o depende de eventos externos → workflow.
4. **¿Debe actualizarse sin recargar?** → evento broadcasteado + live props.
5. **¿Se repite en el tiempo?** → `schedule` o `tasks` (ticks).
6. **¿Sale algo hacia fuera?** → mail/notificación/http client con transporte gated por env.
7. **¿Se ve en un navegador?** → Inertia + React tipado; si no, JSON o CSV.
8. **¿Cómo lo demuestro?** → test de comportamiento: happy path, validación, invitado, sin permiso, cross-tenant.
9. **¿Cómo lo opero?** → `/up`, logs a stderr, `down`/`up`, workers y scheduler supervisados.

## 7 · Observabilidad y operación

- **Health check**: `/up` (configurable en `bootstrap/app.go`) para el túnel y monitores.
- **Logs**: `LOG_CHANNEL=stderr` → `journalctl --user -u pulse-app`.
- **Tracing**: OpenTelemetry integrado. Con `OTEL_EXPORTER_OTLP_ENDPOINT` (o `..._TRACES_ENDPOINT`), `OTEL_SERVICE_NAME` y headers opcionales, exporta spans de requests, queries, cache, HTTP saliente, jobs y comandos. `OTEL_SDK_DISABLED=true` lo apaga (como hacen los tests).
- **Mantenimiento**: `laravel down` / `laravel up` para ventanas de despliegue.
- **Errores**: `APP_DEBUG=false` en producción; la página `Error.tsx` está personalizada.
