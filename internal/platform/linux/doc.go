// Package linux is the Linux implementation of the platform, written role by
// role over the answers of a system without its own (internal/platform's
// fallback.go): System takes that base and puts what Linux has of its own
// over it. So far that is the owner's files' recycle bin, by the
// freedesktop.org Trash specification; every other part answers as the
// fallback does until its turn (docs/linux-port.md).
//
//	system_linux.go     System, and the Files with Linux's Trash and Restore
//	trash_linux.go      Trash: every path checked and given its trash
//	                    first, then each moved; never a copy across devices
//	                    and never a deletion for good (ADR 0033)
//	bins_linux.go       which trash a file goes to: the home trash
//	                    ($XDG_DATA_HOME/Trash) on the home's device, else
//	                    its mount's $topdir/.Trash/$uid or $topdir/.Trash-$uid
//	mounts_linux.go     a path's device and the mount it is under
//	restore_linux.go    Restore: the newest entry for a path, put back
//	rename_linux.go     the rename that never replaces (renameat2)
//	trashinfo_linux.go  a .trashinfo written (O_EXCL) and dropped: the
//	                    package's only removal, of its own file
//	trashinfo.go        the .trashinfo's text, its percent-encoded Path and
//	                    the names a file is given in the trash; no system
//	                    calls, so its tests run on any system
//
// Only internal/platform imports it (depguard in .golangci.yml), and it is
// the only package that may import golang.org/x/sys/unix.
package linux
