# Pulse

[![Laravel for Go](https://img.shields.io/badge/Laravel-for%20Go-FF2D20?logo=laravel&logoColor=white)](https://laravel.com/go)
[![Cloudflare](https://img.shields.io/badge/Cloudflare-Tunnel%20%26%20DNS-F38020?logo=cloudflare&logoColor=white)](https://cloudflare.com)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Inertia.js](https://img.shields.io/badge/Inertia.js-3-9553E9?logo=inertia&logoColor=white)](https://inertiajs.com)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)](https://react.dev)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.9-3178C6?logo=typescript&logoColor=white)](https://typescriptlang.org)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind-4-06B6D4?logo=tailwindcss&logoColor=white)](https://tailwindcss.com)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-17-4169E1?logo=postgresql&logoColor=white)](https://postgresql.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE.md)
[![tests](https://github.com/sazardev/pulse/actions/workflows/tests.yml/badge.svg)](https://github.com/sazardev/pulse/actions/workflows/tests.yml)
[![lint & security](https://github.com/sazardev/pulse/actions/workflows/lint.yml/badge.svg)](https://github.com/sazardev/pulse/actions/workflows/lint.yml)
[![GitHub last commit](https://img.shields.io/github/last-commit/sazardev/pulse?logo=github&label=last%20commit)](https://github.com/sazardev/pulse)
[![GitHub stars](https://img.shields.io/github/stars/sazardev/pulse?logo=github)](https://github.com/sazardev/pulse)
[![GitHub issues](https://img.shields.io/github/issues/sazardev/pulse)](https://github.com/sazardev/pulse)

Plataforma multi-equipo de gestión de incidentes en tiempo real construida con **Laravel Go** (beta, `go.laravel.com v0.2.0`) + Inertia + React + TypeScript + Tailwind, expuesta al mundo con **Cloudflare Tunnel**.

Público: https://pulse-ui.sazardev.stream

## Qué incluye

**Producto**
- Landing pública, onboarding en 3 pasos, tema claro/oscuro y UI responsive.
- Equipos multi-tenant con roles `owner` / `admin` / `member`, cambio de equipo e invitaciones por email.
- Incidentes tipo ticket (`INC-0004`) con categoría, severidad, SLA, asignación, ciclo de vida validado (`open → acknowledged → investigating → resolved → closed`, reapertura), timeline de comentarios y actividad.
- Perfil con foto (subida a storage), username para @menciones, cambio de contraseña, cierre de sesiones y borrado de cuenta.
- Notificaciones internas (comentarios, asignaciones, menciones) y escalado durable con workflows.

**Colaboración en tiempo real**
- Chat de equipo (canal general) y chats privados 1:1, con hilos de respuesta.
- Reacciones con emoji (toggle), menciones `@username`, avisos anunciados por admins/owners.
- Notificaciones internas en tiempo real (campana viva vía WebSockets) y eventos broadcast privados por conversación y por usuario.

**Seguridad**
- Sesiones con rate limiting en login y registro, verificación de email firmada, reset de contraseña de un solo uso.
- API Bearer con tokens hasheados (SHA-256), revocables y con último uso.
- Aislamiento entre equipos (404 en lugar de 403), políticas por modelo, canales de broadcast privados, CSRF vía Inertia.

## Stack de Laravel Go ejercitado

Routing web/API, middleware propio, contexto de request, auth por sesión + guard Bearer,
autorización por políticas, validación tipada, modelos y relaciones, migraciones, factories y
seeders, eventos/listeners, jobs en cola, mailables, notificaciones (mail + SMS),
workflows durables, broadcasting (Reverb en Go + Inertia live props), feature flags,
OpenTelemetry, rate limiting, URLs firmadas, subida de archivos y storage,
búsqueda full-text (`search`), caché, HTTP client saliente (webhooks),
tareas programadas, y la API de tests (`tests.New`).

## Operación

- `check-slas` corre cada 5 minutos: escala incidentes vencidos de SLA (una sola vez, vía `escalated_at`).
- `prune-notifications` diario: borra notificaciones leídas de más de 30 días.
- Webhook saliente opcional para alertas (`ALERT_WEBHOOK_URL`) y SMS al on-call (`ON_CALL_PHONE`, sender `log` en dev).

## Documentación

Guía completa del proyecto y del código en [`docs/`](docs/README.md): arquitectura, modelo de datos, backend por dominio, frontend, recorrido paso a paso del código, testing y operación.

## Cómo correrlo

```bash
laravel migrate --seed --force   # test@example.com / password (+ ana@ y luis@)
laravel dev                     # servidor + queue worker + Vite
laravel reverb:start             # WebSockets en otra terminal
```

## Tests

```bash
go test ./...                   # 65 tests de comportamiento
npm run types:check             # TypeScript
npm run check                   # lint/format del frontend
go vet ./... && gofmt -l .
```

## Despliegue

- Servicios de usuario: `pulse-app.service` (app + queue + Reverb) y `pulse-tunnel.service`.
- `https://pulse-ui.sazardev.stream` → `127.0.0.1:8000`, `wss://pulse-socket.sazardev.stream` → `127.0.0.1:8080`.
- Config de referencia en `deploy/cloudflare/`.

## Nota

Laravel Go está en beta pre-1.0: las APIs pueden cambiar entre releases. Versión fijada: `go.laravel.com v0.2.0`.

---

<p align="center">
  <a href="https://laravel.com/go"><img src="https://img.shields.io/badge/Built%20with-Laravel-FF2D20?style=for-the-badge&logo=laravel&logoColor=white" alt="Built with Laravel"></a>
  <a href="https://cloudflare.com"><img src="https://img.shields.io/badge/Served%20through-Cloudflare-F38020?style=for-the-badge&logo=cloudflare&logoColor=white" alt="Served through Cloudflare"></a>
</p>
