package main

import (
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"

	"reflib/internal/instance"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/models"
	"reflib/internal/uninstall"
)

// writeFolders writes the INI file the uninstaller's page reads: for the
// data folder and the models folder, the path, whether the app has files
// there, and their size as the language writes it.
func (e env) writeFolders(args []string) int {
	fs := flag.NewFlagSet("folders", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	program := fs.String("program", "", "the program folder, which holds the models folder by default")
	lang := fs.String("lang", "en", "the language of the sizes: en or cs")
	out := fs.String("out", "", "the INI file to write")
	if fs.Parse(args) != nil || *program == "" || *out == "" || fs.NArg() != 0 {
		return e.wrongUse()
	}
	f, err := e.folders()
	if err != nil {
		return e.fail(err)
	}
	data := uninstall.DataFiles(f.Data)
	mods := uninstall.ModelFiles(modelsFolder(f.Data, *program))
	text := section("data", data, *lang) + section("models", mods, *lang)
	if err := os.WriteFile(*out, utf16File(text), 0o644); err != nil {
		return e.fail(err)
	}
	return exitOK
}

// utf16File is text as UTF-16 with its byte-order mark: Windows reads an
// INI file without one in the system's code page, which would garble a
// path outside it, such as a user name with a háček.
func utf16File(text string) []byte {
	units := utf16.Encode([]rune(text))
	out := make([]byte, 0, 2+2*len(units))
	out = append(out, 0xff, 0xfe)
	for _, u := range units {
		out = binary.LittleEndian.AppendUint16(out, u)
	}
	return out
}

// modelsFolder is the models folder library.db names, read without
// changing it, or the default one in the program folder.
func modelsFolder(dataDir, program string) string {
	lib, err := sqlitelib.OpenReadOnly(filepath.Join(dataDir, sqlitelib.FileName))
	if err != nil {
		return models.FolderFrom(context.Background(), noSettings{}, program)
	}
	defer lib.Close()
	return models.FolderFrom(context.Background(), lib, program)
}

// noSettings is a library that is not there: every setting at its default.
type noSettings struct{}

func (noSettings) Setting(context.Context, string) (string, bool, error) { return "", false, nil }

// section is one folder's part of the INI file. found is 1 when the app
// has a file there: a folder without any is not offered.
func section(name string, f uninstall.Found, lang string) string {
	found := 0
	if len(f.Files) > 0 {
		found = 1
	}
	return fmt.Sprintf("[%s]\npath=%s\nfound=%d\nsize=%s\n", name, f.Root, found, formatSize(f.Bytes, lang))
}

// sizeUnits are each 1024 of the one before, as Windows counts them.
var sizeUnits = []string{"B", "KB", "MB", "GB", "TB"}

// formatSize writes a size as the app does: one decimal from kilobytes
// up, with the language's decimal mark.
func formatSize(n int64, lang string) string {
	if n < 1024 {
		return strconv.FormatInt(n, 10) + " B"
	}
	v, unit := float64(n), 0
	for v >= 1024 && unit < len(sizeUnits)-1 {
		v /= 1024
		unit++
	}
	text := strconv.FormatFloat(math.Round(v*10)/10, 'f', 1, 64)
	text = strings.TrimSuffix(text, ".0")
	if lang == "cs" {
		text = strings.Replace(text, ".", ",", 1)
	}
	return text + " " + sizeUnits[unit]
}

// removeData deletes the app's own files in the data folder, and the
// default folder's bootstrap file when it names that folder.
func (e env) removeData(args []string) int {
	if len(args) != 1 {
		return e.wrongUse()
	}
	dir := args[0]
	left := uninstall.Remove(uninstall.DataFiles(dir)).Left
	if f, err := e.folders(); err == nil && !samePath(f.Default, dir) && samePath(bootstrapNames(f.Default), dir) {
		left = append(left, uninstall.Remove(uninstall.DefaultFiles(f.Default)).Left...)
	}
	return e.report(left)
}

// bootstrapNames is the folder the default folder's bootstrap file names;
// "" when it names none.
func bootstrapNames(defaultDir string) string {
	data, err := os.ReadFile(filepath.Join(defaultDir, instance.BootstrapName))
	if err != nil {
		return ""
	}
	return instance.FolderIn(data, "")
}

// removeModels deletes the models and packs in the models folder.
func (e env) removeModels(args []string) int {
	if len(args) != 1 {
		return e.wrongUse()
	}
	return e.report(uninstall.Remove(uninstall.ModelFiles(args[0])).Left)
}

// report lists what stayed; exitLeft when anything did.
func (e env) report(left []string) int {
	for _, p := range left {
		_, _ = fmt.Fprintln(e.out, "kept:", p)
	}
	if len(left) > 0 {
		return exitLeft
	}
	return exitOK
}

func samePath(a, b string) bool {
	return a != "" && b != "" && strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}
