# Lázaro

[![CI](https://github.com/Josu04/Lazaro/actions/workflows/ci.yml/badge.svg)](https://github.com/Josu04/Lazaro/actions/workflows/ci.yml)
[![Licencia: MIT](https://img.shields.io/badge/licencia-MIT-blue.svg)](LICENSE)

**Un backup no vale hasta que se ha restaurado.** Lázaro restaura tu volcado de PostgreSQL en un contenedor desechable, lanza tus comprobaciones y te dice si resucita.

> Proyecto experimental. No hace copias de seguridad, solo las verifica.

```text
✝ Lázaro  vacio.dump · 3.0 KiB
  ✔ Formato del archivo  custom
  ✔ Arrancar PostgreSQL temporal  postgres:17-alpine  1.4s
  ✔ Restaurar  0.1s
  ✘ hay al menos 500 clientes
      dio 20, el mínimo es 500

SIGUE MUERTO: el backup no ha superado la verificación  (1.7s)
```

Ese volcado se restaura sin un solo error y aun así no sirve: le faltan datos.

## Cómo funciona

```mermaid
flowchart LR
    A[Backup más reciente] --> B[Antigüedad y formato]
    B --> C[PostgreSQL temporal sin red]
    C --> D[Restaurar]
    D --> E[Comprobaciones SQL]
    E --> F[Historial y código de salida]
```

El contenedor se borra al terminar, también si cancelas con Ctrl+C.

## Instalación

Necesitas [Docker](https://docs.docker.com/get-docker/) en marcha.

```sh
go install github.com/Josu04/Lazaro/cmd/lazaro@latest
```

O desde el código, con Go 1.27 o posterior:

```sh
git clone https://github.com/Josu04/Lazaro.git
cd Lazaro
go build -o lazaro ./cmd/lazaro    # en Windows: -o lazaro.exe
```

## Probar la demo

Desde la carpeta del código:

```sh
./lazaro demo
cd lazaro-demo
../lazaro check backups/bueno.dump   # resucita
../lazaro check backups/roto.dump    # archivo cortado a la mitad
../lazaro check backups/vacio.dump   # restaura, pero faltan datos
../lazaro history
```

## Usarlo con tus backups

```sh
lazaro init      # crea lazaro.yaml
lazaro doctor    # revisa que todo esté listo
lazaro check     # verifica el backup más reciente
```

## Comandos

| Comando | Qué hace |
|---|---|
| `init` | Crea un `lazaro.yaml` de ejemplo |
| `doctor` | Revisa Docker, la configuración y el backup |
| `check [archivo]` | Verifica el último backup o el indicado |
| `history` | Muestra las últimas verificaciones (`-n` para elegir cuántas) |
| `demo [carpeta]` | Genera backups de ejemplo, buenos y malos |
| `clean` | Borra contenedores temporales |
| `completion` | Autocompletado para tu terminal |

Opciones de `check`: `--json`, `--keep` (inspeccionar la base restaurada) y `--dry-run`. La opción `-c` elige otro archivo de configuración.

## Configuración

```yaml
source: ./backups/*.dump   # se verifica el archivo más reciente
image: postgres:17-alpine  # usa la versión de tu servidor
max_age: 26h               # falla si el backup es más antiguo
timeout: 10m
roles: [app]               # roles que el volcado necesita
checks:
  - name: hay clientes
    query: SELECT count(*) FROM clientes
    min: 1                 # también max y equals
```

Cada consulta debe devolver un solo número. Admite volcados `pg_dump -Fc`, SQL plano y SQL comprimido con gzip; el formato se detecta por el contenido.

## Automatizarlo

| Código de salida | Significado |
|---|---|
| `0` | El backup es válido |
| `1` | El backup no ha superado la verificación |
| `2` | Error de uso o de entorno |

```sh
# cron: cada día a las 6:00
0 6 * * * cd /srv/backups && lazaro check --json >> lazaro.log 2>&1
```

## Seguridad

El contenedor temporal arranca sin red. Aun así, restaurar un volcado ejecuta el SQL que contiene: usa solo backups propios. Consulta [SECURITY.md](SECURITY.md).

## Hoja de ruta

- [ ] Leer backups desde S3 o MinIO
- [ ] Métricas para Prometheus
- [ ] Avisos por webhook
- [ ] MySQL y MariaDB
- [ ] CronJob de Kubernetes con Helm

## Contribuir

Se agradecen ideas, errores y mejoras: mira [CONTRIBUTING.md](CONTRIBUTING.md).

## Licencia

[MIT](LICENSE) © Josu04
