//! Everything that differs between operating systems: the three standard
//! streams and the process set-up. The rest of the worker goes through this
//! file and never touches a stream itself, so a change in Zig's own I/O
//! library only has to be followed here.
//!
//! Files, locks, the clock, the environment, the streams and the loading of
//! ONNX Runtime are taken straight from the system: on Windows through
//! kernel32, with wide paths that may be longer than 260 characters,
//! elsewhere through the C library. A path for ONNX Runtime is an `OrtPath`,
//! built by `ortPath`, so no other file knows how the system spells one.
//!
//! On POSIX everything works through the C library but is not run yet:
//! `sleepMs` with nanosleep, `Condition.timedWait` with a CLOCK_REALTIME
//! deadline, `getEnv` with getenv, `fullPath` against getcwd, and on Linux
//! `stamp` with statx and `loadOrt` with dlopen of libonnxruntime.so. On a
//! POSIX system other than Linux these two return error.Unsupported.

const std = @import("std");
const builtin = @import("builtin");

const is_windows = builtin.os.tag == .windows;

pub const Stream = enum { stdin, stdout, stderr };

const win = struct {
    const HANDLE = *anyopaque;
    const STD_INPUT_HANDLE: u32 = @bitCast(@as(i32, -10));
    const STD_OUTPUT_HANDLE: u32 = @bitCast(@as(i32, -11));
    const STD_ERROR_HANDLE: u32 = @bitCast(@as(i32, -12));
    const SEM_FAILCRITICALERRORS: u32 = 0x0001;
    const SEM_NOGPFAULTERRORBOX: u32 = 0x0002;
    const SEM_NOOPENFILEERRORBOX: u32 = 0x8000;
    const ERROR_BROKEN_PIPE: u32 = 109;

    extern "kernel32" fn GetStdHandle(which: u32) callconv(.winapi) ?HANDLE;
    extern "kernel32" fn ReadFile(h: HANDLE, buf: [*]u8, len: u32, got: *u32, overlapped: ?*anyopaque) callconv(.winapi) i32;
    extern "kernel32" fn WriteFile(h: HANDLE, buf: [*]const u8, len: u32, put: *u32, overlapped: ?*anyopaque) callconv(.winapi) i32;
    extern "kernel32" fn SetErrorMode(mode: u32) callconv(.winapi) u32;
    extern "kernel32" fn GetLastError() callconv(.winapi) u32;

    const SRWLOCK = extern struct { ptr: ?*anyopaque = null };
    const CONDITION_VARIABLE = extern struct { ptr: ?*anyopaque = null };
    const INFINITE: u32 = 0xffff_ffff;
    extern "kernel32" fn AcquireSRWLockExclusive(l: *SRWLOCK) callconv(.winapi) void;
    extern "kernel32" fn ReleaseSRWLockExclusive(l: *SRWLOCK) callconv(.winapi) void;
    extern "kernel32" fn SleepConditionVariableSRW(c: *CONDITION_VARIABLE, l: *SRWLOCK, ms: u32, flags: u32) callconv(.winapi) i32;
    extern "kernel32" fn WakeConditionVariable(c: *CONDITION_VARIABLE) callconv(.winapi) void;
    extern "kernel32" fn WakeAllConditionVariable(c: *CONDITION_VARIABLE) callconv(.winapi) void;

    const GENERIC_READ: u32 = 0x8000_0000;
    const SHARE_ALL: u32 = 0x7; // read, write and delete: the file is only looked at
    const OPEN_EXISTING: u32 = 3;
    const FILE_ATTRIBUTE_NORMAL: u32 = 0x80;
    const ERROR_FILE_NOT_FOUND: u32 = 2;
    const ERROR_PATH_NOT_FOUND: u32 = 3;
    const ERROR_INVALID_NAME: u32 = 123;
    extern "kernel32" fn CreateFileW(name: [*:0]const u16, access: u32, share: u32, security: ?*anyopaque, creation: u32, flags: u32, template: ?HANDLE) callconv(.winapi) ?HANDLE;
    extern "kernel32" fn GetFileSizeEx(h: HANDLE, size: *i64) callconv(.winapi) i32;
    extern "kernel32" fn CloseHandle(h: HANDLE) callconv(.winapi) i32;

    const FILETIME = extern struct { low: u32, high: u32 };
    const FILE_ATTRIBUTE_DATA = extern struct { attributes: u32, created: FILETIME, accessed: FILETIME, written: FILETIME, size_high: u32, size_low: u32 };
    extern "kernel32" fn GetFileAttributesExW(name: [*:0]const u16, level: u32, info: *FILE_ATTRIBUTE_DATA) callconv(.winapi) i32;
    extern "kernel32" fn GetTickCount64() callconv(.winapi) u64;
    extern "kernel32" fn Sleep(ms: u32) callconv(.winapi) void;
    extern "kernel32" fn GetFullPathNameW(name: [*:0]const u16, len: u32, buf: [*]u16, file_part: ?*?[*:0]u16) callconv(.winapi) u32;
    extern "kernel32" fn GetEnvironmentVariableW(name: [*:0]const u16, buf: ?[*]u16, size: u32) callconv(.winapi) u32;

    const HMODULE = *opaque {};
    const LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR: u32 = 0x100;
    const LOAD_LIBRARY_SEARCH_DEFAULT_DIRS: u32 = 0x1000;
    extern "kernel32" fn SetDefaultDllDirectories(flags: u32) callconv(.winapi) i32;
    extern "kernel32" fn AddDllDirectory(dir: [*:0]const u16) callconv(.winapi) ?*anyopaque;
    extern "kernel32" fn LoadLibraryExW(name: [*:0]const u16, file: ?*anyopaque, flags: u32) callconv(.winapi) ?HMODULE;
    extern "kernel32" fn GetProcAddress(m: HMODULE, name: [*:0]const u8) callconv(.winapi) ?*anyopaque;

    fn invalid(h: ?HANDLE) bool {
        return h == null or @intFromPtr(h.?) == std.math.maxInt(usize);
    }

    /// How much of `len` bytes one ReadFile or WriteFile takes: a call
    /// counts in 32 bits, and a megabyte at a time is plenty.
    fn piece(len: usize) u32 {
        return @intCast(@min(len, 1 << 20));
    }

    /// The path in the form that has no length limit: `\\?\C:\...`, and
    /// `\\?\UNC\server\share\...` for a network path.
    fn widePath(alloc: std.mem.Allocator, path: []const u8) error{ OutOfMemory, InvalidWtf8 }![:0]u16 {
        const already = std.mem.startsWith(u8, path, "\\\\?\\");
        const unc = !already and std.mem.startsWith(u8, path, "\\\\");
        const prefix: []const u8 = if (already) "" else if (unc) "\\\\?\\UNC\\" else "\\\\?\\";
        const long = try std.mem.concat(alloc, u8, &.{ prefix, if (unc) path[2..] else path });
        defer alloc.free(long);
        // This form is taken as it is: a forward slash would be part of a name.
        std.mem.replaceScalar(u8, long, '/', '\\');
        return std.unicode.wtf8ToWtf16LeAllocZ(alloc, long);
    }

    /// A path as UTF-16 with no prefix, for the calls that load libraries and
    /// models, which take a path as it is written.
    fn plainWide(alloc: std.mem.Allocator, path: []const u8) error{ OutOfMemory, InvalidPath }![:0]u16 {
        const copy = try alloc.dupe(u8, path);
        defer alloc.free(copy);
        std.mem.replaceScalar(u8, copy, '/', '\\');
        return std.unicode.wtf8ToWtf16LeAllocZ(alloc, copy) catch |err| switch (err) {
            error.OutOfMemory => error.OutOfMemory,
            error.InvalidWtf8 => error.InvalidPath,
        };
    }

    fn readFile(alloc: std.mem.Allocator, path: []const u8, max_bytes: u64) FileError![]u8 {
        const wide = widePath(alloc, path) catch |err| return switch (err) {
            error.OutOfMemory => error.OutOfMemory,
            error.InvalidWtf8 => error.NotFound,
        };
        defer alloc.free(wide);
        const opened = CreateFileW(wide.ptr, GENERIC_READ, SHARE_ALL, null, OPEN_EXISTING, FILE_ATTRIBUTE_NORMAL, null);
        if (invalid(opened)) return switch (GetLastError()) {
            ERROR_FILE_NOT_FOUND, ERROR_PATH_NOT_FOUND, ERROR_INVALID_NAME => error.NotFound,
            else => error.ReadFailed,
        };
        const h = opened.?;
        defer _ = CloseHandle(h);
        var size: i64 = 0;
        if (GetFileSizeEx(h, &size) == 0 or size < 0) return error.ReadFailed;
        if (@as(u64, @intCast(size)) > max_bytes) return error.TooBig;
        const buf = try alloc.alloc(u8, @intCast(size));
        errdefer alloc.free(buf);
        var at: usize = 0;
        while (at < buf.len) {
            var got: u32 = 0;
            const want = piece(buf.len - at);
            if (ReadFile(h, buf.ptr + at, want, &got, null) == 0) return error.ReadFailed;
            if (got == 0) break;
            at += got;
        }
        return buf[0..at];
    }

    fn stamp(alloc: std.mem.Allocator, path: []const u8) FileError!Stamp {
        const wide = widePath(alloc, path) catch |err| return switch (err) {
            error.OutOfMemory => error.OutOfMemory,
            error.InvalidWtf8 => error.NotFound,
        };
        defer alloc.free(wide);
        var info: FILE_ATTRIBUTE_DATA = undefined;
        if (GetFileAttributesExW(wide.ptr, 0, &info) == 0) return switch (GetLastError()) {
            ERROR_FILE_NOT_FOUND, ERROR_PATH_NOT_FOUND, ERROR_INVALID_NAME => error.NotFound,
            else => error.ReadFailed,
        };
        return .{
            .size = @as(u64, info.size_high) << 32 | info.size_low,
            .modified = @as(u64, info.written.high) << 32 | info.written.low,
        };
    }

    /// The pack folder's onnxruntime.dll by full path, its folder searched
    /// for what it loads by name, as the phase 4 spike found to work (§3):
    /// any other way loses cuDNN's sub-libraries. From here on the search
    /// path of the process leaves out PATH and the current folder.
    fn loadOrt(alloc: std.mem.Allocator, dir: []const u8) LoadError!*anyopaque {
        const folder = try plainWide(alloc, dir);
        defer alloc.free(folder);
        const dll = try std.mem.concat(alloc, u8, &.{ std.mem.trimEnd(u8, dir, "\\/"), "\\onnxruntime.dll" });
        defer alloc.free(dll);
        const dll_wide = try plainWide(alloc, dll);
        defer alloc.free(dll_wide);
        var data: FILE_ATTRIBUTE_DATA = undefined;
        if (GetFileAttributesExW(dll_wide.ptr, 0, &data) == 0) return error.NotFound;
        if (SetDefaultDllDirectories(LOAD_LIBRARY_SEARCH_DEFAULT_DIRS) == 0) return error.LoadFailed;
        if (AddDllDirectory(folder.ptr) == null) return error.LoadFailed;
        const flags = LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR | LOAD_LIBRARY_SEARCH_DEFAULT_DIRS;
        const lib = LoadLibraryExW(dll_wide.ptr, null, flags) orelse return error.LoadFailed;
        return GetProcAddress(lib, "OrtGetApiBase") orelse error.NoEntryPoint;
    }

    fn handle(s: Stream) ?HANDLE {
        return GetStdHandle(switch (s) {
            .stdin => STD_INPUT_HANDLE,
            .stdout => STD_OUTPUT_HANDLE,
            .stderr => STD_ERROR_HANDLE,
        });
    }
};

