/*
 * SPDX-License-Identifier: GPL-3.0
 * Vencord Installer, a cross platform gui/cli app for installing Vencord
 * Copyright (c) 2026 Vendicated and Vencord contributors
 */

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	path "path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, filename string, content []byte) {
	t.Helper()
	if err := os.MkdirAll(path.Dir(filename), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, content, 0644); err != nil {
		t.Fatal(err)
	}
}

func assertTestFile(t *testing.T, filename string, content []byte) {
	t.Helper()
	actual, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, content) {
		t.Errorf("%s changed unexpectedly: got %q, want %q", filename, actual, content)
	}
}

func assertTestPathMissing(t *testing.T, filename string) {
	t.Helper()
	if _, err := os.Stat(filename); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected %s to be missing, got %v", filename, err)
	}
}

func TestUnpatchAppAsarRestoresOriginal(t *testing.T) {
	for _, missingLoader := range []bool{false, true} {
		t.Run(map[bool]string{false: "normal loader", true: "interrupted patch without loader"}[missingLoader], func(t *testing.T) {
			dir := t.TempDir()
			original := []byte("original Discord archive")
			writeTestFile(t, path.Join(dir, "_app.asar"), original)
			if !missingLoader {
				if err := WriteAppAsar(path.Join(dir, "app.asar"), EquicordDirectory); err != nil {
					t.Fatal(err)
				}
			}
			if err := unpatchAppAsar(dir, false); err != nil {
				t.Fatal(err)
			}
			assertTestFile(t, path.Join(dir, "app.asar"), original)
			assertTestPathMissing(t, path.Join(dir, "_app.asar"))
			assertTestPathMissing(t, path.Join(dir, "app.asar.tmp"))
		})
	}
}

