# 03 · Backend por dominio

Todo el código Go vive en paquetes bajo el módulo `app`. Los handlers son finos: **validar → autorizar → actuar → responder**.

## Autenticación y cuenta

| Ruta | Handler | Notas |
|---|---|---|
| `GET/POST /login` | `handlers/sessions` | Login con rate limit (5/min por email+IP) |
| `POST /logout` | `handlers/sessions` | Invalida sesión y cookies "remember" |
| `GET/POST /register` | `handlers/registrations` | Crea usuario, genera username único, envía verificación, va a `/onboarding` |
| `GET/POST /forgot-password` | `handlers/passwords` | Envía enlace de reset |
| `GET /reset-password/{token}` · `POST /reset-password` | `handlers/passwords` | Token de un solo uso, 60 min |
| `GET /email/verify` · `POST /email/verification-notification` · `GET /email/verify/{id}/{hash}` | `handlers/verification` | Aviso, reenvío y verificación firmada |
| `GET /auth/{provider}/redirect` · `/callback` | `handlers/sociallogin` | Google/GitHub/Microsoft; 404 si no hay credenciales |
| `GET/PUT /settings/profile` | `handlers/settings` | Perfil; cambiar email borra la verificación |
| `POST/DELETE /settings/avatar` | `handlers/settings` | Subida de foto (storage público) |
| `GET /settings/security` · `PUT /settings/password` · `DELETE /settings/sessions` · `DELETE /settings/account` | `handlers/settings` | Contraseña, revocar sesiones, borrar cuenta |
| `GET/POST/DELETE /settings/tokens` | `handlers/tokens` | Tokens de API (se muestran una sola vez) |

El guard de API vive en `handlers/apitokens/apitokens.go`: lee `Authorization: Bearer`, busca el **hash** SHA-256 en `api_tokens`, actualiza `last_used_at` y devuelve el usuario con `auth.Found`.

## Equipos

Paquete de contexto: `support/teams` (`Resolve` middleware + `FromContext` + `SwitchTo`).

| Ruta | Handler |
|---|---|
| `GET /teams`, `GET /teams/create`, `POST /teams`, `POST /teams/{team}/switch` | `handlers/teams`, `handlers/teamswitches` |
| `GET /team` · `PUT /team` · `DELETE /team` | `handlers/teams` (equipo actual) |
| `POST /team/invitations` · `DELETE /team/invitations/{invitation}` | `handlers/invitations` |
| `GET/POST/DELETE /invitations/{token}` | `handlers/invitations`, `handlers/invitationacceptances` |
| `PUT/DELETE /team/members/{member}` | `handlers/members` (rol y expulsión) |

Reglas de miembros: no se puede tocar al owner, un admin no puede expulsar a otro admin (solo el owner), y cada cambio pasa por política.

## Incidentes

| Ruta | Handler | Política |
|---|---|---|
| `GET /app` | `incidents.Index` | Miembro del equipo actual |
| `GET /incidents/create` · `POST /incidents` | `incidents.Create/Store` | Miembro |
| `GET /incidents/{incident}` | `incidents.Show` | `ViewIncident` |
| `GET /incidents/{incident}/edit` · `PUT` · `DELETE` | `incidents.Edit/Update/Destroy` | `UpdateIncident` / `DeleteIncident` |
| `POST /incidents/{incident}/status` | `incidentstatuses.Store` | `ViewIncident` + transición válida |
| `POST/DELETE /incidents/{incident}/assignments` | `incidentassignments` | `UpdateIncident` |
| `POST /incidents/{incident}/comments` | `comments.Store` | `ViewIncident` |
| `PUT /incidents/{incident}/postmortem` | `postmortems.Update` | `UpdateIncident` |
| `POST/DELETE /incidents/{incident}/duplicates` | `duplicates` | `UpdateIncident` |
| `POST /incidents/{incident}/tags` · `DELETE /incident-tags/{tag}` | `tags` | `ViewIncident` |
| `POST/DELETE /incidents/{incident}/watchers` | `watchers` | `ViewIncident` |
| `POST /incidents/{incident}/attachments` · `GET/DELETE /attachments/{attachment}` | `attachments` | `ViewIncident` (borrado por autor/admin) |

El `Index` combina tres piezas: **búsqueda full-text** (`search.Query` con filtros de equipo/estado/severidad) cuando hay término, query normal si no; **paginación** (`Paginate(r, r.Page(9))`); y **estadísticas cacheadas** 30 s calculadas con 5 queries concurrentes (`task.Run`).

El `Store` crea el incidente, calcula `sla_due_at` según severidad, registra una **actividad** y dispara el evento `IncidentOpened`.

## Chat