/// The same through the C library. Not built on Windows, and not run yet
/// anywhere: Linux is a later phase. `stamp` and `loadOrt` are Linux's.
const unix = struct {
    const pthread_mutex_t = std.c.pthread_mutex_t;
    const pthread_cond_t = std.c.pthread_cond_t;
    const pthread_mutex_lock = std.c.pthread_mutex_lock;
    const pthread_mutex_unlock = std.c.pthread_mutex_unlock;
    const pthread_cond_wait = std.c.pthread_cond_wait;
    const pthread_cond_signal = std.c.pthread_cond_signal;
    const pthread_cond_broadcast = std.c.pthread_cond_broadcast;

    const FILE = opaque {};
    extern "c" fn fopen(path: [*:0]const u8, mode: [*:0]const u8) ?*FILE;
    extern "c" fn fclose(f: *FILE) c_int;
    extern "c" fn fread(buf: [*]u8, size: usize, count: usize, f: *FILE) usize;
    extern "c" fn fseek(f: *FILE, offset: c_long, whence: c_int) c_int;
    extern "c" fn ftell(f: *FILE) c_long;
    extern "c" fn read(fd: c_int, buf: [*]u8, len: usize) isize;
    extern "c" fn write(fd: c_int, buf: [*]const u8, len: usize) isize;

    fn readFile(alloc: std.mem.Allocator, path: []const u8, max_bytes: u64) FileError![]u8 {
        const name = try alloc.dupeSentinel(u8, path, 0);
        defer alloc.free(name);
        const f = fopen(name.ptr, "rb") orelse return error.NotFound;
        defer _ = fclose(f);
        if (fseek(f, 0, 2) != 0) return error.ReadFailed;
        const size = ftell(f);
        if (size < 0 or fseek(f, 0, 0) != 0) return error.ReadFailed;
        if (@as(u64, @intCast(size)) > max_bytes) return error.TooBig;
        const buf = try alloc.alloc(u8, @intCast(size));
        errdefer alloc.free(buf);
        return buf[0..fread(buf.ptr, 1, buf.len, f)];
    }

    /// The size and modified time through statx; Linux only.
    fn stamp(alloc: std.mem.Allocator, path: []const u8) FileError!Stamp {
        if (builtin.os.tag != .linux) return error.Unsupported;
        const name = try alloc.dupeSentinel(u8, path, 0);
        defer alloc.free(name);
        var info: std.os.linux.Statx = undefined;
        const rc = std.c.statx(std.c.AT.FDCWD, name.ptr, 0, .{ .SIZE = true, .MTIME = true }, &info);
        if (rc != 0) return switch (std.c.errno(rc)) {
            .NOENT, .NOTDIR, .NAMETOOLONG => error.NotFound,
            else => error.ReadFailed,
        };
        const ns = @as(i128, info.mtime.sec) * std.time.ns_per_s + info.mtime.nsec;
        return .{ .size = info.size, .modified = @bitCast(@as(i64, @truncate(ns))) };
    }

    /// libonnxruntime.so from the folder `dir` by full path; Linux only.
    /// What it loads by name is found through its own RUNPATH.
    fn loadOrt(alloc: std.mem.Allocator, dir: []const u8) LoadError!*anyopaque {
        if (builtin.os.tag != .linux) return error.Unsupported;
        const lib_path = try std.mem.concatWithSentinel(alloc, u8, &.{ std.mem.trimEnd(u8, dir, "/"), "/", ort_library }, 0);
        defer alloc.free(lib_path);
        const f = fopen(lib_path.ptr, "rb") orelse return error.NotFound;
        _ = fclose(f);
        const lib = std.c.dlopen(lib_path.ptr, .{ .NOW = true }) orelse return error.LoadFailed;
        return std.c.dlsym(lib, "OrtGetApiBase") orelse error.NoEntryPoint;
    }

    /// Sleeps `ms` milliseconds, going on after a signal.
    fn sleepMs(ms: u32) void {
        var ts: std.c.timespec = .{ .sec = @intCast(ms / 1000), .nsec = @intCast(@as(u64, ms % 1000) * std.time.ns_per_ms) };
        while (std.c.nanosleep(&ts, &ts) != 0 and std.c.errno(@as(c_int, -1)) == .INTR) {}
    }

    /// The CLOCK_REALTIME time `ms` milliseconds from now, the deadline
    /// pthread_cond_timedwait takes.
    fn deadline(ms: u32) std.c.timespec {
        var ts: std.c.timespec = undefined;
        _ = std.c.clock_gettime(.REALTIME, &ts);
        const ns = @as(i64, ts.nsec) + @as(i64, ms % 1000) * std.time.ns_per_ms;
        ts.sec += @intCast(ms / 1000 + @as(u32, @intCast(@divTrunc(ns, std.time.ns_per_s))));
        ts.nsec = @intCast(@mod(ns, std.time.ns_per_s));
        return ts;
    }

    /// The absolute form of `path` against the current folder, with `.` and
    /// `..` taken out as GetFullPathNameW does; the file need not exist.
    fn fullPath(alloc: std.mem.Allocator, path: []const u8) error{ OutOfMemory, InvalidPath }![]u8 {
        if (std.fs.path.isAbsolute(path)) return std.fs.path.resolveAllocPosix(alloc, &.{path});
        var buf: [4096]u8 = undefined;
        const cwd = std.c.getcwd(&buf, buf.len) orelse return error.InvalidPath;
        return std.fs.path.resolveAllocPosix(alloc, &.{ std.mem.sliceTo(cwd, 0), path });
    }

    fn getEnv(alloc: std.mem.Allocator, name: []const u8) error{OutOfMemory}!?[]u8 {
        if (std.mem.indexOfScalar(u8, name, 0) != null) return null;
        const z = try alloc.dupeSentinel(u8, name, 0);
        defer alloc.free(z);
        const value = std.c.getenv(z.ptr) orelse return null;
        return try alloc.dupe(u8, std.mem.span(value));
    }
};

