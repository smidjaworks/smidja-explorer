package contracts

import (
	"context"
	"strings"
	"time"
)

// The metadata files the app writes beside the pictures (ADR 0061 §5): a
// sidecar per picture and a file per sequence, each in the app's own JSON.
// The app records each one it wrote, so it knows a file of its own that
// nobody changed since, the only kind it writes over in place (§5.4).

// AppMetaSuffix ends the name of every metadata file the app writes:
// "picture.png.reflib.json", "knight.sequence.reflib.json".
const AppMetaSuffix = ".reflib.json"

// SequenceFileSuffix ends the name of a sequence's file.
const SequenceFileSuffix = ".sequence" + AppMetaSuffix

// XMPSuffix ends the name of a picture's XMP sidecar: "picture.png.xmp",
// digiKam's and darktable's name, whoever wrote it.
const XMPSuffix = ".xmp"

// CompanionSuffixes end the names of the files that describe one picture
// and lie beside it under its whole name: the app's JSON sidecar and an
// XMP sidecar. They follow their picture when the app moves, renames,
// copies or bins it (ADR 0061 §5.4).
var CompanionSuffixes = []string{AppMetaSuffix, XMPSuffix}

// Companions are the paths of the files that would describe the picture at
// path: path with each of CompanionSuffixes. A companion's own path has
// none: a sidecar has no sidecar.
func Companions(path string) []string {
	if IsCompanionName(path) {
		return nil
	}
	out := make([]string, 0, len(CompanionSuffixes))
	for _, s := range CompanionSuffixes {
		out = append(out, path+s)
	}
	return out
}

// SourceSuffixes end the names of a picture's or a video's source files
// after its whole name: "sea.jpg.json", as smidja downloader and
// gallery-dl write them (ADR 0084). They are no companions: the scanner
// lists them and internal/sources reads them.
var SourceSuffixes = []string{".json", ".txt", ".yaml", ".yml"}

// Travellers are the paths of the files that always go with the file at
// path when the app moves, renames, copies or bins it, whatever the
// groups say (ADR 0083 §3): its companions, and, of a picture or a video
// (kind), its source files (SourceSuffixes). A companion has none.
func Travellers(path string, kind MediaKind) []string {
	out := Companions(path)
	if len(out) == 0 || kind != KindImage && kind != KindVideo {
		return out
	}
	for _, s := range SourceSuffixes {
		out = append(out, path+s)
	}
	return out
}

// TravellerOf is the file a traveller's name goes with and its ending as
// the name spells it: "a.png.xmp" is "a.png" and ".xmp", "a.png.JSON" is
// "a.png" and ".JSON" when kindOf says a.png is a picture or a video. ok
// false for a name that is no traveller's.
func TravellerOf(path string, kindOf func(name string) MediaKind) (lead, suffix string, ok bool) {
	if lead, suffix, ok := CompanionOf(path); ok {
		return lead, suffix, true
	}
	key := NameKey(path)
	if IsCompanionName(key) {
		return "", "", false
	}
	for _, s := range SourceSuffixes {
		if !strings.HasSuffix(key, s) || len(path) <= len(s) {
			continue
		}
		lead := path[:len(path)-len(s)]
		if kind := kindOf(lead); (kind == KindImage || kind == KindVideo) && !IsCompanionName(lead) {
			return lead, path[len(lead):], true
		}
	}
	return "", "", false
}

// IsCompanionName says whether a name ends as a companion's does (any
// ".reflib.json" or ".xmp"); whether a picture is beside it is not asked.
func IsCompanionName(name string) bool {
	key := NameKey(name)
	for _, s := range CompanionSuffixes {
		if strings.HasSuffix(key, s) {
			return true
		}
	}
	return false
}

// CompanionOf is the picture a companion's name describes and its suffix
// as the name spells it: "a.png.reflib.json" is "a.png" and
// ".reflib.json". ok false for a name that is no companion's, or a
// sequence's file.
func CompanionOf(path string) (picture, suffix string, ok bool) {
	key := NameKey(path)
	if strings.HasSuffix(key, SequenceFileSuffix) {
		return "", "", false
	}
	for _, s := range CompanionSuffixes {
		if strings.HasSuffix(key, s) && len(path) > len(s) {
			return path[:len(path)-len(s)], path[len(path)-len(s):], true
		}
	}
	return "", "", false
}

// IsAppMetaFile says whether a name is one of the app's own metadata
// files, which the grid hides unless asked and no reader takes as a
// sidecar (ADR 0061 §5.2).
func IsAppMetaFile(name string) bool {
	return strings.HasSuffix(NameKey(name), AppMetaSuffix)
}

// WrittenKind is what a metadata file the app wrote is for.
type WrittenKind string

const (
	WrittenSidecar  WrittenKind = "sidecar"  // picture.png.reflib.json, for File
	WrittenXMP      WrittenKind = "xmp"      // picture.png.xmp, for File
	WrittenSequence WrittenKind = "sequence" // <name>.sequence.reflib.json, for Sequence
)

// WrittenFile is a metadata file the app wrote, as it wrote it. It is
// known by what it describes, not by its path (ADR 0061 §5.4): Kind and
// File, the picture, for a sidecar or an XMP file; Sequence, the
// sequence's UID, for a sequence's file. Path is where it was written or
// last followed its picture to.
type WrittenFile struct {
	Kind      WrittenKind
	File      FileID
	Sequence  string
	Path      string
	MD5       string // hex, of the bytes written
	Size      int64
	Modified  time.Time // the file's changed time right after the write
	WrittenAt time.Time
	Step      StepID // the step of undo that wrote it last
}

// HeldFile is what a metadata file held before a step wrote it again.
type HeldFile struct {
	Data []byte
	// Theirs says the file was another program's, or the app's changed by
	// one, which the step merged into: written back it is theirs again, no
	// file of the app's own.
	Theirs bool
}

// WrittenStore keeps the app's record of the metadata files it wrote, in
// library.db. It is no step of undo itself: the app keeps it in step with
// the files.
type WrittenStore interface {
	// RecordWritten records the files, each replacing what was recorded
	// for its identity (Kind and File, or Sequence), wherever it was.
	RecordWritten(ctx context.Context, files []WrittenFile) error
	// KeepHeld keeps with a step what the files it wrote again held before,
	// by the path its PathChange names; it goes with the step. ErrNoRow
	// when there is no such step.
	KeepHeld(ctx context.Context, step StepID, held map[string]HeldFile) error
	// HeldBefore reads what KeepHeld kept with a step, by path.
	HeldBefore(ctx context.Context, step StepID) (map[string]HeldFile, error)
	// WrittenFiles reads what is recorded at the paths, by their PathKey;
	// a path with nothing recorded is left out.
	WrittenFiles(ctx context.Context, paths []string) (map[string]WrittenFile, error)
	// WrittenOf reads the records of a kind of the pictures' files, by
	// picture; one with none is left out.
	WrittenOf(ctx context.Context, kind WrittenKind, files []FileID) (map[FileID]WrittenFile, error)
	// WrittenSequencesOf reads the records of the sequences' files, by
	// UID; one with none is left out.
	WrittenSequencesOf(ctx context.Context, uids []string) (map[string]WrittenFile, error)
	// RepathWritten moves the records at from, a file or a folder with
	// everything below it, to the same place under to: the files followed
	// a move or a rename.
	RepathWritten(ctx context.Context, from, to string) error
	// ForgetWritten drops what is recorded at the paths.
	ForgetWritten(ctx context.Context, paths []string) error
}
