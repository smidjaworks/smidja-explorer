// Package contracts holds the shared types and interfaces of the reference
// library app. Every other package under internal/ depends on it; it depends
// on nothing but the standard library.
//
// Files and folders are plain structs. The interfaces are the boundaries where
// an implementation is swapped or faked: the stores, the worker, the platform.
//
// Reading order follows the data flow:
//
//	files -> views (extractors) -> evidence (producers) -> tags (merge)
//
// with storage, jobs, the worker protocol, models, capture and policy after.
// The matching decisions are in docs/adr.
//
// What counts as marked NSFW, and how a read asks for it or leaves it out,
// is nsfw.go (ADR 0079).
//
// What narrows a query is told in narrow.go alone (Query.NarrowedBy).
//
// How two file or folder names, or two paths, compare is files.go alone:
// NameKey, PathKey, Within, SameName and SamePath, by the name rule: without
// regard to case as Windows has it, with case as Linux has it. The rule is
// the platform's, set once by internal/platform from its package init
// (SetNamesFoldCase); a program that never imports it folds case. No other
// package folds a file name or a path itself (ADR 0011).
//
// The wide stores are cut into the parts their readers take (FileLookup of
// FileStore; TagNames and TagAnswers of TagStore), and the machine as well:
// Platform is the sum of its roles (Machine, Processes, Programs, Storage,
// LocalChannel, Clipboard, SystemInfo, SystemUI, Install, platform.go), and
// a consumer that uses one or two takes just those. Run is one run of the
// app, which gives the file log's action IDs (internal/shell/gateway.go, ADR
// 0050 §1); the shell makes it, and it is never kept in a package variable.
package contracts

// Identity

type (
	FileID     int64
	DirID      int64
	TagID      int64
	SourceID   int64
	BatchID    int64
	EvidenceID int64
	JobID      int64
	ReviewID   int64
)
