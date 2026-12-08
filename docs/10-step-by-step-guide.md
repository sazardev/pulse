# 10 · Guía completa paso a paso

Esta guía te lleva de cero a entender y operar Pulse, y a extenderlo con las convenciones del proyecto. Cada paso dice qué haces, qué comando corres, qué debes ver y en qué archivo mirar.

---

## Paso 0 · Requisitos

| Herramienta | Versión | Comprobar |
|---|---|---|
| Go | 1.27+ | `go version` |
| Node.js | 22/24/26 | `node --version` |
| PostgreSQL | 14+ | `pg_isready` |
| Laravel CLI | última | `laravel --version` |
| Git | cualquiera | `git --version` |

Si no tienes el CLI de Laravel:

```bash
curl -fsSL https://laravel.com/install.sh | sh
```

Abre una terminal nueva (el instalador añade `~/.laravel/bin` al `PATH`).

---

## Paso 1 · Poner en marcha el proyecto

```bash
git clone https://github.com/sazardev/pulse.git
cd pulse

cp .env.example .env          # configuración base
# edita .env: APP_KEY, DATABASE_URL, REVERB_APP_KEY/SECRET
laravel migrate --seed --force
laravel dev                   # servidor + queue worker + Vite
```

En otra terminal, para tiempo real:

```bash
laravel reverb:start
```

Abre `http://127.0.0.1:8000` y entra con `test@example.com` / `password`.

**Debes ver**: la landing, el login, y tras entrar el dashboard de incidentes con 3 incidentes de ejemplo y el equipo *Acme*.

> Si `/app` te redirige a `/onboarding`, el usuario aún no está marcado como onboarded: completa el onboarding o usa los usuarios del seeder.

---

## Paso 2 · Reconocer el esqueleto

Lee los archivos en este orden:

1. `main.go` → `laravel.Run(bootstrap.Options())`.
2. `bootstrap/app.go` → TODO lo que compone la app (rutas, middleware, migraciones, jobs, listeners, workflows, features, servicios, head).
3. `routes/web.go`, `routes/api.go`, `routes/channels.go` → el contrato HTTP.
4. `handlers/incidents/incidents.go` → un handler completo (Index/Store/Show/Update).
5. `models/incident.go` → struct + enum + política.
6. `database/migrations/*create_incidents_table.go` → esquema.
7. `tests/feature/incidents_test.go` → comportamiento esperado.

Regla mental: **handler fino** (validar → autorizar → actuar → responder), **modelo = struct + política**, **todo se registra explícitamente**.

---

## Paso 3 · Anatomía de un request

Con la app corriendo:

1. `GET /app` entra por los middleware globales y el grupo `web` (sesión → `auth.Session` → Inertia).
2. `auth.Authenticate` exige sesión; si no hay, `302 /login`.
3. `teams.Resolve` (`support/teams/teams.go`) resuelve el equipo actual desde la sesión y lo mete en el contexto.
4. `incidents.Index` filtra/busca/pagina, calcula estadísticas cacheadas en paralelo y devuelve `inertia.Render("Incidents/Index", props)`.
5. `resources/js/app.tsx` resuelve `pages/Incidents/Index.tsx` y lo hidrata con esas props.

Puedes verlo tú mismo con `laravel route:list`.

---

## Paso 4 · Receta para añadir una función

Sigue siempre el mismo orden (es el que se usó para tags, postmortem, etc.):

1. **Migración**: `laravel make:migration create_x_table` y escribe el esquema en el archivo generado. Postgres y forward-only.
2. **Modelo**: struct en `models/x.go` con tags `json` y `model` para relaciones. Añade enums/helpers y la política (`func VerbX(x *X) auth.Ability[User]`) en el mismo archivo.
3. **Factory**: en `database/factories/x.go` para poder crear registros en tests.
4. **Handler**: paquete `handlers/x/` con acciones CRUD (`Index`, `Store`, `Show`, `Update`, `Destroy`).
5. **Rutas**: regístralas en `routes/web.go` (o `api.go`) con `.Name(...)`.
6. **UI**: página en `resources/js/pages/X/...tsx` y tipo en `resources/js/types/index.ts`.
7. **Test**: `tests/feature/x_test.go` cubriendo happy path, validación, invitado, sin permiso y cross-tenant.
8. **Verifica**: `go test ./...` y `npm run types:check`.