| Ruta | Handler |
|---|---|
| `GET /chat` | `conversations.Index` → redirige al chat general del equipo |
| `GET /chat/{conversation}` | `conversations.Show` (mensajes, miembros, lista de chats, no leídos) |
| `POST /chat` | `conversations.Store` (chat privado 1:1, transaccional) |
| `POST /chat/{conversation}/messages` | `messages.Store` (hilo opcional con `parent_id`) |
| `POST /chat/{conversation}/announcements` | `announcements.Store` (solo owner/admin) |
| `DELETE /messages/{message}` | `messages.Destroy` |
| `POST /messages/{message}/reactions` | `reactions.Store` (toggle) |

- El chat general se crea perezosamente con `actions.GeneralConversation`.
- `messages.Store` extrae menciones (`actions.ExtractMentions`) y notifica (`actions.NotifyMentions`), y dispara `ChatUpdated`.
- Las reacciones se validan contra `models.ReactionKeys` (`like`, `love`, `celebrate`, `laugh`, `eyes`).
- `conversations.Show` actualiza `last_read_at` y calcula no leídos por conversación.

## Notificaciones

`handlers/notifications` (lista, marcar todas, marcar una) sobre `user_notifications`. Se crean desde `actions.NotifyTeam` y `actions.NotifyMentions`, que además emiten `NotificationCreated` al canal privado del usuario para que la campana del layout se actualice en vivo.

### Vistas de tickets

| Ruta | Handler | Qué muestra |
|---|---|---|
| `GET /board` | `board.Index` | Kanban por estado con SLA marcado |
| `GET /backlog` | `backlog.Index` | No resueltos, ordenados por severidad y SLA |
| `GET /incidents/export` | `exports.Show` | CSV con los filtros del dashboard |
| `GET /activity` | `activity.Index` | Feed de movimientos del equipo (live) |
| `GET /status/{team}` | `statuspages.Show` | Página pública de estado por slug (sin login) |

Cada movimiento relevante (alta, estado, comentario, asignación, tag, watcher, adjunto, postmortem, duplicado) se guarda en `activities` y se broadcastea como `ActivityRecorded` por el canal privado `teams.{id}`.

## API

`routes/api.go` (todas con guard Bearer y throttle 60/min; `GET /api/version` es público):

| Ruta | Detalle |
|---|---|
| `GET /api/incidents` | Filtros `status`, `severity`; paginado; solo equipos del usuario |
| `POST /api/incidents` | Crea (equipo por `team_id` o el primero del usuario) |
| `GET /api/incidents/{incident}` | Detalle con reportero y asignado |
| `POST /api/incidents/{incident}/status` | Cambia de estado con transición validada |

## Eventos, jobs, workflows y mail

**Eventos** (`events/`):

| Evento | Canal de broadcast |
|---|---|
| `IncidentOpened` | — (dispara listeners) |
| `IncidentUpdated` | Privado `incidents.{id}` |
| `ChatUpdated` | Privado `conversations.{id}` |
| `NotificationCreated` | Privado `users.{id}` |

Los canales se autorizan en `routes/channels.go`.

**Listeners** (`listeners/incidents.go`, registrados en `listeners.All`): al abrirse un incidente encolan `NotifyOnCall`, `NotifyWebhook`, `NotifySlack` y arrancan el workflow `Escalation`.

**Jobs** (`jobs/`, registrados en `jobs.All`):

| Job | Qué hace |
|---|---|
| `NotifyOnCall` | Envía la notificación mail al owner del equipo y SMS al on-call si hay teléfono |
| `NotifyWebhook` | POST JSON al webhook de alertas (HTTP client) |
| `NotifySlack` | Mensaje Block Kit al webhook de Slack |
| `EscalateIncident` | Sube la severidad y broadcastea `IncidentUpdated` si no fue acusado/resuelto |

**Workflow** `workflows.Escalation`: duerme el periodo de gracia, relee el incidente y escala si sigue abierto (pasos durables, idempotentes).

**Mailables** (`mails/`): `IncidentOpened` y `TeamInvitation`, con vistas HTML en `resources/views/mails/` sobre `mail::layout`.

## Búsqueda, feature flags y schedulers

- **Búsqueda**: tags `search` en `models/incident.go` (`title` texto con peso, `description` full-text, `status`/`severity`/`team_id`/`category` filtrables, `created_at` ordenable) y `Searchable: []any{models.Incident{}}` en bootstrap.
- **Feature flags**: `features/features.go` define `ai_triage`; se evalúa con `feature.For(user).Active(r, features.AITriage)` y activa la sugerencia de severidad en el formulario.
- **Schedule** (`commands/schedule.go`): `check-slas` cada 5 minutos (escala incidentes vencidos una sola vez usando `escalated_at`) y `prune-notifications` diario.
- **Comandos propios** (`commands/`): `inspire` y `token:issue EMAIL` (emite un token de API e imprime el valor en claro una vez).
