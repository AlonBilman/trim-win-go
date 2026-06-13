# Context

This repo started from the legacy Desktop scripts in `legacy/`: `Trim-Windows-RAM.ps1` and its batch launcher.

We used two research agents to review current Windows 11 gaming cleanup guidance from Reddit, Windows forums, Microsoft docs, and tech-support sources. Both reached the same conclusion: keep defaults conservative, prefer Microsoft-supported maintenance paths, and do not automate folklore tweaks such as disabling Defender, Windows Update, firewall, pagefile, Prefetch, UAC, Secure Boot/TPM, or registry-cleaner packs.

Two developer agents then built the Go CLI in separate areas:

- Developer A built the CLI, planner, execution model, dry-run default, risk gates, admin detection, and tests.
- Developer B built the task catalog, safety policy docs, manifest validation, and catalog tests.

QA found unsafe gaps in the first integration: high-risk tasks could become runnable too broadly, unknown task IDs could pass under `--apply`, and docs overstated implemented gates. The developers fixed those issues by blocking unimplemented confirmation/restore gates, making catalog-only actions unsupported, filtering default tasks to implemented safe operations, and refusing invalid apply plans.

A second QA pass found no blocking issues. Business review judged the tool safe enough for private technical testers, but not ready for public release because real diagnostics, safe temp cleanup, startup/app selection, release signing, and clearer value still need work. UX review pushed the CLI toward clearer task discovery, safer language, and more transparent output.

Current state: TrimWin is a conservative Windows cleanup planner/prototype. Runnable defaults are intentionally narrow; many cleanup ideas are cataloged for transparency but blocked until their executor and confirmation gates are implemented.