/// Call first. On Windows it switches off the crash and "missing DLL" dialogs:
/// with a dialog on screen a crashed worker hangs instead of exiting, and the
/// app never learns that it died.
pub fn setup() void {
    if (is_windows) {
        _ = win.SetErrorMode(win.SEM_FAILCRITICALERRORS | win.SEM_NOGPFAULTERRORBOX | win.SEM_NOOPENFILEERRORBOX);
    }
    // The streams are used through raw handles, so they are already binary:
    // no carriage returns are added and no byte ends the input early.
}

/// `Unsupported`: the call is not built for this system yet.
pub const FileError = error{ NotAbsolute, NotFound, TooBig, ReadFailed, Unsupported, OutOfMemory };

/// What tells one version of a file from another without reading it.
/// `modified` is in the system's own units (FILETIME on Windows, nanoseconds
/// since 1970 elsewhere) and is only compared.
pub const Stamp = struct { size: u64, modified: u64 };

/// The size and modified time of a file, by absolute UTF-8 path.
pub fn stamp(alloc: std.mem.Allocator, path: []const u8) FileError!Stamp {
    if (!std.fs.path.isAbsolute(path)) return error.NotAbsolute;
    return if (is_windows) win.stamp(alloc, path) else unix.stamp(alloc, path);
}

