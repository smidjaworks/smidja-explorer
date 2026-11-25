//! Hand-written declarations of the C shims (vips_shim.h). Zig never sees a
//! library header. A change to a shim header must be made here too; only the
//! tests check that the two agree.

pub const ok: c_int = 0;
pub const unsupported: c_int = 1;
pub const decode_failed: c_int = 2;
pub const internal: c_int = 3;

pub const format_webp: c_int = 0;
pub const format_jpeg: c_int = 1;

pub const grey_len = 32 * 32;
pub const format_name_len = 16;
pub const meta_value_max = 65536;

pub const LogFn = *const fn (level: c_int, text: [*:0]const u8) callconv(.c) void;

pub extern fn rl_vips_init(threads: c_int, log: LogFn) c_int;
pub extern fn rl_vips_formats() ?[*:0]u8;
pub extern fn rl_thumbnail(
    file: [*]const u8,
    file_len: usize,
    size: c_int,
    quality: c_int,
    format: c_int,
    out: *?[*]u8,
    out_len: *usize,
    orig_w: *c_int,
    orig_h: *c_int,
    source_format: *[format_name_len]u8,
    grey: ?*[grey_len]u8,
    meta: ?*?[*]u8,
    meta_len: ?*usize,
) c_int;
pub extern fn rl_exif_value_length(s: [*:0]const u8) usize;
pub extern fn rl_vips_error() ?[*:0]u8;
pub extern fn rl_vips_free(p: ?*anyopaque) void;
