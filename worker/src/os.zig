//! Everything that differs between operating systems: the three standard
//! streams and the process set-up. The rest of the worker goes through this
//! file and never touches a stream itself, so a change in Zig's own I/O
//! library only has to be followed here.
//!
//! Files are opened through the standard library, which turns a UTF-8 path
//! into the wide form Windows wants and reaches paths longer than 260
//! characters.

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

    fn handle(s: Stream) ?HANDLE {
        return GetStdHandle(switch (s) {
            .stdin => STD_INPUT_HANDLE,
            .stdout => STD_OUTPUT_HANDLE,
            .stderr => STD_ERROR_HANDLE,
        });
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
/// character. A file larger than `max_bytes` is refused before it is read.
pub fn readFile(alloc: std.mem.Allocator, path: []const u8, max_bytes: u64) FileError![]u8 {
    if (!std.fs.path.isAbsolute(path)) return error.NotAbsolute;
    const file = std.fs.openFileAbsolute(path, .{}) catch |err| return switch (err) {
        error.FileNotFound => error.NotFound,
        else => error.ReadFailed,
    };
    defer file.close();
    const size = (file.stat() catch return error.ReadFailed).size;
    if (size > max_bytes) return error.TooBig;
    const buf = try alloc.alloc(u8, @intCast(size));
    errdefer alloc.free(buf);
    const got = file.readAll(buf) catch return error.ReadFailed;
    return buf[0..got];
}

pub const ReadError = error{ReadFailed};
pub const WriteError = error{WriteFailed};

/// Reads up to `buf.len` bytes from stdin. Returns 0 at end of input.
pub fn readStdin(buf: []u8) ReadError!usize {
    if (is_windows) {
        const h = win.handle(.stdin) orelse return 0;
        var got: u32 = 0;
        const want: u32 = @intCast(@min(buf.len, 1 << 20));
        if (win.ReadFile(h, buf.ptr, want, &got, null) == 0) {
            // The app closing its end of the pipe is the normal way to stop.
            if (win.GetLastError() == win.ERROR_BROKEN_PIPE) return 0;
            return error.ReadFailed;
        }
        return got;
    }
    return std.posix.read(0, buf) catch error.ReadFailed;
}

/// Writes all of `bytes` or fails.
pub fn writeAll(s: Stream, bytes: []const u8) WriteError!void {
    var rest = bytes;
    while (rest.len > 0) {
        var put: usize = 0;
        if (is_windows) {
            const h = win.handle(s) orelse return error.WriteFailed;
            var n: u32 = 0;
            const want: u32 = @intCast(@min(rest.len, 1 << 20));
            if (win.WriteFile(h, rest.ptr, want, &n, null) == 0) return error.WriteFailed;
            put = n;
        } else {
            const fd: std.posix.fd_t = if (s == .stdout) 1 else 2;
            put = std.posix.write(fd, rest) catch return error.WriteFailed;
        }
        if (put == 0) return error.WriteFailed;
        rest = rest[put..];
    }
}
