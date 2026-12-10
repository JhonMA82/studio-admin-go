# Studio Admin Laravel Go + Theme Engine

Scaffold oficial limpio (laravel new --go) + overlay del frontend Studio previo auditado (0 imports de Next/TanStack) + glue minimo de host en resources/js/admin/.

## Theme Engine (Etapa 2)

Motor portable @studio/theme-engine 0.1.0 copiado verbatim en la ruta de engine de esta app (ver manifiesto SHA256 en el repo central studio-design-system: docs/stage-02-engine-manifest.json). Identico en los 4 stacks: contratos de preferencias (7 claves upstream), presets, resolver, runtime, persistencia y bootstrap.
Los ficheros de preferencias/stores/theme-boot de esta app son shims finos sobre el engine; las pantallas y componentes no fueron reescritos.

## Ejecutar (desarrollo local)

La base local usa SQLite por .env no versionado (DATABASE_URL=sqlite:storage/studio.sqlite; el .env.example oficial usa Postgres).

npm install
gofmt -w bootstrap routes (solo si editas Go)
./binario migrate   # tras go build -o studio-admin-go-bin .
npm run build       # frontend (vite-plus)
./studio-admin-go-bin

Rutas Inertia: / -> /dashboard/default, /dashboard/{default,crm,finance,users,profile}, /auth/v1/login. Sin auth real en Etapa 2 (share user=null, abilities={}).
