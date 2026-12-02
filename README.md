# Ultimatecord Installer

Installs and updates [Ultimatecord](https://github.com/scoobs49783/Ultimatecord), a Discord client mod based on Vencord.

Fork of the [Vencord Installer](https://github.com/Vencord/Installer) (c) Vendicated and Vencord contributors, GPL-3.0.
Not affiliated with Vencord or Discord.

## What it does

1. Finds your Discord install (Stable, PTB, Canary).
2. Downloads Ultimatecord's latest build (`patcher.js`, `preload.js`, `renderer.js`, `renderer.css`) from the
   latest GitHub release of `scoobs49783/Ultimatecord` into `%AppData%\Ultimatecord\dist`.
3. Patches Discord's `resources\app.asar` so Discord loads that build. Uninstall reverses this.
   Use **Repair** after Discord updates itself.

## Windows only

This fork is trimmed to Windows. The Linux and macOS code is still present but not built or released.

## Building

Releases are built by GitHub Actions (`.github/workflows/release.yml`).
Push a tag to publish: `git tag v1.0.0` then `git push origin v1.0.0`.
It produces `UltimatecordInstaller.exe` (GUI) and `UltimatecordInstallerCli.exe`.

Local builds need Go, MSYS2 with mingw-w64 gcc and SDL2, and go-winres. See the workflow for the exact steps.

## Status

Unverified: the Go code could not be compiled where it was edited (no access to Go modules). The changes are
limited to URLs, names and text, and the first GitHub Actions run is the first real compile.
