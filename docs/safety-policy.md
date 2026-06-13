# Windows Cleanup Safety Policy

This project uses an explicit task catalog instead of a one-click debloat script. Each task must declare its risk, gates, commands, and rollback notes before an executor can run it.

## Risk Classes

- `diagnostic`: read-only checks that collect status or recommendations.
- `low`: supported cleanup actions with limited blast radius, such as deleting children from temp/cache folders or running supported Windows maintenance tools.
- `moderate`: reversible but user-visible changes, such as selected app uninstall or selected power mode changes.
- `high`: destructive or harder-to-undo changes. These are advanced opt-in only.
- `forbidden`: operations that must not be automated by this project.

## Gates

- `windows_only`: task is only meaningful on Windows.
- `admin`: task requires elevation.
- `explicit_opt_in`: user must choose the task outside default cleanup.
- `confirmation`: user must confirm the exact selected operation.
- `restore_point_recommended`: UI should offer or recommend a restore point first.
- `warn_power_change`: UI must warn about heat, fan, battery, and performance tradeoffs.
- `supported_path_only`: executor must resolve paths and reject protected roots before deleting children.

## Default-Allow Tasks

Safe defaults may include:

- Diagnostics and status collection.
- Temporary file cleanup through Windows-supported paths such as `%TEMP%`, `%TMP%`, `%LOCALAPPDATA%\Temp`, `%WINDIR%\Temp`, and supported cache directories.
- `Dism.exe /Online /Cleanup-Image /StartComponentCleanup` without `/ResetBase`.
- Selected startup entry cleanup where the user sees each entry before removal.
- Selected current-user app cleanup when the user confirms the specific app.
- Game Mode status checks.
- Microsoft Defender quick scan as a supported security action.

Power mode changes are not default-enabled. They may be offered only with explicit opt-in, confirmation, and a warning about battery, thermals, fan noise, and possible instability on marginal hardware.

## Advanced Opt-In Only

The following task families must remain disabled by default:

- App provisioning removal.
- Service startup changes.
- Hardware Accelerated GPU Scheduling and privacy registry changes.
- Restore point or shadow copy deletion.
- User data cleanup such as Downloads, browser profile data, documents, pictures, or desktop files.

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

The catalog validator rejects known dangerous command terms, but review is still required for every new task.

## Executor Requirements

Executors must treat the manifest as policy metadata, not permission to skip safety checks. Before running a task, an executor should:

1. Verify OS and elevation gates.
2. Resolve every filesystem path and reject protected roots.
3. Show exact selections for app, startup, service, registry, and user-data changes.
4. Capture rollback state where applicable.
5. Log command, result, and skipped paths without logging private file contents.

