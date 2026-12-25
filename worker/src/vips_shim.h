/* vips_shim.h: plain functions over libvips, the only code that sees its
   headers. Zig declares these by hand in shims.zig; keep the two in step. */
#ifndef SHIM_VIPS_SHIM_H
#define SHIM_VIPS_SHIM_H

#include <stddef.h>

/* What a call returns. */
#define SHIM_OK 0
#define SHIM_UNSUPPORTED 1 /* no loader knows these bytes */
#define SHIM_DECODE_FAILED 2 /* a loader knows them and failed */
#define SHIM_INTERNAL 3 /* libvips could not start, or could not encode */
#define SHIM_NO_ANIMATION 4 /* one frame, or frames turned by an orientation tag */
#define SHIM_TOO_LARGE 5 /* an animation of two frames would pass a limit */
#define SHIM_TOO_MANY_PIXELS 6 /* a picture over SHIM_WHOLE_PIXELS_MAX */

/* The most pixels, width times height, of a picture decoded whole: for a
   model's input and for a part cut out. It is held in memory at 3 bytes a
   pixel, 4 with transparency, on every decode thread at once, and a file of
   a few MB can say it is any size; its header is asked before a pixel is
   read. 200 million, 600 to 800 MB, is the largest single shot of today's
   cameras (16320 by 12240). A thumbnail is shrunk as it is read and has no
   such limit. */
#define SHIM_WHOLE_PIXELS_MAX 200000000.0

#define SHIM_FORMAT_WEBP 0
#define SHIM_FORMAT_JPEG 1

#define SHIM_GREY_SIDE 32
#define SHIM_FORMAT_NAME 16
/* The longest metadata value kept, in bytes (docs/design/protocol.md). */
#define SHIM_META_VALUE_MAX 65536

/* The levels of a log line, as the worker's own: error, warn, info, debug. */
#define SHIM_LOG_ERROR 0
#define SHIM_LOG_WARN 1
#define SHIM_LOG_INFO 2
#define SHIM_LOG_DEBUG 3

/* The frames of an animation and how long they play, in milliseconds: a
   frame whose delay is SHIM_DELAY_MIN or less plays for SHIM_DELAY_SHOWN, as a
   browser shows it. A picture that is no animation has 1 frame and 0 ms. */
#define SHIM_DELAY_MIN 10
#define SHIM_DELAY_SHOWN 100
typedef struct {
    int frames;
    long long ms;
} shim_played;

/* Receives one log line of libvips or GLib: "VIPS: text". Called on any
   thread. */
typedef void (*shim_log_fn)(int level, const char *text);

/* Starts libvips. threads is how many of its own threads one image may use.
   Every log line of libvips and GLib goes to log, never to stdout or
   stderr; only the first call's log is kept. */
int shim_vips_init(int threads, shim_log_fn log);

/* The formats libvips can load, as a JSON array of lower-case names. Free it
   with shim_vips_free. NULL when out of memory. */
char *shim_vips_formats(void);

/* A thumbnail of a file held in memory, no larger than size on its longest
   side and never enlarged. Also gives the original's size after its
   orientation tag, and the format the bytes really are.

   grey, when not NULL, receives the image reduced to 32 by 32 grey pixels,
   row by row, transparent parts on white.

   meta, when not NULL, receives the embedded metadata as pairs of strings,
   each ending in a zero byte: key, value, key, value. Keys are prefixed by
   origin: "exif.Make", "xmp.packet", "iptc.data" (the block in base64),
   "png.parameters". Values are valid UTF-8, at most SHIM_META_VALUE_MAX bytes.
   *meta_len is 0 when there is none.

   played, when not NULL, receives the frames and their length (shim_played).

   *out and *meta are freed with shim_vips_free. On failure nothing is returned through
   the pointers. */
int shim_thumbnail(const void *file, size_t file_len,
                   int size, int quality, int format,
                   void **out, size_t *out_len,
                   int *orig_w, int *orig_h,
                   char source_format[SHIM_FORMAT_NAME],
                   unsigned char *grey,
                   char **meta, size_t *meta_len,
                   shim_played *played);

/* A part of a picture: x, y, w and h as fractions of the upright picture, and
   the quarter turns clockwise the part is given after it is cut. */
