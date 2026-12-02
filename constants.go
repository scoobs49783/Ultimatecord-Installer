/*
 * SPDX-License-Identifier: GPL-3.0
 * Vencord Installer, a cross platform gui/cli app for installing Vencord
 * Copyright (c) 2023 Vendicated and Vencord contributors
 */

package main

import (
	"vencordinstaller/buildinfo"
)

const ReleaseUrl = "https://api.github.com/repos/scoobs49783/Ultimatecord/releases/latest"
const ReleaseUrlFallback = ReleaseUrl
const InstallerReleaseUrl = "https://api.github.com/repos/scoobs49783/Ultimatecord-Installer/releases/latest"
const InstallerReleaseUrlFallback = InstallerReleaseUrl

var UserAgent = "UltimatecordInstaller/" + buildinfo.InstallerGitHash + " (https://github.com/scoobs49783/Ultimatecord-Installer)"

var LinuxDiscordNames = []string{
	"Discord",
	"DiscordPTB",
	"DiscordCanary",
	"DiscordDevelopment",
	"discord",
	"discordptb",
	"discordcanary",
	"discorddevelopment",
	"discord-ptb",
	"discord-canary",
	"discord-development",
	// Flatpak
	"com.discordapp.Discord",
	"com.discordapp.DiscordPTB",
	"com.discordapp.DiscordCanary",
	"com.discordapp.DiscordDevelopment",
}