Ejemplo real: el postmortem vive en `handlers/postmortems/postmortems.go`, su columna está en `add_postmortem_and_duplicate_to_incidents_table.go` y su test en `tests/feature/backlog_test.go`.

---

## Paso 5 · Autenticación y cuenta

- **Registro** `/register` → crea usuario, genera username único, envía verificación y va a `/onboarding`.
- **Login** `/login` con rate limit (5/min por email+IP) y "remember me".
- **Reset** `/forgot-password` → enlace por email → `/reset-password/{token}`.
- **Verificación** `/email/verify` y enlace firmado.
- **Perfil** `/settings/profile`: nombre, username, email, avatar y **preferencias de email**.
- **Seguridad** `/settings/security`: contraseña, cerrar otras sesiones y borrar cuenta.
- **Tokens** `/settings/tokens`.

Prueba: inicia sesión, cámbiate el username y mencionate en un comentario.

---

## Paso 6 · Equipos, roles e invitaciones

- Un usuario puede pertenecer a varios equipos; el actual se guarda en la sesión y se cambia desde la sidebar (`POST /teams/{team}/switch`).
- Roles: `owner` > `admin` > `member`. Las reglas están en `models/team.go` (`UpdateTeam`, `DeleteTeam`, `ManageTeamMembers`, `AssignTeamRoles`).
- Invitar: `/team` → email + rol. Llega un correo con `/invitations/{token}`; acepta solo el email invitado.
- Aislamiento: un recurso de otro equipo responde **404**, nunca 403.

Prueba: entra como `test@example.com`, invita a alguien, y ábrete el enlace en una ventana incógnito registrándote con ese email.

---

## Paso 7 · Incidentes de punta a punta

- **Crear**: `/incidents/create` (título, descripción, categoría, severidad). Se calcula el SLA y se disparan eventos.
- **Ciclo de vida**: `open → acknowledged → investigating → resolved → closed` (y reapertura). Transiciones validadas en `models.CanTransition` y aplicadas en `actions.ChangeStatus`.
- **Detalle** `/incidents/{id}`: estado, asignado, SLA, tags, adjuntos, vigilancia, postmortem, duplicado, timeline de comentarios + actividad.
- **Asignar**: select de miembros del equipo.
- **Vigilar**: botón Watch; los watchers reciben email de comentarios.
- **Adjuntar**: subida validada por tipo/tamaño, descarga autorizada.
- **Duplicado**: enlaza a otro incidente del mismo equipo y lo resuelve.

Flujo de fondo al crear un incidente (`listeners/incidents.go`): mail al owner, SMS al on-call, webhook, Slack y arranque del workflow de escalado.

---

## Paso 8 · Chat en tiempo real

- `/chat` redirige al canal general; `/chat/{id}` abre uno privado o general.
- Escribe `@` para ver sugerencias de miembros; `Enter` envía, `Shift+Enter` salta línea.
- Reacciones con iconos, respuestas en hilo (botón reply), avisos (admins) y borrado de tus mensajes.
- El evento `ChatUpdated` se broadcastea por el canal privado de la conversación y la página usa **Inertia live props** para refrescar sin recargar.
- La campana escucha `NotificationCreated` en tu canal de usuario y se actualiza al instante.

Prueba real: abre dos navegadores (test y ana), manda un mensaje mencionando `@ana` y mira cómo llega el aviso sin recargar.

---

## Paso 9 · Consumir la API

1. Crea un token en `/settings/tokens` (o `laravel token:issue EMAIL`).
2. Llama:

```bash
curl -H "Authorization: Bearer <token>" \
  "http://127.0.0.1:8000/api/incidents?status=open&page=1"

curl -X POST -H "Authorization: Bearer <token>" -H "Content-Type: application/json" \
  -d '{"title":"From API","description":"Created by script","category":"outage","severity":"high"}' \
  http://127.0.0.1:8000/api/incidents

curl -X POST -H "Authorization: Bearer <token>" -H "Content-Type: application/json" \
  -d '{"status":"acknowledged"}' \
  http://127.0.0.1:8000/api/incidents/1/status
```

