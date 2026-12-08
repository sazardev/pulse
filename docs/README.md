# Documentación de Pulse

Pulse es una plataforma multi-equipo de gestión de incidentes con chat en tiempo real, construida con **Laravel for Go** (`go.laravel.com v0.2.0`, beta), Inertia + React + TypeScript + Tailwind y PostgreSQL. Se expone públicamente con **Cloudflare Tunnel**.

Esta carpeta explica el proyecto y el código **paso a paso**:

| Documento | Qué encontrarás |
|---|---|
| [01-architecture.md](01-architecture.md) | Stack, cómo arranca la app, ciclo de vida de un request y mapa de carpetas. |
| [02-data-model.md](02-data-model.md) | Todas las tablas, modelos, relaciones y políticas de autorización. |
| [03-backend.md](03-backend.md) | Cada dominio del backend (auth, equipos, incidentes, chat, notificaciones, API…) con sus archivos. |
| [04-frontend.md](04-frontend.md) | Inertia, layouts, componentes, tema claro/oscuro, props en vivo y mapa de páginas. |
| [05-walkthrough.md](05-walkthrough.md) | Recorrido guiado: arranque, login, crear un incidente y enviar un mensaje de chat, línea a línea. |
| [06-testing.md](06-testing.md) | Cómo están organizados los 84 tests, helpers y fakes, y cómo ejecutarlos. |
| [07-operations.md](07-operations.md) | Variables de entorno, comandos, tareas programadas, despliegue y troubleshooting. |
| [08-opinions-and-scenarios.md](08-opinions-and-scenarios.md) | Lo opinado del framework y nuestras decisiones, estructura de archivos, arquitectura, mejores usos, casos y escenarios (incluido dónde NO encaja). |
| [09-use-cases-and-environment.md](09-use-cases-and-environment.md) | Investigación: modelo de procesos, matriz de entornos, catálogo de casos de uso (SaaS, API, tiempo real, colas, integraciones, IA…), mapa subsistema→necesidad y receta de decisión. |
| [10-step-by-step-guide.md](10-step-by-step-guide.md) | Guía completa de principio a fin: requisitos, puesta en marcha, anatomía del esqueleto, receta para añadir una función, recorrido por cada área y despliegue. |

## Resumen rápido

- **Backend**: Go 1.27, un solo binario. Framework Laravel for Go (`net/http` puro por debajo).
- **Base de datos**: PostgreSQL. 21 migraciones.
- **Frontend**: React 19 + TypeScript + Tailwind 4 servido por Inertia 3, compilado con Vite Plus.
- **Tiempo real**: Reverb (servidor WebSocket escrito en Go) + Inertia live props.
- **Colas y workflows**: conductor `database`, workflows durables para escalado de SLA.
- **Despliegue**: Cloudflare Tunnel sin abrir puertos; servicios de usuario de systemd.

Empieza por `01-architecture.md` y sigue en orden.