typedef struct {
    double x, y, w, h;
    int turn;
} shim_part;

/* A thumbnail of a part of a file held in memory: the part is cut from the
   whole decoded picture, upright (its orientation tag applied), then shrunk
   to size on its longest side, never enlarged, turned and encoded as
   shim_thumbnail does. The part is at least one pixel and never leaves the
   picture. *orig_w and *orig_h are the whole picture's, upright. *out is
   freed with shim_vips_free. SHIM_TOO_MANY_PIXELS for a picture over
   SHIM_WHOLE_PIXELS_MAX. */
int shim_cut(const void *file, size_t file_len, const shim_part *part,
             int size, int quality, int format,
             void **out, size_t *out_len, int *orig_w, int *orig_h);

/* What a file's header says: its size after its orientation tag, the format
   the bytes really are, and its frames. No pixel is decoded. */
int shim_header(const void *file, size_t file_len, int *width, int *height,
                char source_format[SHIM_FORMAT_NAME], shim_played *played);

/* The limits of one animation. */
typedef struct {
    int max_frames;    /* frames kept, from the first */
    int max_ms;        /* the frames that start before this much has played */
    double max_pixels; /* frames * width * height decoded */
    size_t max_bytes;  /* the encoded result; over it, half the frames */
} shim_anim_limits;

/* The start of an animation held in memory as an animated WebP, each frame
   no larger than size on its longest side and never enlarged, with its own
   delay, looping for ever: the frames the limits allow, two at least.
   SHIM_NO_ANIMATION for a file of one frame, SHIM_TOO_LARGE when two frames
   pass a limit. *out is freed with shim_vips_free. */
int shim_animation(const void *file, size_t file_len, int size, int quality,
                   const shim_anim_limits *limits,
                   void **out, size_t *out_len, int *orig_w, int *orig_h);

/* How a non-square image is fitted to a model's square input, and the
   resampling. */
#define SHIM_FIT_SQUASH 0
#define SHIM_FIT_CROP 1
#define SHIM_FIT_PAD 2
#define SHIM_INTERP_BILINEAR 0
#define SHIM_INTERP_BICUBIC 1

/* One model's pre-processing up to the pixels: the square side, the fit,
   the resampling and the colour of padding and of transparent parts. */
typedef struct {
    int size;
    int fit;
    int interp;
    unsigned char pad_rgb[3];
} shim_prep;

/* Decodes a file held in memory once and makes each of the n inputs from
   it: specs[i].size squared RGB pixels, 8 bits, row by row, into outs[i]
   (size * size * 3 bytes, the caller's). The orientation tag is applied,
   colours are converted to sRGB, an animation gives its first frame.
   *width and *height receive the picture's size after its orientation tag.
   SHIM_TOO_MANY_PIXELS for a picture over SHIM_WHOLE_PIXELS_MAX. */
int shim_prepare(const void *file, size_t file_len, const shim_prep *specs, int n, unsigned char *const *outs,
                 int *width, int *height);

/* Decodes a file as shim_prepare does and makes one input from it by an
   affine map instead of a fit: m is a, b, c, d, tx, ty, and a point (x, y)
   of the upright picture lands at (a*x + b*y + tx, c*x + d*y + ty) of the
   spec's size by size square, both counted in pixels from the centre of the
   top left one. Bilinear whatever the spec's resampling; what falls outside
   the picture, and its transparent parts, take the spec's colour. The map
   must not be singular. *width and *height receive the upright picture's
   size, as shim_prepare's. */
int shim_prepare_warp(const void *file, size_t file_len, const shim_prep *spec, const double m[6], unsigned char *out,
                      int *width, int *height);

/* How much of an EXIF field as libvips writes it is the value: "Canon" of
   "Canon (Canon, ASCII, 6 components, 6 bytes)". */
size_t shim_exif_value_length(const char *s);

/* The text libvips gave for this thread's last failed call, taken from
   libvips' one buffer under a lock where that call returned, so it holds
   no other thread's lines; empty when there is none. Reading it gives it
   up. Free it with shim_vips_free. */
char *shim_vips_error(void);

void shim_vips_free(void *p);

#endif
