/*
 * SPDX-License-Identifier: GPL-3.0
 * Vencord Installer, a cross platform gui/cli app for installing Vencord
 * Copyright (c) 2026 Vendicated and Vencord contributors
 */

package main

import (
	"os"
	path "path/filepath"
	"testing"
)

func testWindowsInstall(t *testing.T, root, version string, patched bool) string {
	t.Helper()
	resources := path.Join(root, "app-"+version, "resources")
	if patched {
		writeTestFile(t, path.Join(resources, "_app.asar"), []byte("original Discord archive"))
		if err := WriteAppAsar(path.Join(resources, "app.asar"), EquicordDirectory); err != nil {
			t.Fatal(err)
		}
	} else {
		writeTestFile(t, path.Join(resources, "app.asar"), []byte("original Discord archive"))
	}
	return path.Join(resources, "app")
}

func TestParseDiscordUsesNewestValidNumericVersion(t *testing.T) {
	root := t.TempDir()
	testWindowsInstall(t, root, "1.0.9", true)
	latest := testWindowsInstall(t, root, "1.0.10", false)
	testWindowsInstall(t, root, "not-a-version", true)
	if err := os.MkdirAll(path.Join(root, "app-1.0.9999", "resources"), 0755); err != nil {
		t.Fatal(err)
	}
	install := ParseDiscord(root, "fixture")
	if install == nil {
		t.Fatal("no Discord install discovered")
	}
	if install.appPath != latest || install.isPatched {
		t.Fatalf("selected %s (patched %v), want %s (unpatched)", install.appPath, install.isPatched, latest)
	}
}

func TestDiscordInstallRefreshFollowsVersionReplacement(t *testing.T) {
	root := t.TempDir()
	testWindowsInstall(t, root, "1.0.9270", true)
	install := ParseDiscord(root, "fixture")
	if install == nil {
		t.Fatal("no initial Discord install discovered")
	}
	install.isOpenAsar = Ptr(true)
	if err := os.RemoveAll(path.Join(root, "app-1.0.9270")); err != nil {
		t.Fatal(err)
	}
	latest := testWindowsInstall(t, root, "1.0.9271", false)
	if err := install.refresh(); err != nil {
		t.Fatal(err)
	}
	if install.appPath != latest || install.isPatched || install.isOpenAsar != nil {
		t.Fatalf("refresh retained old state: path %s, patched %v, OpenAsar %v", install.appPath, install.isPatched, install.isOpenAsar)
	}
	if install.path != root || install.branch != "fixture" {
		t.Fatalf("refresh changed install identity: %#v", install)
	}
}

func TestDiscordInstallRefreshUpdatesExistingVersionPatchState(t *testing.T) {
	root := t.TempDir()
	appPath := testWindowsInstall(t, root, "1.0.9271", false)
	install := ParseDiscord(root, "fixture")
	if install == nil {
		t.Fatal("no initial Discord install discovered")
	}
	install.isOpenAsar = Ptr(true)
	testWindowsInstall(t, root, "1.0.9271", true)
	if err := install.refresh(); err != nil {
		t.Fatal(err)
	}
	if !install.isPatched || install.appPath != appPath || install.isOpenAsar != nil {
		t.Fatalf("refresh did not update patch state: %#v", install)
	}
}

func TestDiscordInstallRefreshFailsWhenInstallDisappears(t *testing.T) {
	root := t.TempDir()
	testWindowsInstall(t, root, "1.0.9270", true)
	install := ParseDiscord(root, "fixture")
	if install == nil {
		t.Fatal("no initial Discord install discovered")
	}
	if err := os.RemoveAll(path.Join(root, "app-1.0.9270")); err != nil {
		t.Fatal(err)
	}
	if err := install.refresh(); err == nil {
		t.Fatal("refresh succeeded after Discord disappeared")
	}
}

func TestParseDiscordFindsInterruptedPatchWithOnlyBackup(t *testing.T) {
	root := t.TempDir()
	resources := path.Join(root, "app-1.0.9271", "resources")
	writeTestFile(t, path.Join(resources, "_app.asar"), []byte("original Discord archive"))
	install := ParseDiscord(root, "fixture")
	if install == nil || !install.isPatched || install.appPath != path.Join(resources, "app") {
		t.Fatalf("interrupted install was not discovered: %#v", install)
	}
}