/// One character of a path for ONNX Runtime, its ORTCHAR_T: UTF-16 on
/// Windows, UTF-8 elsewhere.
pub const OrtChar = if (is_windows) u16 else u8;

/// A path for ONNX Runtime, as `ortPath` builds it; freed with the
/// allocator it was built with.
pub const OrtPath = [:0]OrtChar;

/// `path` (UTF-8) in the form ONNX Runtime opens a model by.
pub fn ortPath(alloc: std.mem.Allocator, path: []const u8) error{ OutOfMemory, InvalidPath }!OrtPath {
    if (is_windows) return win.plainWide(alloc, path);
    if (std.mem.indexOfScalar(u8, path, 0) != null) return error.InvalidPath;
    return alloc.dupeSentinel(u8, path, 0);
}

/// `Unsupported`: ONNX Runtime is not loaded on this system yet.
pub const LoadError = error{ NotFound, LoadFailed, NoEntryPoint, InvalidPath, Unsupported, OutOfMemory };

/// The file name of ONNX Runtime's library in its folder.
pub const ort_library = if (is_windows) "onnxruntime.dll" else "libonnxruntime.so";

/// Loads ONNX Runtime from the folder `dir` and returns its OrtGetApiBase.
/// Once per process.
pub fn loadOrt(alloc: std.mem.Allocator, dir: []const u8) LoadError!*anyopaque {
    return if (is_windows) win.loadOrt(alloc, dir) else unix.loadOrt(alloc, dir);
}