Sin token: `401`. Límite: 60 req/min. Cada token se guarda hasheado.

---

## Paso 10 · Trabajo en segundo plano

- **Colas**: `jobs/` registrados en `jobs.All`; `laravel queue:work` los ejecuta.
- **Eventos → listeners**: `events/` + `listeners/`, registrados en `listeners.All`.
- **Workflows**: `workflows/escalation.go`; el run sobrevive a reinicios. `laravel workflow:list`, `workflow:show ID`, `workflow:recover`.
- **Scheduler**: `commands/schedule.go` → `check-slas` cada 5 min y `prune-notifications` diario. `laravel schedule:list` los muestra.
- **Mail**: `mails/` + vistas HTML en `resources/views/mails/`.

---

## Paso 11 · Entender el frontend

- `resources/js/app.tsx`: Inertia + Echo + live props.
- `layouts/AppLayout.tsx`: sidebar, equipo actual, campana en vivo, tema.
- `components/`: `ui.tsx` (badges/avatar/fechas), `form.tsx` (campos y botones), `page.tsx` (cabecera/vacío), `ThemeToggle`, `ConfirmButton`, `CopyButton`, `social`.
- `resources/css/app.css`: Tailwind + capa del tema claro.
- Tipos en `types/index.ts`.
- Formularios: `<Form>` de Inertia; chat y menciones usan `useForm` por control fino.

Comandos: `npm run types:check`, `npm run check`, `npm run build`.

---

## Paso 12 · Escribir tests

```go
client := tests.New(t)
user := client.Create(factories.User)
team := tests.Team(client, user, models.RoleOwner)

client.ActingAs(&user).Get("/app").AssertOK().AssertInertia("Incidents/Index")
```

Helpers: `tests.Team`, `tests.Join`, `tests.Incident`, `tests.APIToken`. Fakes: `queuetest`, `mailtest`, `broadcasttest`, `httpclienttest`, `slacktest`, `laraveltest.FakeDisk`, `FakeSocial`. Más detalle en `docs/06-testing.md`.

```bash
go test ./...                                  # todo
go test ./tests/feature -run TestReactionsToggle -v
```

---

## Paso 13 · Desplegar

Producción actual (sin abrir puertos):

- App + queue + Reverb: `pulse-app.service` (usuario) → `deploy/cloudflare/run.sh`.
- Túnel: `pulse-tunnel.service` → `~/.cloudflared/pulse.yml`.
- URLs: `https://pulse-ui.sazardev.stream` y `wss://pulse-socket.sazardev.stream`.

```bash
systemctl --user status pulse-app pulse-tunnel
systemctl --user restart pulse-app     # tras cambios
journalctl --user -u pulse-app -f      # logs
```

Modo mantenimiento: `laravel down` / `laravel up` (o `make down` / `make up`).

---

## Paso 14 · Problemas comunes

| Síntoma | Causa / arreglo |
|---|---|
| 500 "isn't in the manifest" | Recompila el frontend: `npm run build` y reinicia. |
| Redirige siempre a `/onboarding` | Usuario sin equipo: crea uno o acepta una invitación. |
| No llegan emails | `MAIL_MAILER=log` en desarrollo: el contenido está en el log del servicio. |
| WebSockets no actualizan | Reverb debe estar corriendo y `BROADCAST_CONNECTION=reverb`. |
| Login bloqueado | Rate limit: espera un minuto. |
| API 401 | Token ausente/revocado: genera otro. |

---

## Paso 15 · Siguiente nivel

- Lee `docs/09-use-cases-and-environment.md` para ver qué pieza del framework usar en cada caso.
- Añade feature flags en `features/features.go`.
- Explora `laravel list` para los comandos del framework.
- Cuando el proyecto crezca, considera Redis (`CACHE_STORE=redis`, `QUEUE_CONNECTION=redis`) y tracing OTLP.
