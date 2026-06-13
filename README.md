# trim-win-go

Windows cleanup tooling with a conservative Go CLI and task catalog.

The repository contains the legacy PowerShell scripts plus a new Go CLI in `cmd/trimwin`. The task manifest in `internal/tasks` describes cleanup tasks, risk labels, safety gates, command metadata, and rollback notes.

## Usage

```powershell
go run .\cmd\trimwin scan
go run .\cmd\trimwin plan --risk medium
go run .\cmd\trimwin run --task storage.component-cleanup --risk low --apply
```

Default mode is dry-run. Operations execute only when `--apply` is passed and all safety gates allow them.

## Safety Model

Defaults are limited to diagnostics and low-risk Windows-supported cleanup. Advanced actions require explicit opt-in and confirmation.

Never-automated operations include disabling Defender, Windows Update, firewall, pagefile, UAC, Secure Boot/TPM, direct WinSxS deletion, registry cleaners, and bulk service disabling.

See `docs/safety-policy.md` for the full policy.

## Tests

Run all tests:

```powershell
$env:GOTELEMETRY = 'off'
go test ./...
```