/// The system's last error code, for a log line after a failed call: errno
/// outside Windows.
pub fn lastError() u32 {
    return if (is_windows) win.GetLastError() else @intCast(std.c._errno().*);
}

/// Milliseconds on a clock that only goes forward.
pub fn nowMs() u64 {
    if (is_windows) return win.GetTickCount64();
    var ts: std.c.timespec = undefined;
    _ = std.c.clock_gettime(.MONOTONIC, &ts);
    return @as(u64, @intCast(ts.sec)) * 1000 + @as(u64, @intCast(ts.nsec)) / 1_000_000;
}

pub fn sleepMs(ms: u32) void {
    if (is_windows) win.Sleep(ms) else unix.sleepMs(ms);
}

/// The absolute form of `path`, read from the current folder; the file need
/// not exist. The tests find their files with it.
pub fn fullPath(alloc: std.mem.Allocator, path: []const u8) error{ OutOfMemory, InvalidPath }![]u8 {
    if (!is_windows) return unix.fullPath(alloc, path);
    const wide = try win.plainWide(alloc, path);
    defer alloc.free(wide);
    var buf: [4096]u16 = undefined;
    const n = win.GetFullPathNameW(wide.ptr, buf.len, &buf, null);
    if (n == 0 or n >= buf.len) return error.InvalidPath;
    return std.unicode.wtf16LeToWtf8Alloc(alloc, buf[0..n]);
}

