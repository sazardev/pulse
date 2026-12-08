# 02 · Modelo de datos

Los modelos son structs Go normales (sin tipo base), con tags `json` y `db`, en `models/`. Las relaciones se declaran con el tag `model:"..."` y **nunca** se cargan de forma perezosa: hay que pedirlas con `.With("relación")`.

## Tablas

### Usuarios

**`users`** (`models/user.go`)

| Columna | Notas |
|---|---|
| `id`, `name`, `email` (único), `password`, `remember_token`, timestamps | Base del scaffold |
| `email_verified_at` | Verificación de email |
| `username` (único, nullable) | Handle para @menciones |
| `avatar_path` (nullable) | Ruta en el disco `public` |
| `onboarded_at` (nullable) | Marca de onboarding completado |
| `provider`, `provider_id` | Login social (Google/GitHub/Microsoft) |
| `notify_mentions`, `notify_assigned`, `notify_comments` | Preferencias de email (por defecto activas) |

Helpers: `CurrentUser(ctx)`, `MailAddress()`, `FeatureScope()`, `Handle()` (username o `userN`), `Initials()`, `IsOnboarded()`.

### Equipos

**`teams`**

| Columna | Notas |
|---|---|
| `owner_id` | FK → `users` |
| `name` | |
| `slug` (único) | Generado del nombre con `str.Slug`, desambiguado con sufijos |

**`team_members`**

| Columna | Notas |
|---|---|
| `team_id`, `user_id` | FKs; único `(team_id, user_id)` |
| `role` | `owner` / `admin` / `member` |

Relaciones (`models/team.go`): `Team.Owner` (belongs_to `owner_id`), `Team.Members` (has_many), `TeamMember.Team`, `TeamMember.User`.

Helpers de autorización: `MemberRole`, `IsTeamMember`, `TeamIDsFor` y las políticas `ViewTeam`, `UpdateTeam`, `DeleteTeam`, `ManageTeamMembers`, `AssignTeamRoles`.

### Invitaciones

**`invitations`**: `team_id`, `invited_by` (FK users), `email`, `role`, `token` (único, secreto), `expires_at` (7 días), timestamps. `Invitation.Team` es belongs_to; el token nunca se expone en JSON (`json:"-"`).

Flujo: `POST /team/invitations` → email con enlace `…/invitations/{token}` → aceptar (`POST`) o declinar (`DELETE`). Solo puede aceptar el usuario cuyo email coincide.

### Incidentes

**`incidents`**

| Columna | Notas |
|---|---|
| `team_id`, `user_id` | FKs (reportero) |
| `assignee_id` | FK nullable a users |
| `title`, `description`, `category` | Categorías: `general`, `outage`, `security`, `performance`, `billing`, `data` |
| `severity` | `low`, `medium`, `high`, `critical` |
| `status` | `open`, `acknowledged`, `investigating`, `resolved`, `closed` |
| `acknowledged_at`, `resolved_at`, `closed_at`, `sla_due_at`, `escalated_at` | Marcas de tiempo del ciclo de vida |
| `postmortem` | Análisis posterior (nullable) |
| `duplicate_of_id` | Incidente original si es duplicado (self-relation `DuplicateOf`) |

Índices `(team_id, status)`, `(status, severity)`, `created_at` y **full-text sobre `description`** (búsqueda). `Incident.Number()` devuelve `INC-0004`; `CanTransition(from, to)` valida el ciclo de vida.

**`comments`**: comentarios de un incidente (`incident_id`, `user_id`, `body`).

**`activities`**: auditoría de movimientos (`action`, `description`, `user_id`, `team_id` para el feed global por equipo).

### Colaboración de tickets

**`incident_tags`**: etiquetas libres por incidente (`tag`), únicas por incidente.

**`incident_watchers`**: quién sigue un incidente; recibe email de comentarios si lo permite.

**`attachments`**: archivos del incidente (`name`, `path` en el disco público, `mime`, `size`), con descarga autorizada.

### Chat

**`conversations`**: `team_id`, `created_by`, `name` (nullable), `type` (`general` único por equipo, `private`).

**`conversation_members`**: `conversation_id`, `user_id`, `last_read_at`; único `(conversation_id, user_id)`.

**`messages`**: `conversation_id`, `user_id`, `parent_id` (self-FK para hilos), `kind` (`message` / `announcement`), `body`.

**`message_reactions`**: `message_id`, `user_id`, `emoji` (clave: `like`, `love`, `celebrate`, `laugh`, `eyes`); único por usuario/mensaje/reacción.

Relaciones: `Message.User`, `Message.Parent`, `Message.Reactions`, `Message.Conversation`, `Conversation.Members/Messages/Creator/Team`, `ConversationMember.User/Conversation`, `MessageReaction.User`.

### Notificaciones y API

**`user_notifications`**: `user_id`, `type` (`comment`, `assignment`, `mention`, `announcement`), `message`, `url`, `read_at`.

**`api_tokens`**: `user_id`, `name`, `token` (SHA-256 hex, nunca el valor en claro), `last_used_at`.

### Tablas del framework

`password_reset_tokens`-equivalente viven en cache; además `sessions`, `cache`, `cache_locks`, `jobs`, `job_batches`, `failed_jobs`, las 5 tablas de workflows y la tabla de feature flags (`feature.CreateTable`).

## Políticas (autorización)

Las políticas son funciones que devuelven `auth.Ability[User]` y viven junto al modelo:

| Política | Regla |
|---|---|
| `ViewTeam` | Miembro del equipo, si no `DenyAsNotFound` (404) |
| `UpdateTeam` | owner o admin |
| `DeleteTeam` | owner |
| `ManageTeamMembers` | owner o admin |
| `AssignTeamRoles` | owner |
| `ViewIncident` | Miembro del equipo del incidente, si no 404 |
| `UpdateIncident` / `DeleteIncident` | Reportero, owner o admin |
| `ViewConversation` / `PostInConversation` | Chat general: miembro del equipo. Privado: miembro de la conversación. Si no, 404 |
| `DeleteMessage` | Autor del mensaje, o owner/admin del equipo |

Se aplican en el handler con `auth.Authorize(r, models.Xxx(&modelo))`. Las comprobaciones de propiedad que no son políticas puras (tokens de API, notificaciones) se validan en el handler devolviendo 404.

## Migraciones

21 migraciones en `database/migrations/`, registradas en `migrations.All`. Son **forward-only** (sin rollback). Las tablas de equipos deben ir antes que incidentes porque estos tienen FK a `teams` (el orden real lo decide el nombre de la migración). En desarrollo, `laravel migrate:fresh --seed` reconstruye todo.

## Seeders

`database/seeders/seeders.go` crea el equipo **Acme** con 3 usuarios (owner/admin/member) y 3 incidentes de ejemplo. Todos con contraseña `password`.
