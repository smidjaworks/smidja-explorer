/* vips_shim.h: plain functions over libvips, the only code that sees its
   headers. Zig declares these by hand in shims.zig; keep the two in step. */
#ifndef RL_VIPS_SHIM_H
#define RL_VIPS_SHIM_H

#include <stddef.h>

/* What a call returns. */
#define RL_OK 0
#define RL_UNSUPPORTED 1 /* no loader knows these bytes */
#define RL_DECODE_FAILED 2 /* a loader knows them and failed */
#define RL_INTERNAL 3 /* libvips could not start, or could not encode */
#define RL_NO_ANIMATION 4 /* one frame, or frames turned by an orientation tag */
#define RL_TOO_LARGE 5 /* an animation of two frames would pass a limit */

#define RL_FORMAT_WEBP 0
#define RL_FORMAT_JPEG 1

#define RL_GREY_SIDE 32
#define RL_FORMAT_NAME 16
/* The longest metadata value kept, in bytes (docs/design/protocol.md). */
#define RL_META_VALUE_MAX 65536

/* The levels of a log line, as the worker's own: error, warn, info, debug. */
#define RL_LOG_ERROR 0
#define RL_LOG_WARN 1
#define RL_LOG_INFO 2
#define RL_LOG_DEBUG 3

/* The frames of an animation and how long they play, in milliseconds: a
   frame whose delay is RL_DELAY_MIN or less plays for RL_DELAY_SHOWN, as a
   browser shows it. A picture that is no animation has 1 frame and 0 ms. */
#define RL_DELAY_MIN 10
#define RL_DELAY_SHOWN 100
typedef struct {
    int frames;
    long long ms;
} rl_played;

/* Receives one log line of libvips or GLib: "VIPS: text". Called on any
   thread. */
typedef void (*rl_log_fn)(int level, const char *text);

/* Starts libvips. threads is how many of its own threads one image may use.
   Every log line of libvips and GLib goes to log, never to stdout or
   stderr; only the first call's log is kept. */
int rl_vips_init(int threads, rl_log_fn log);

/* The formats libvips can load, as a JSON array of lower-case names. Free it
   with rl_vips_free. NULL when out of memory. */
char *rl_vips_formats(void);

/* A thumbnail of a file held in memory, no larger than size on its longest
   side and never enlarged. Also gives the original's size after its
   orientation tag, and the format the bytes really are.

   grey, when not NULL, receives the image reduced to 32 by 32 grey pixels,
   row by row, transparent parts on white.

   meta, when not NULL, receives the embedded metadata as pairs of strings,
   each ending in a zero byte: key, value, key, value. Keys are prefixed by
   origin: "exif.Make", "xmp.packet", "iptc.data" (the block in base64),
   "png.parameters". Values are valid UTF-8, at most RL_META_VALUE_MAX bytes.
   *meta_len is 0 when there is none.

   played, when not NULL, receives the frames and their length (rl_played).

   *out and *meta are freed with rl_vips_free. On failure nothing is returned through
   the pointers. */
int rl_thumbnail(const void *file, size_t file_len,
                 int size, int quality, int format,
                 void **out, size_t *out_len,
                 int *orig_w, int *orig_h,
                 char source_format[RL_FORMAT_NAME],
                 unsigned char *grey,
                 char **meta, size_t *meta_len,
                 rl_played *played);

/* What a file's header says: its size after its orientation tag, the format
   the bytes really are, and its frames. No pixel is decoded. */
int rl_header(const void *file, size_t file_len, int *width, int *height,
              char source_format[RL_FORMAT_NAME], rl_played *played);

/* The limits of one animation. */
typedef struct {
    int max_frames;    /* frames kept, from the first */
    int max_ms;        /* the frames that start before this much has played */
    double max_pixels; /* frames * width * height decoded */
    size_t max_bytes;  /* the encoded result; over it, half the frames */
} rl_anim_limits;

/* The start of an animation held in memory as an animated WebP, each frame
   no larger than size on its longest side and never enlarged, with its own
   delay, looping for ever: the frames the limits allow, two at least.
   RL_NO_ANIMATION for a file of one frame, RL_TOO_LARGE when two frames
   pass a limit. *out is freed with rl_vips_free. */
int rl_animation(const void *file, size_t file_len, int size, int quality,
                 const rl_anim_limits *limits,
                 void **out, size_t *out_len, int *orig_w, int *orig_h);

/* How a non-square image is fitted to a model's square input, and the
   resampling. */
#define RL_FIT_SQUASH 0
#define RL_FIT_CROP 1
#define RL_FIT_PAD 2
#define RL_INTERP_BILINEAR 0
#define RL_INTERP_BICUBIC 1

/* One model's pre-processing up to the pixels: the square side, the fit,
   the resampling and the colour of padding and of transparent parts. */
typedef struct {
    int size;
    int fit;
    int interp;
    unsigned char pad_rgb[3];
} rl_prep;

/* Decodes a file held in memory once and makes each of the n inputs from
   it: specs[i].size squared RGB pixels, 8 bits, row by row, into outs[i]
   (size * size * 3 bytes, the caller's). The orientation tag is applied,
   colours are converted to sRGB, an animation gives its first frame.
   *width and *height receive the picture's size after its orientation tag. */
int rl_prepare(const void *file, size_t file_len, const rl_prep *specs, int n, unsigned char *const *outs,
               int *width, int *height);

/* Decodes a file as rl_prepare does and makes one input from it by an
   affine map instead of a fit: m is a, b, c, d, tx, ty, and a point (x, y)
   of the upright picture lands at (a*x + b*y + tx, c*x + d*y + ty) of the
   spec's size by size square, both counted in pixels from the centre of the
   top left one. Bilinear whatever the spec's resampling; what falls outside
   the picture, and its transparent parts, take the spec's colour. The map
   must not be singular. *width and *height receive the upright picture's
   size, as rl_prepare's. */
int rl_prepare_warp(const void *file, size_t file_len, const rl_prep *spec, const double m[6], unsigned char *out,
                    int *width, int *height);

/* How much of an EXIF field as libvips writes it is the value: "Canon" of
   "Canon (Canon, ASCII, 6 components, 6 bytes)". */
size_t rl_exif_value_length(const char *s);

/* The text libvips gave for this thread's last failed call, taken from
   libvips' one buffer under a lock where that call returned, so it holds
   no other thread's lines; empty when there is none. Reading it gives it
   up. Free it with rl_vips_free. */
char *rl_vips_error(void);

void rl_vips_free(void *p);

#endif