/// The value of an environment variable in UTF-8, or null when it is not set.
/// The caller frees it with `alloc`.
pub fn getEnv(alloc: std.mem.Allocator, name: []const u8) error{OutOfMemory}!?[]u8 {
    if (!is_windows) return unix.getEnv(alloc, name);
    const wide = std.unicode.wtf8ToWtf16LeAllocZ(alloc, name) catch return null;
    defer alloc.free(wide);
    const need = win.GetEnvironmentVariableW(wide.ptr, null, 0);
    if (need == 0) return null;
    const buf = try alloc.alloc(u16, need);
    defer alloc.free(buf);
    const got = win.GetEnvironmentVariableW(wide.ptr, buf.ptr, need);
    if (got == 0 or got >= need) return null;
    return std.unicode.wtf16LeToWtf8Alloc(alloc, buf[0..got]) catch null;
}

/// Reads a whole file. `path` is absolute, in UTF-8; the name may hold any
/// character and the path may be longer than 260 characters. A file larger
/// than `max_bytes` is refused before it is read.
pub fn readFile(alloc: std.mem.Allocator, path: []const u8, max_bytes: u64) FileError![]u8 {
    if (!std.fs.path.isAbsolute(path)) return error.NotAbsolute;
    return if (is_windows) win.readFile(alloc, path, max_bytes) else unix.readFile(alloc, path, max_bytes);
}

