# Lázaro

Un backup no vale hasta que se ha restaurado. Lázaro restaura tu volcado de PostgreSQL en un contenedor desechable, lanza tus comprobaciones y te dice si resucita.

> Proyecto experimental. No hace copias de seguridad, solo las verifica.

## Cómo funciona

1. Elige el backup más reciente y comprueba su antigüedad y formato.
2. Arranca un PostgreSQL temporal sin red.
3. Restaura el volcado y se detiene al primer error.
4. Ejecuta tus comprobaciones SQL.
5. Guarda el resultado y borra el contenedor.

Que un volcado se restaure sin errores no basta: puede traer las tablas medio vacías. Para eso están las comprobaciones.

## Requisitos

- Docker
- Go 1.27 o posterior (para compilarlo)

## Probar la demo

```sh
go build -o lazaro ./cmd/lazaro
./lazaro demo
cd lazaro-demo
../lazaro check backups/bueno.dump   # resucita
../lazaro check backups/roto.dump    # sigue muerto
../lazaro history
```

En Windows el binario es `lazaro.exe`.

## Comandos

| Comando | Qué hace |
|---|---|
| `init` | Crea un `lazaro.yaml` de ejemplo |
| `doctor` | Revisa Docker, la configuración y el backup |
| `check [archivo]` | Verifica el último backup o el indicado |
| `history` | Muestra las últimas verificaciones |
| `demo` | Genera backups de ejemplo, buenos y malos |
| `clean` | Borra contenedores temporales |

Opciones de `check`: `--json`, `--keep` (inspeccionar la base restaurada) y `--dry-run`.

Códigos de salida: `0` válido, `1` backup no válido, `2` error de uso o de entorno.

## Configuración

```yaml
source: ./backups/*.dump   # se verifica el archivo más reciente
image: postgres:17-alpine
max_age: 26h
timeout: 10m
roles: [app]               # roles que el volcado necesita
checks:
  - name: hay clientes
    query: SELECT count(*) FROM clientes
    min: 1                 # también max y equals
```

Admite volcados `pg_dump -Fc`, SQL plano y SQL comprimido con gzip. El formato se detecta por el contenido.

## Seguridad

El contenedor temporal arranca sin red y se borra al terminar, salvo con `--keep`. Aun así, restaurar un volcado ejecuta el SQL que contiene: usa solo backups propios.

## Desarrollo

```sh
go test ./...
```

El pipeline de GitHub Actions compila, pasa los tests y ejecuta la demo completa.

## Licencia

[MIT](LICENSE)
