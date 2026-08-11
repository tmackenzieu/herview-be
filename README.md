# herview-be

Backend en Go para **La Otra Mirada** (herview.cl). MVP para Sprint 1 y 2 del backlog:
health check, base de rutas API y endpoint de formulario de contacto / "Agendar sesión".

## Stack

- Go 1.22
- [chi](https://github.com/go-chi/chi) — router
- [pgx](https://github.com/jackc/pgx) — driver Postgres
- Postgres (pensado para Supabase o Neon en producción)

## Estructura

```
herview-be/
├── cmd/api/main.go          # entrypoint: wiring de router, middleware, handlers
├── internal/
│   ├── config/               # carga de variables de entorno
│   ├── db/                   # conexión a Postgres
│   ├── handlers/              # HTTP handlers (health, contact)
│   ├── middleware/            # logger, etc.
│   └── models/                 # structs de dominio
├── migrations/                # SQL migrations
├── .env.example
└── Makefile
```

## Setup local

1. Instala Go 1.22+: https://go.dev/dl/
2. Clona/copia este repo y entra a la carpeta:
   ```bash
   cd herview-be
   cp .env.example .env
   ```
3. Instala dependencias:
   ```bash
   make tidy
   ```
4. (Opcional) Si ya tienes una base Postgres (Supabase/Neon), completa `DATABASE_URL` en `.env`
   y corre la migración inicial:
   ```bash
   make migrate-up
   ```
   Sin `DATABASE_URL`, el servidor igual levanta: el endpoint de contacto solo
   loguea el mensaje en consola en vez de guardarlo, útil para probar el frontend
   antes de tener la DB lista.
5. Levanta el servidor:
   ```bash
   make run
   ```
   Por defecto queda en `http://localhost:8080`.

## Endpoints

| Método | Ruta            | Descripción                        |
|--------|-----------------|-------------------------------------|
| GET    | `/health`       | Health check                        |
| POST   | `/api/contact`  | Recibe el formulario de contacto    |

Ejemplo de body para `POST /api/contact`:

```json
{
  "name": "María Pérez",
  "email": "maria@example.com",
  "phone": "+56912345678",
  "message": "Quiero agendar una sesión 1:1"
}
```

## Deploy sugerido

- **Hosting**: Railway o Fly.io (soportan Go nativo con Dockerfile o buildpacks)
- **DB**: Supabase o Neon (Postgres managed, tier gratis)
- Configura `DATABASE_URL` y `FRONTEND_ORIGIN` como variables de entorno en el hosting.

## Próximos pasos (siguiente sprint)

- [ ] Agregar autenticación (JWT o proveedor externo) para dashboard de sesiones
- [ ] Endpoint de agendamiento de sesiones 1:1
- [ ] Integración con pasarela de pago
- [ ] Tests unitarios para handlers
