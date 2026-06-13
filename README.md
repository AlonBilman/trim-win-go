# trim-win-go

Windows cleanup tooling with a conservative Go CLI and task catalog.

The repository contains the legacy PowerShell scripts plus a new Go CLI in `cmd/trimwin`. The task manifest in `internal/tasks` describes cleanup tasks, risk labels, safety gates, command metadata, and rollback notes.

## Usage

```powershell
go build -o .\bin\trimwin.exe .\cmd\trimwin
.\bin\trimwin.exe

go run .\cmd\trimwin scan
go run .\cmd\trimwin tasks
go run .\cmd\trimwin explain storage.component-cleanup
go run .\cmd\trimwin plan --max-risk medium
go run .\cmd\trimwin run --task storage.component-cleanup --risk low --apply
```

Default mode is dry-run. Operations execute only when `--apply` is passed and the current engine can represent the task safely. Catalog-only tasks are blocked as unsupported until their runtime gates are implemented.

## Safety Model

Current runnable defaults are limited to diagnostics/status tasks and supported DISM component cleanup without `/ResetBase`. Temp cleanup, selected startup/app cleanup, power changes, restore-point deletion, user-data cleanup, and other placeholder tasks remain cataloged but non-executable until the relevant path, selection, confirmation, typed-confirmation, warning, or restore-point gates exist.

Never-automated operations include disabling Defender, Windows Update, firewall, pagefile, UAC, Secure Boot/TPM, direct WinSxS deletion, registry cleaners, and bulk service disabling.

See `docs/safety-policy.md` for the full policy.

## Tests

Run all tests:

```powershell
$env:GOTELEMETRY = 'off'
$env:GOCACHE = "$PWD\.cache\go-build"
go test ./...
```
