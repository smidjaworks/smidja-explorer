// Package filegroups finds the files of a folder that belong together, by
// their names alone (ADR 0083 §2). It reads no file.
//
// Files:
//   - find.go: Find, which runs the groupers over a folder and joins what
//     they found into groups no file is in twice.
//   - subtitles.go, sidecars.go, rawpair.go: the groupers, each a
//     contracts.FileGrouper. sidecars.go takes the companions and a
//     picture's or a video's source files under its whole name
//     (picture.png.json, ADR 0084).
//   - grouptest/: the tests every grouper passes.
package filegroups
