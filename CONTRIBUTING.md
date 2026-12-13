# Contribuir

1. Para cambios grandes, abre antes una incidencia y lo comentamos.
2. Haz un fork y crea una rama.
3. Antes de enviar el pull request:

```sh
gofmt -l .      # no debe listar nada
go vet ./...
go test ./...
```

Los tests no necesitan Docker. La demo completa se ejecuta en GitHub Actions.

## Estructura

| Carpeta | Contenido |
|---|---|
| `cmd/lazaro` | Punto de entrada |
| `internal/cli` | Comandos |
| `internal/config` | Lectura de `lazaro.yaml` |
| `internal/verify` | Restauración y comprobaciones |
| `internal/docker` | Llamadas a Docker |
| `internal/history` | Historial |
| `internal/ui` | Salida en la terminal |
