//! Everything that differs between operating systems: the three standard
//! streams and the process set-up. The rest of the worker goes through this
//! file and never touches a stream itself, so a change in Zig's own I/O
//! library only has to be followed here.
//!
//! Files, locks and the streams are taken straight from the system: on
//! Windows through kernel32, with wide paths that may be longer than 260
//! characters, elsewhere through the C library.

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

    fn handle(s: Stream) ?HANDLE {
        return GetStdHandle(switch (s) {
            .stdin => STD_INPUT_HANDLE,
            .stdout => STD_OUTPUT_HANDLE,
            .stderr => STD_ERROR_HANDLE,
        });
    }
};

/// The same through the C library. Not built on Windows, and not run yet
/// anywhere: Linux is a later phase.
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
        const name = try alloc.dupeZ(u8, path);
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

pub const FileError = error{ NotAbsolute, NotFound, TooBig, ReadFailed, OutOfMemory };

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
