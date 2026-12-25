//! Hand-written declarations of the C shims (vips_shim.h, ort_shim.h). Zig
//! never sees a library header. A change to a shim header must be made here
//! too; only the tests check that the two agree.

const os = @import("os.zig");

pub const ok: c_int = 0;
pub const unsupported: c_int = 1;
pub const decode_failed: c_int = 2;
pub const internal: c_int = 3;
pub const no_animation: c_int = 4;
pub const too_large: c_int = 5;
pub const too_many_pixels: c_int = 6;

/// SHIM_WHOLE_PIXELS_MAX: the most pixels of a picture decoded whole.
pub const whole_pixels_max = 200_000_000;

pub const format_webp: c_int = 0;
pub const format_jpeg: c_int = 1;

pub const grey_len = 32 * 32;
pub const format_name_len = 16;
pub const meta_value_max = 65536;

pub const LogFn = *const fn (level: c_int, text: [*:0]const u8) callconv(.c) void;

pub extern fn shim_vips_init(threads: c_int, log: LogFn) c_int;
pub extern fn shim_vips_formats() ?[*:0]u8;
pub extern fn shim_thumbnail(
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
    played: ?*Played,
) c_int;

/// shim_part: a part of the upright picture as fractions of it, and the
/// quarter turns clockwise it is given.
pub const Part = extern struct { x: f64, y: f64, w: f64, h: f64, turn: c_int };

pub extern fn shim_cut(
    file: [*]const u8,
    file_len: usize,
    part: *const Part,
    size: c_int,
    quality: c_int,
    format: c_int,
    out: *?[*]u8,
    out_len: *usize,
    orig_w: *c_int,
    orig_h: *c_int,
) c_int;

/// shim_played: the frames of an animation and how long they play; 1 frame
/// and 0 ms for a picture that is none.
pub const Played = extern struct {
    frames: c_int = 1,
    ms: c_longlong = 0,
};

/// shim_anim_limits.
pub const AnimLimits = extern struct {
    max_frames: c_int,
    max_ms: c_int,
    max_pixels: f64,
    max_bytes: usize,
};

pub extern fn shim_header(file: [*]const u8, file_len: usize, width: *c_int, height: *c_int, source_format: *[format_name_len]u8, played: *Played) c_int;
pub extern fn shim_animation(
    file: [*]const u8,
    file_len: usize,
    size: c_int,
    quality: c_int,
    limits: *const AnimLimits,
    out: *?[*]u8,
    out_len: *usize,
    orig_w: *c_int,
    orig_h: *c_int,
) c_int;
pub const fit_squash: c_int = 0;
pub const fit_crop: c_int = 1;
pub const fit_pad: c_int = 2;
pub const interp_bilinear: c_int = 0;
pub const interp_bicubic: c_int = 1;

pub const Prep = extern struct {
    size: c_int,
    fit: c_int,
    interp: c_int,
    pad_rgb: [3]u8,
};

pub extern fn shim_prepare(file: [*]const u8, file_len: usize, specs: [*]const Prep, n: c_int, outs: [*]const [*]u8, width: *c_int, height: *c_int) c_int;
pub extern fn shim_prepare_warp(file: [*]const u8, file_len: usize, spec: *const Prep, m: *const [6]f64, out: [*]u8, width: *c_int, height: *c_int) c_int;
pub extern fn shim_exif_value_length(s: [*:0]const u8) usize;
pub extern fn shim_vips_error() ?[*:0]u8;
pub extern fn shim_vips_free(p: ?*anyopaque) void;

/// ort_shim.h.
pub const ort = struct {
    /// SHIM_ORT_VERSION: the release of the header the shim is built with.
    pub const version = "1.32.0";

    pub const ok: c_int = 0;
    pub const failed: c_int = 1;
    pub const no_api: c_int = 2;
    pub const no_provider: c_int = 3;

    pub const float: c_int = 1;
    pub const int8: c_int = 3;
    pub const int32: c_int = 6;
    pub const int64: c_int = 7;
    pub const float16: c_int = 10;

    pub const max_rank = 8;
    pub const max_outputs = 32;

    pub const Session = opaque {};

    pub const Io = extern struct {
        name: [128]u8,
        elem: c_int,
        rank: c_int,
        dims: [max_rank]i64,
    };

    /// One output of a run; `values` is freed with `shim_ort_free`.
    pub const Out = extern struct {
        values: ?[*]f32,
        rank: c_int,
        dims: [max_rank]i64,
    };

    pub const Options = extern struct {
        cuda: c_int,
        device_id: c_int,
        gpu_mem_limit: usize,
    };

    pub extern fn shim_ort_init(get_api_base: *anyopaque, log: LogFn, verbose: c_int, version: *[32]u8, has_cuda: *c_int, err: [*]u8, err_len: usize) c_int;
    pub extern fn shim_ort_open(path: [*:0]const os.OrtChar, opts: *const Options, out: *?*Session, err: [*]u8, err_len: usize) c_int;
    pub extern fn shim_ort_close(s: *Session) void;
    pub extern fn shim_ort_inputs(s: *Session, out: [*]Io, max: c_int, n: *c_int, err: [*]u8, err_len: usize) c_int;
    pub extern fn shim_ort_outputs(s: *Session, out: [*]Io, max: c_int, n: *c_int, err: [*]u8, err_len: usize) c_int;
    pub extern fn shim_ort_run(
        s: *Session,
        input: [*:0]const u8,
        elem: c_int,
        data: [*]const u8,
        bytes: usize,
        dims: [*]const i64,
        rank: c_int,
        outputs: [*]const [*:0]const u8,
        n: c_int,
        outs: [*]Out,
        err: [*]u8,
        err_len: usize,
    ) c_int;
    pub extern fn shim_ort_free(p: ?*anyopaque) void;
};
