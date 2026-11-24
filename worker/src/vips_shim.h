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

#define RL_FORMAT_WEBP 0
#define RL_FORMAT_JPEG 1

#define RL_GREY_SIDE 32
#define RL_FORMAT_NAME 16
/* The longest metadata value kept, in bytes (docs/design/protocol.md). */
#define RL_META_VALUE_MAX 65536

/* Starts libvips. threads is how many of its own threads one image may use. */
int rl_vips_init(int threads);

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

   *out and *meta are freed with rl_vips_free. On failure nothing is returned through
   the pointers. */
int rl_thumbnail(const void *file, size_t file_len,
                 int size, int quality, int format,
                 void **out, size_t *out_len,
                 int *orig_w, int *orig_h,
                 char source_format[RL_FORMAT_NAME],
                 unsigned char *grey,
                 char **meta, size_t *meta_len);

/* libvips' error text since the last call, and clears it. Free it with
   rl_vips_free. The buffer is one for the process, so with several threads
   failing at once a text can hold another thread's lines too. */
char *rl_vips_error(void);

void rl_vips_free(void *p);

#endif
