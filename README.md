# trim-win-go

Windows cleanup tooling with a conservative task catalog.

The current branch contains the legacy PowerShell scripts plus a new Go task manifest in `internal/tasks`. The manifest describes cleanup tasks, risk labels, safety gates, command metadata, and rollback notes. It does not execute changes by itself.

## Safety Model

Defaults are limited to diagnostics and low-risk Windows-supported cleanup. Advanced actions require explicit opt-in and confirmation.

Never-automated operations include disabling Defender, Windows Update, firewall, pagefile, UAC, Secure Boot/TPM, direct WinSxS deletion, registry cleaners, and bulk service disabling.

See `docs/safety-policy.md` for the full policy.

## Tests

This repository does not yet have a root Go module. Run the task catalog tests in GOPATH mode:

```powershell
$env:GO111MODULE = 'off'
go test ./internal/tasks
```