/// A lock. Zig's own moved into its I/O interface; the worker needs only
/// this much and takes it from the system.
pub const Mutex = struct {
    impl: if (is_windows) win.SRWLOCK else unix.pthread_mutex_t = .{},

    pub fn lock(self: *Mutex) void {
        if (is_windows) win.AcquireSRWLockExclusive(&self.impl) else _ = unix.pthread_mutex_lock(&self.impl);
    }

    pub fn unlock(self: *Mutex) void {
        if (is_windows) win.ReleaseSRWLockExclusive(&self.impl) else _ = unix.pthread_mutex_unlock(&self.impl);
    }
};

/// Lets threads wait under a `Mutex` until another one signals. A wait can
/// end with no signal, so the caller checks its condition in a loop.
pub const Condition = struct {
    impl: if (is_windows) win.CONDITION_VARIABLE else unix.pthread_cond_t = .{},

    pub fn wait(self: *Condition, mutex: *Mutex) void {
        if (is_windows) {
            _ = win.SleepConditionVariableSRW(&self.impl, &mutex.impl, win.INFINITE, 0);
        } else {
            _ = unix.pthread_cond_wait(&self.impl, &mutex.impl);
        }
    }

    /// Waits at most `ms` milliseconds, or until a signal.
    pub fn timedWait(self: *Condition, mutex: *Mutex, ms: u32) void {
        if (is_windows) {
            _ = win.SleepConditionVariableSRW(&self.impl, &mutex.impl, ms, 0);
        } else {
            const until = unix.deadline(ms);
            _ = std.c.pthread_cond_timedwait(&self.impl, &mutex.impl, &until);
        }
    }

    pub fn signal(self: *Condition) void {
        if (is_windows) win.WakeConditionVariable(&self.impl) else _ = unix.pthread_cond_signal(&self.impl);
    }

    pub fn broadcast(self: *Condition) void {
        if (is_windows) win.WakeAllConditionVariable(&self.impl) else _ = unix.pthread_cond_broadcast(&self.impl);
    }
};

pub const ReadError = error{ReadFailed};
pub const WriteError = error{WriteFailed};

/// Reads up to `buf.len` bytes from stdin. Returns 0 at end of input.
pub fn readStdin(buf: []u8) ReadError!usize {
    if (is_windows) {
        const h = win.handle(.stdin) orelse return 0;
        var got: u32 = 0;
        const want = win.piece(buf.len);
        if (win.ReadFile(h, buf.ptr, want, &got, null) == 0) {
            // The app closing its end of the pipe is the normal way to stop.
            if (win.GetLastError() == win.ERROR_BROKEN_PIPE) return 0;
            return error.ReadFailed;
        }
        return got;
    }
    const got = unix.read(0, buf.ptr, buf.len);
    return if (got < 0) error.ReadFailed else @intCast(got);
}

/// Writes all of `bytes` or fails.
pub fn writeAll(s: Stream, bytes: []const u8) WriteError!void {
    var rest = bytes;
    while (rest.len > 0) {
        var put: usize = 0;
        if (is_windows) {
            const h = win.handle(s) orelse return error.WriteFailed;
            var n: u32 = 0;
            const want = win.piece(rest.len);
            if (win.WriteFile(h, rest.ptr, want, &n, null) == 0) return error.WriteFailed;
            put = n;
        } else {
            const n = unix.write(if (s == .stdout) 1 else 2, rest.ptr, rest.len);
            if (n < 0) return error.WriteFailed;
            put = @intCast(n);
        }
        if (put == 0) return error.WriteFailed;
        rest = rest[put..];
    }
}
