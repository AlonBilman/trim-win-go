# Windows Cleanup Safety Policy

This project uses an explicit task catalog instead of a one-click debloat script. Each task must declare its risk, gates, commands, and rollback notes.

Catalog gates are policy metadata until the CLI and executor implement them. A task that depends on an unimplemented runtime gate must remain non-default and catalog-only. Catalog-only tasks use unsupported/manual actions so `plan --apply` and `run --apply` block them instead of executing placeholder commands.

## Risk Classes

- `diagnostic`: read-only checks that collect status or recommendations.
- `low`: supported cleanup actions with limited blast radius, such as supported Windows maintenance tools or cleanup through verified safe paths.
- `moderate`: reversible but user-visible changes, such as selected app uninstall or selected power mode changes.
- `high`: destructive or harder-to-undo changes. These are advanced opt-in only.
- `forbidden`: operations that must not be automated by this project.

## Gates

- `windows_only`: task is only meaningful on Windows.
- `admin`: task requires elevation.
- `explicit_opt_in`: user must choose the task outside default cleanup.
- `confirmation`: user must confirm the exact selected operation.
- `typed_confirmation`: user must type a destructive confirmation token before an irreversible operation.
- `restore_point_recommended`: UI should offer or recommend a restore point first.
- `warn_power_change`: UI must warn about heat, fan, battery, and performance tradeoffs.
- `supported_path_only`: executor must resolve paths and reject protected roots before deleting children.

## Current Runnable Defaults

Current default plans may include only tasks that are both safe by policy and represented by the current executor without placeholder actions:

- Diagnostics and status collection.
- `Dism.exe /Online /Cleanup-Image /StartComponentCleanup` without `/ResetBase`.
- Game Mode status checks.

The following safe-by-policy tasks are cataloged but not currently executable because required runtime gates are not implemented yet:

- Temporary file cleanup through Windows-supported paths such as `%TEMP%`, `%TMP%`, `%LOCALAPPDATA%\Temp`, `%WINDIR%\Temp`, and supported cache directories. This requires implemented path resolution and protected-root rejection.
- Selected startup entry cleanup where the user sees each entry before removal. This requires implemented item selection and confirmation.
- Selected current-user app cleanup when the user confirms the specific app. This requires implemented item selection and confirmation.

Microsoft Defender quick scan is a supported action, but it is not default-enabled. It requires explicit task selection and the current advanced/protected override used by the CLI.

Power mode changes are not default-enabled or executable yet. They may be offered only after explicit opt-in, confirmation, and a warning about battery, thermals, fan noise, and possible instability on marginal hardware are implemented.

## Advanced Opt-In Only

The following task families must remain disabled by default:

- App provisioning removal.
- Service startup changes.
- Hardware Accelerated GPU Scheduling and privacy registry changes.
- Restore point or shadow copy deletion.
- User data cleanup such as Downloads, browser profile data, documents, pictures, or desktop files.

Until the required runtime gates exist, these tasks must also remain catalog-only and blocked by unsupported/manual actions even when explicitly selected.

## Never Automate

Do not add automated tasks that disable or remove:

- Microsoft Defender protections.
- Windows Update.
- Windows Firewall.
- Pagefile or memory management safeguards.
- UAC.
- Secure Boot or TPM.
- WinSxS contents by direct deletion.
- Registry cleaners.
- Bulk service disabling or one-click service presets.

The catalog validator rejects known dangerous command terms and rejects default tasks with unsupported actions. Review is still required for every new task.

## Executor Requirements

Executors must treat the manifest as policy metadata, not permission to skip safety checks. Before making a catalog-only task executable, an executor should:

1. Verify OS and elevation gates.
2. Resolve every filesystem path and reject protected roots.
3. Show exact selections for app, startup, service, registry, and user-data changes.
4. Capture rollback state where applicable.
5. Log command, result, and skipped paths without logging private file contents.

Destructive restore-point or shadow-copy deletion must remain non-executable until typed confirmation is implemented. The catalog may document the intended `vssadmin.exe Delete Shadows /For=%SystemDrive% /All` operation, but it must be represented as manual/unsupported.