func TestUnpatchAppAsarPreservesLoaderWhenOriginalIsMissing(t *testing.T) {
	dir := t.TempDir()
	loaderPath := path.Join(dir, "app.asar")
	if err := WriteAppAsar(loaderPath, EquicordDirectory); err != nil {
		t.Fatal(err)
	}
	loader, err := os.ReadFile(loaderPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := unpatchAppAsar(dir, false); !errors.Is(err, ErrMissingOriginalAppAsar) {
		t.Fatalf("got %v, want ErrMissingOriginalAppAsar", err)
	}
	assertTestFile(t, loaderPath, loader)
	assertTestPathMissing(t, path.Join(dir, "_app.asar"))
	assertTestPathMissing(t, path.Join(dir, "app.asar.tmp"))
}

func TestUnpatchAppAsarPreservesUpdatedDiscord(t *testing.T) {
	for _, staleBackup := range []bool{false, true} {
		t.Run(map[bool]string{false: "already unpatched", true: "stale backup"}[staleBackup], func(t *testing.T) {
			dir := t.TempDir()
			original := []byte("new Discord archive installed by updater")
			writeTestFile(t, path.Join(dir, "app.asar"), original)
			if staleBackup {
				writeTestFile(t, path.Join(dir, "_app.asar"), []byte("obsolete Discord archive"))
			}
			if err := unpatchAppAsar(dir, false); err != nil {
				t.Fatal(err)
			}
			assertTestFile(t, path.Join(dir, "app.asar"), original)
			assertTestPathMissing(t, path.Join(dir, "_app.asar"))
			assertTestPathMissing(t, path.Join(dir, "app.asar.tmp"))
		})
	}
}

func writeTestDirectoryLoader(t *testing.T, dir string) []byte {
	t.Helper()
	previous := EquicordDirectory
	EquicordDirectory = `C:\Users\installer test\Equicord\equicord.asar`
	t.Cleanup(func() { EquicordDirectory = previous })
	encodedPath, err := json.Marshal(EquicordDirectory)
	if err != nil {
		t.Fatal(err)
	}
	index := []byte("require(" + string(encodedPath) + ");")
	writeTestFile(t, path.Join(dir, "app.asar", "package.json"), []byte(PackageJson))
	writeTestFile(t, path.Join(dir, "app.asar", "index.js"), index)
	isLoader, err := isEquicordLoaderAppAsar(path.Join(dir, "app.asar"))
	if err != nil || !isLoader {
		t.Fatalf("valid JSON-encoded Windows loader was not recognized: loader %v, error %v", isLoader, err)
	}
	return index
}

func TestUnpatchAppAsarRestoresDirectoryLoader(t *testing.T) {
	dir := t.TempDir()
	original := []byte("original Discord archive")
	writeTestFile(t, path.Join(dir, "_app.asar"), original)
	writeTestDirectoryLoader(t, dir)
	if err := unpatchAppAsar(dir, false); err != nil {
		t.Fatal(err)
	}
	assertTestFile(t, path.Join(dir, "app.asar"), original)
	assertTestPathMissing(t, path.Join(dir, "_app.asar"))
	assertTestPathMissing(t, path.Join(dir, "app.asar.tmp"))
}

func TestDirectoryLoaderPreservedWithoutOriginal(t *testing.T) {
	for _, operation := range []struct {
		name string
		run  func(string, bool) error
	}{{"patch", patchAppAsar}, {"unpatch", unpatchAppAsar}} {
		t.Run(operation.name, func(t *testing.T) {
			dir := t.TempDir()
			index := writeTestDirectoryLoader(t, dir)
			if err := operation.run(dir, false); !errors.Is(err, ErrMissingOriginalAppAsar) {
				t.Fatalf("got %v, want ErrMissingOriginalAppAsar", err)
			}
			assertTestFile(t, path.Join(dir, "app.asar", "index.js"), index)
			assertTestFile(t, path.Join(dir, "app.asar", "package.json"), []byte(PackageJson))
			assertTestPathMissing(t, path.Join(dir, "_app.asar"))
			assertTestPathMissing(t, path.Join(dir, "app.asar.tmp"))
		})
	}
}

func TestUnpatchAppAsarFailsWhenInstallAndBackupAreMissing(t *testing.T) {
	dir := t.TempDir()
	if err := unpatchAppAsar(dir, false); err == nil {
		t.Fatal("unpatch succeeded without an archive or backup")
	}
	assertTestPathMissing(t, path.Join(dir, "app.asar"))
	assertTestPathMissing(t, path.Join(dir, "_app.asar"))
	assertTestPathMissing(t, path.Join(dir, "app.asar.tmp"))
}

func TestPatchAppAsarPreservesLoaderWithoutOriginal(t *testing.T) {
	dir := t.TempDir()
	loaderPath := path.Join(dir, "app.asar")
	if err := WriteAppAsar(loaderPath, EquicordDirectory); err != nil {
		t.Fatal(err)
	}
	loader, err := os.ReadFile(loaderPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := patchAppAsar(dir, false); !errors.Is(err, ErrMissingOriginalAppAsar) {
		t.Fatalf("got %v, want ErrMissingOriginalAppAsar", err)
	}
	assertTestFile(t, loaderPath, loader)
	assertTestPathMissing(t, path.Join(dir, "_app.asar"))
}

func TestUnpatchAppAsarRestoresSystemElectron(t *testing.T) {
	dir := t.TempDir()
	original := []byte("original Discord archive")
	unpacked := []byte("original unpacked resource")
	writeTestFile(t, path.Join(dir, "_app.asar"), original)
	writeTestFile(t, path.Join(dir, "_app.asar.unpacked", "resource.bin"), unpacked)
	if err := WriteAppAsar(path.Join(dir, "app.asar"), EquicordDirectory); err != nil {
		t.Fatal(err)
	}
	if err := unpatchAppAsar(dir, true); err != nil {
		t.Fatal(err)
	}
	assertTestFile(t, path.Join(dir, "app.asar"), original)
	assertTestFile(t, path.Join(dir, "app.asar.unpacked", "resource.bin"), unpacked)
	assertTestPathMissing(t, path.Join(dir, "_app.asar"))
	assertTestPathMissing(t, path.Join(dir, "_app.asar.unpacked"))
	assertTestPathMissing(t, path.Join(dir, "app.asar.tmp"))
}

func TestUnpatchAppAsarRollsBackWhenUnpackedBackupIsMissing(t *testing.T) {
	for _, missingLoader := range []bool{false, true} {
		t.Run(map[bool]string{false: "loader preserved", true: "missing loader remains missing"}[missingLoader], func(t *testing.T) {
			dir := t.TempDir()
			original := []byte("original Discord archive")
			writeTestFile(t, path.Join(dir, "_app.asar"), original)
			var loader []byte
			if !missingLoader {
				if err := WriteAppAsar(path.Join(dir, "app.asar"), EquicordDirectory); err != nil {
					t.Fatal(err)
				}
				var err error
				loader, err = os.ReadFile(path.Join(dir, "app.asar"))
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := unpatchAppAsar(dir, true); err == nil {
				t.Fatal("unpatch succeeded without the required unpacked backup")
			}
			assertTestFile(t, path.Join(dir, "_app.asar"), original)
			if missingLoader {
				assertTestPathMissing(t, path.Join(dir, "app.asar"))
			} else {
				assertTestFile(t, path.Join(dir, "app.asar"), loader)
			}
			assertTestPathMissing(t, path.Join(dir, "app.asar.tmp"))
		})
	}
}
