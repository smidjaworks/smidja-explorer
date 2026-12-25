/* vips_shim.c: see vips_shim.h. File names never reach libvips; it is given
   bytes, so the encoding of a path is not its concern. */
#include "vips_shim.h"

#include <ctype.h>
#include <string.h>
#include <vips/vips.h>

static shim_log_fn log_to;

static void append_field(GString *s, const GLogField *f) {
    if (f->length < 0)
        g_string_append(s, f->value);
    else
        g_string_append_len(s, f->value, f->length);
}

static int log_level(GLogLevelFlags flags) {
    if (flags & (G_LOG_LEVEL_ERROR | G_LOG_LEVEL_CRITICAL)) return SHIM_LOG_ERROR;
    if (flags & G_LOG_LEVEL_WARNING) return SHIM_LOG_WARN;
    if (flags & G_LOG_LEVEL_DEBUG) return SHIM_LOG_DEBUG;
    return SHIM_LOG_INFO;
}

/* GLib's own writer puts info and debug lines on stdout, which carries only
   replies: every line goes to the worker's log instead. GLib's rule of what
   is dropped (G_MESSAGES_DEBUG) still holds. */
static GLogWriterOutput log_writer(GLogLevelFlags flags, const GLogField *fields, gsize n, gpointer unused) {
    (void)unused;
    GString *domain = g_string_new(NULL);
    GString *text = g_string_new(NULL);
    for (gsize i = 0; i < n; i++) {
        if (strcmp(fields[i].key, "GLIB_DOMAIN") == 0) append_field(domain, &fields[i]);
        if (strcmp(fields[i].key, "MESSAGE") == 0) append_field(text, &fields[i]);
    }
    if (!g_log_writer_default_would_drop(flags, domain->len ? domain->str : NULL)) {
        if (domain->len) g_string_prepend(g_string_prepend(text, ": "), domain->str);
        log_to(log_level(flags), text->str);
    }
    g_string_free(domain, TRUE);
    g_string_free(text, TRUE);
    return G_LOG_WRITER_HANDLED;
}

int shim_vips_init(int threads, shim_log_fn log) {
    static gsize once = 0;
    /* GLib takes a writer once per process, before anything is logged. */
    if (g_once_init_enter(&once)) {
        log_to = log;
        g_log_set_writer_func(log_writer, NULL, NULL);
        g_once_init_leave(&once, 1);
    }
    if (VIPS_INIT("smidja-worker")) return SHIM_INTERNAL;
    vips_concurrency_set(threads);
    /* Every request is a different file: a cache of operations only holds
       memory. */
    vips_cache_set_max(0);
    return SHIM_OK;
}

void shim_vips_free(void *p) { g_free(p); }

/* libvips keeps one error buffer for the process, which every thread
   appends to. A call takes what is in it under one lock where it returns,
   and keeps a failure's text for its own thread, so another thread's
   message is never read as this call's and a call starting never wipes
   one a call still running is about to take. */
static GMutex error_lock;
static GPrivate held_error = G_PRIVATE_INIT(g_free);

static char *take_buffer(void) {
    g_mutex_lock(&error_lock);
    char *text = vips_error_buffer_copy();
    vips_error_clear();
    g_mutex_unlock(&error_lock);
    return text;
}

/* A call starts: nothing is held from this thread's call before. */
static void begin_call(void) { g_private_replace(&held_error, NULL); }

/* A call ends with rc: a failure's text is kept for this thread; text a
   loader left behind on a file it still read is dropped. libvips' state
   for this thread, which is not one of its own, is given back. */
static int end_call(int rc) {
    if (rc == SHIM_OK)
        g_free(take_buffer());
    else
        g_private_replace(&held_error, take_buffer());
    vips_thread_shutdown();
    return rc;
}

char *shim_vips_error(void) {
    char *text = g_private_get(&held_error);
    g_private_set(&held_error, NULL);
    if (!text) text = g_strdup("");
    size_t n = strlen(text);
    while (n > 0 && (text[n - 1] == '\n' || text[n - 1] == '\r')) text[--n] = 0;
    return text;
}

/* "jpegload_buffer" gives "jpeg". The AVIF loader is libheif's and is named
   for it; this build of libvips reads no other kind of HEIF. */
static void format_name(const char *loader, char out[SHIM_FORMAT_NAME]) {
    size_t n = 0;
    const char *end = loader ? strstr(loader, "load") : NULL;
    if (end)
        for (const char *p = loader; p < end && n < SHIM_FORMAT_NAME - 1; p++)
            out[n++] = (char)tolower((unsigned char)*p);
    out[n] = 0;
    if (strcmp(out, "heif") == 0) strcpy(out, "avif");
}

/* The size after the orientation tag: tags 5 to 8 turn the image on its side. */
static void oriented_size(VipsImage *im, int *w, int *h) {
    int turned = vips_image_get_orientation(im) >= 5;
    *w = turned ? vips_image_get_height(im) : vips_image_get_width(im);
    *h = turned ? vips_image_get_width(im) : vips_image_get_height(im);
}

/* The value up to its first zero byte as valid UTF-8, what is not becoming
   U+FFFD, and at most SHIM_META_VALUE_MAX bytes, cut at the start of a
   character. It is made valid before it is cut, because a replacement is
   longer than the byte it replaces. Free it with g_free. */
static char *kept_value(const char *value, size_t len, size_t *kept) {
    char *valid = g_utf8_make_valid(value, (gssize)strnlen(value, MIN(len, SHIM_META_VALUE_MAX)));
    size_t n = strlen(valid);
    if (n > SHIM_META_VALUE_MAX) {
        n = SHIM_META_VALUE_MAX;
        while (((unsigned char)valid[n] & 0xC0) == 0x80) n--;
    }
    *kept = n;
    return valid;
}

/* Adds one pair: the prefix and key, then the value as kept_value has it. */
static void meta_add(GString *out, const char *prefix, const char *key, const char *value, size_t len) {
    size_t n = 0;
    char *valid = kept_value(value, len, &n);
    g_string_append(out, prefix);
    g_string_append(out, key);
    g_string_append_c(out, 0);
    g_string_append_len(out, valid, (gssize)n);
    g_string_append_c(out, 0);
    g_free(valid);
}

/* libvips writes an EXIF field as "Canon (Canon, ASCII, 6 components, 6
   bytes)": the value, then in brackets libexif's reading of it and what it
   is. The value alone is kept. Text may hold " (" itself, as in
   "Photoshop 25.1 (Windows)"; libexif reads text as it is written, so the
   cut is where the brackets open on the value again, followed only by the
   format and the counts, which hold no bracket. A number holds no " (", and
   libexif may read it otherwise ("1/100 sec."), so for it the first is the
   cut. */
size_t shim_exif_value_length(const char *s) {
    size_t n = strlen(s);
    const char *first = strstr(s, " (");
    if (!first || s[n - 1] != ')') return n;
    for (const char *open = first; open; open = strstr(open + 1, " (")) {
        size_t len = (size_t)(open - s);
        if (strncmp(open + 2, s, len) != 0) continue;
        const char *rest = open + 2 + len;
        if (*rest == ',' && !strchr(rest, '(')) return len;
    }
    return (size_t)(first - s);
}

/* The part of a field's name after the dash that follows its first skip
   bytes: "exif-ifd0-Make" gives "Make"; NULL when there is none. */
static const char *name_tail(const char *name, size_t skip) {
    const char *dash = strchr(name + skip, '-');
    return dash ? dash + 1 : NULL;
}

/* A field whose value is a string, under prefix and the tail of its name;
   value_length says how much of the string is the value. */
static void meta_string(VipsImage *im, const char *name, size_t skip, const char *prefix,
                        size_t (*value_length)(const char *), GString *out) {
    const char *key = name_tail(name, skip);
    const char *s = NULL;
    if (!key || vips_image_get_string(im, name, &s) || !s) return;
    meta_add(out, prefix, key, s, value_length(s));
}

/* The XMP packet as its text; the IPTC block, which is binary, in base64,
   cut whole before it is encoded. */
static void meta_blob(VipsImage *im, const char *name, GString *out) {
    const void *data = NULL;
    size_t len = 0;
    if (vips_image_get_blob(im, name, &data, &len) || !data || len == 0) return;
    if (strcmp(name, VIPS_META_XMP_NAME) == 0) {
        meta_add(out, "xmp.", "packet", data, len);
        return;
    }
    char *text = g_base64_encode(data, MIN(len, SHIM_META_VALUE_MAX / 4 * 3));
    meta_add(out, "iptc.", "data", text, strlen(text));
    g_free(text);
}

/* An EXIF field: "exif-ifd0-Make" gives "exif.Make". IFD 1 is the embedded
   thumbnail's, which says nothing about the image.

   A PNG text chunk: "png-comment-0-parameters" gives "png.parameters".
   libvips hands the text on as UTF-8: an iTXt chunk, or a tEXt chunk
   holding UTF-8, arrives whole; a letter beyond ASCII in a tEXt chunk
   written in Latin-1, as the PNG standard has it, is already U+FFFD here. */
static void *meta_field(VipsImage *im, const char *name, GValue *value, void *a) {
    (void)value;
    if (g_str_has_prefix(name, "exif-ifd") && !g_str_has_prefix(name, "exif-ifd1-"))
        meta_string(im, name, strlen("exif-ifd"), "exif.", shim_exif_value_length, a);
    else if (strcmp(name, VIPS_META_XMP_NAME) == 0 || strcmp(name, VIPS_META_IPTC_NAME) == 0)
        meta_blob(im, name, a);
    else if (g_str_has_prefix(name, "png-comment-"))
        meta_string(im, name, strlen("png-comment-"), "png.", strlen, a);
    return NULL;
}

/* How long a frame of this delay plays. */
static int shown_ms(int delay) { return delay <= SHIM_DELAY_MIN ? SHIM_DELAY_SHOWN : delay; }

/* The delays of an animation's frames, libvips' own array, and how many
   frames it has; 1 and NULL for a picture without delays, which is none
   (the pages of a TIFF are not frames). */
static int frame_delays(VipsImage *im, int **delays, int *n_delays) {
    int pages = 1;
    *delays = NULL;
    *n_delays = 0;
    if (!vips_image_get_typeof(im, "delay") || vips_image_get_array_int(im, "delay", delays, n_delays)) return 1;
    if (!vips_image_get_typeof(im, VIPS_META_N_PAGES) || vips_image_get_int(im, VIPS_META_N_PAGES, &pages)) return 1;
    return MAX(pages, 1);
}

static void played_of(VipsImage *im, shim_played *played) {
    int *delays, n_delays;
    played->frames = frame_delays(im, &delays, &n_delays);
    played->ms = 0;
    if (played->frames < 2) return;
    for (int i = 0; i < played->frames; i++) played->ms += shown_ms(i < n_delays ? delays[i] : 0);
}

/* Reads only the header, for the size, the loader's name, the frames when
   played is not NULL and, when meta is not NULL, the embedded metadata. */
static int probe_header(const void *file, size_t len, int *w, int *h, char name[SHIM_FORMAT_NAME], GString *meta,
                        shim_played *played) {
    if (!vips_foreign_find_load_buffer(file, len)) return SHIM_UNSUPPORTED;
    VipsImage *im = vips_image_new_from_buffer(file, len, "", NULL);
    if (!im) return SHIM_DECODE_FAILED;
    const char *loader = NULL;
    if (vips_image_get_typeof(im, VIPS_META_LOADER)) vips_image_get_string(im, VIPS_META_LOADER, &loader);
    format_name(loader, name);
    oriented_size(im, w, h);
    if (meta) vips_image_map(im, meta_field, meta);
    if (played) played_of(im, played);
    g_object_unref(im);
    return SHIM_OK;
}

int shim_header(const void *file, size_t file_len, int *width, int *height,
                char source_format[SHIM_FORMAT_NAME], shim_played *played) {
    begin_call();
    int rc = probe_header(file, file_len, width, height, source_format, NULL, played);
    return end_call(rc);
}

/* The thumbnail, its colours in sRGB because the saved image keeps no
   profile. The loaders read a file once, top to bottom, and the thumbnail
   is read twice: its pixels are held in memory. NULL when it fails. */
static VipsImage *shrink(const void *file, size_t len, int size) {
    VipsImage *thumb = NULL;
    if (vips_thumbnail_buffer((void *)file, len, &thumb, size,
                              "height", size, "size", VIPS_SIZE_DOWN,
                              "export_profile", "srgb", NULL))
        return NULL;
    VipsImage *held = vips_image_copy_memory(thumb);
    g_object_unref(thumb);
    return held;
}

/* Puts transparent parts on white. Gives a new reference either way. */
static VipsImage *on_white(VipsImage *in) {
    VipsImage *out = NULL;
    if (!vips_image_hasalpha(in)) {
        g_object_ref(in);
        return in;
    }
    VipsArrayDouble *white = vips_array_double_newv(1, 255.0);
    int failed = vips_flatten(in, &out, "background", white, NULL);
    vips_area_unref(VIPS_AREA(white));
    return failed ? NULL : out;
}

static int write_grey(VipsImage *thumb, unsigned char *grey) {
    VipsImage *t[4] = {NULL, NULL, NULL, NULL};
    int rc = SHIM_DECODE_FAILED;
    size_t n = 0;
    void *px = NULL;
    if (!(t[0] = on_white(thumb))) goto done;
    if (vips_colourspace(t[0], &t[1], VIPS_INTERPRETATION_B_W, NULL)) goto done;
    if (vips_thumbnail_image(t[1], &t[2], SHIM_GREY_SIDE, "height", SHIM_GREY_SIDE, "size", VIPS_SIZE_FORCE, NULL)) goto done;
    if (vips_cast_uchar(t[2], &t[3], NULL)) goto done;
    if (!(px = vips_image_write_to_memory(t[3], &n))) goto done;
    /* One band is asked for; anything else would not be a grey image. */
    if (n == SHIM_GREY_SIDE * SHIM_GREY_SIDE) {
        memcpy(grey, px, n);
        rc = SHIM_OK;
    }
done:
    g_free(px);
    for (int i = 0; i < 4; i++)
        if (t[i]) g_object_unref(t[i]);
    return rc;
}

static int encode(VipsImage *thumb, int quality, int format, void **out, size_t *out_len) {
    int failed;
    if (format == SHIM_FORMAT_JPEG) {
        VipsImage *flat = on_white(thumb);
        if (!flat) return SHIM_INTERNAL;
        failed = vips_jpegsave_buffer(flat, out, out_len, "Q", quality, "keep", VIPS_FOREIGN_KEEP_NONE, NULL);
        g_object_unref(flat);
    } else {
        failed = vips_webpsave_buffer(thumb, out, out_len, "Q", quality, "keep", VIPS_FOREIGN_KEEP_NONE, NULL);
    }
    return failed ? SHIM_INTERNAL : SHIM_OK;
}

/* The pixel work after the header: the thumbnail, the grey image when grey
   is not NULL, the encoded result. */
static int make(const void *file, size_t file_len, int size, int quality, int format,
                void **out, size_t *out_len, unsigned char *grey) {
    VipsImage *thumb = shrink(file, file_len, size);
    if (!thumb) return SHIM_DECODE_FAILED;
    int rc = grey ? write_grey(thumb, grey) : SHIM_OK;
    if (rc == SHIM_OK) rc = encode(thumb, quality, format, out, out_len);
    g_object_unref(thumb);
    return rc;
}

int shim_thumbnail(const void *file, size_t file_len,
                   int size, int quality, int format,
                   void **out, size_t *out_len,
                   int *orig_w, int *orig_h,
                   char source_format[SHIM_FORMAT_NAME],
                   unsigned char *grey,
                   char **meta, size_t *meta_len,
                   shim_played *played) {
    int w = 0, h = 0;
    char name[SHIM_FORMAT_NAME];
    GString *pairs = meta ? g_string_new(NULL) : NULL;
    begin_call();
    int rc = probe_header(file, file_len, &w, &h, name, pairs, played);
    if (rc == SHIM_OK) rc = make(file, file_len, size, quality, format, out, out_len, grey);
    if (rc == SHIM_OK) {
        *orig_w = w;
        *orig_h = h;
        memcpy(source_format, name, SHIM_FORMAT_NAME);
    }
    if (rc == SHIM_OK && pairs) {
        *meta_len = pairs->len;
        *meta = g_string_free(pairs, FALSE);
    } else if (pairs) {
        g_string_free(pairs, TRUE);
    }
    return end_call(rc);
}

/* What the header says of an animation: its frames, one frame's pixels,
   and how many frames from the first the limits allow. */
typedef struct {
    int frames;
    int kept;
    int turned; /* an orientation tag turns or mirrors the picture */
} anim_head;

/* The frames kept: those that start before max_ms has played, max_frames
   at most, two at least, and no more than max_pixels allows. */
static int kept_frames(VipsImage *im, const shim_anim_limits *lim) {
    int *delays, n_delays;
    int frames = frame_delays(im, &delays, &n_delays);
    int kept = 0;
    long long ms = 0;
    while (kept < frames && kept < lim->max_frames && ms < lim->max_ms) {
        ms += shown_ms(kept < n_delays ? delays[kept] : 0);
        kept++;
    }
    kept = MIN(MAX(kept, 2), frames);
    double one = (double)vips_image_get_width(im) * vips_image_get_height(im);
    double fit = lim->max_pixels / MAX(one, 1.0);
    return fit < kept ? (int)fit : kept;
}

static int anim_header(const void *file, size_t len, const shim_anim_limits *lim, anim_head *head, int *w, int *h) {
    if (!vips_foreign_find_load_buffer(file, len)) return SHIM_UNSUPPORTED;
    VipsImage *im = vips_image_new_from_buffer(file, len, "", NULL);
    if (!im) return SHIM_DECODE_FAILED;
    int *delays, n_delays;
    head->frames = frame_delays(im, &delays, &n_delays);
    head->kept = kept_frames(im, lim);
    head->turned = vips_image_get_orientation(im) != 1;
    oriented_size(im, w, h);
    g_object_unref(im);
    return SHIM_OK;
}

/* The first frames of the file, each shrunk as a thumbnail is, one above
   the other as libvips holds an animation, in memory. The frames are not
   turned: a strip turned whole would no longer be frames. */
static VipsImage *shrink_frames(const void *file, size_t len, int size, int frames) {
    VipsImage *thumb = NULL;
    char pages[32];
    g_snprintf(pages, sizeof pages, "n=%d", frames);
    if (vips_thumbnail_buffer((void *)file, len, &thumb, size,
                              "height", size, "size", VIPS_SIZE_DOWN, "no_rotate", TRUE,
                              "option_string", pages, "export_profile", "srgb", NULL))
        return NULL;
    VipsImage *held = vips_image_copy_memory(thumb);
    g_object_unref(thumb);
    return held;
}

/* The first frames of a strip of frames as an animated WebP that loops for
   ever. */
static int encode_frames(VipsImage *strip, int frames, int quality, void **out, size_t *out_len) {
    VipsImage *part = NULL;
    int page = vips_image_get_page_height(strip);
    if (vips_extract_area(strip, &part, 0, 0, vips_image_get_width(strip), page * frames, NULL)) return SHIM_INTERNAL;
    VipsImage *looped = NULL;
    int failed = vips_copy(part, &looped, NULL);
    g_object_unref(part);
    if (failed) return SHIM_INTERNAL;
    vips_image_set_int(looped, VIPS_META_PAGE_HEIGHT, page);
    vips_image_set_int(looped, "loop", 0);
    failed = vips_webpsave_buffer(looped, out, out_len, "Q", quality, "keep", VIPS_FOREIGN_KEEP_NONE, NULL);
    g_object_unref(looped);
    return failed ? SHIM_INTERNAL : SHIM_OK;
}

/* Encodes the strip, with half the frames again while the result is over
   max_bytes. */
static int encode_within(VipsImage *strip, int frames, int quality, size_t max_bytes, void **out, size_t *out_len) {
    for (;; frames /= 2) {
        if (frames < 2) return SHIM_TOO_LARGE;
        int rc = encode_frames(strip, frames, quality, out, out_len);
        if (rc != SHIM_OK || *out_len <= max_bytes) return rc;
        g_free(*out);
        *out = NULL;
    }
}

int shim_animation(const void *file, size_t file_len, int size, int quality,
                   const shim_anim_limits *limits,
                   void **out, size_t *out_len, int *orig_w, int *orig_h) {
    anim_head head;
    int w = 0, h = 0;
    begin_call();
    int rc = anim_header(file, file_len, limits, &head, &w, &h);
    if (rc == SHIM_OK && (head.frames < 2 || head.turned)) rc = SHIM_NO_ANIMATION;
    if (rc == SHIM_OK && head.kept < 2) rc = SHIM_TOO_LARGE;
    if (rc == SHIM_OK) {
        VipsImage *strip = shrink_frames(file, file_len, size, head.kept);
        rc = strip ? encode_within(strip, head.kept, quality, limits->max_bytes, out, out_len) : SHIM_DECODE_FAILED;
        if (strip) g_object_unref(strip);
    }
    if (rc == SHIM_OK) {
        *orig_w = w;
        *orig_h = h;
    }
    return end_call(rc);
}

/* Collects the names of the buffer loaders: "jpeg", "png" and so on. */
static void *add_format(GType type, void *a) {
    GString *list = a;
    const char *nick = vips_nickname_find(type);
    char name[SHIM_FORMAT_NAME];
    if (!nick || !strstr(nick, "load_buffer")) return NULL;
    format_name(nick, name);
    if (!name[0]) return NULL;
    char *quoted = g_strdup_printf("\"%s\"", name);
    if (!strstr(list->str, quoted)) g_string_append_printf(list, "%s%s", list->len > 1 ? "," : "", quoted);
    g_free(quoted);
    return NULL;
}

char *shim_vips_formats(void) {
    GString *list = g_string_new("[");
    vips_type_map_all(g_type_from_name("VipsForeignLoad"), add_format, list);
    g_string_append_c(list, ']');
    return g_string_free(list, FALSE);
}

/* The decoded image upright, in 8-bit sRGB (alpha kept), held in memory so
   each model's input is made from one decode. A picture of more pixels than
   SHIM_WHOLE_PIXELS_MAX is refused from its header. */
static int decode_srgb(const void *file, size_t len, VipsImage **out) {
    VipsImage *t[4] = {NULL, NULL, NULL, NULL};
    int rc = SHIM_DECODE_FAILED;
    if (!vips_foreign_find_load_buffer(file, len)) return SHIM_UNSUPPORTED;
    if (!(t[0] = vips_image_new_from_buffer(file, len, "", NULL))) goto done;
    if ((double)vips_image_get_width(t[0]) * vips_image_get_height(t[0]) > SHIM_WHOLE_PIXELS_MAX) {
        rc = SHIM_TOO_MANY_PIXELS;
        goto done;
    }
    if (vips_autorot(t[0], &t[1], NULL)) goto done;
    /* An embedded profile is honoured; one libvips cannot read falls back
       to the plain conversion. */
    if (!vips_image_get_typeof(t[1], VIPS_META_ICC_NAME) ||
        vips_icc_transform(t[1], &t[2], "srgb", "embedded", TRUE, NULL)) {
        g_free(take_buffer());
        if (vips_colourspace(t[1], &t[2], VIPS_INTERPRETATION_sRGB, NULL)) goto done;
    }
    if (vips_cast_uchar(t[2], &t[3], NULL)) goto done;
    if ((*out = vips_image_copy_memory(t[3]))) rc = SHIM_OK;
done:
    for (int i = 0; i < 4; i++)
        if (t[i]) g_object_unref(t[i]);
    return rc;
}

/* Where a part given as fractions begins and how long it is, in pixels of a
   side of whole: at least one, and inside it. */
static void part_span(double from, double length, int whole, int *start, int *size) {
    int a = CLAMP((int)(from * whole + 0.5), 0, whole - 1);
    int b = CLAMP((int)((from + length) * whole + 0.5), a + 1, whole);
    *start = a;
    *size = b - a;
}

/* The part of the upright picture cut out, shrunk to size and turned.
   NULL when it fails. */
static VipsImage *cut_part(VipsImage *whole, const shim_part *part, int size) {
    VipsImage *t[3] = {NULL, NULL, NULL};
    int x, y, w, h;
    part_span(part->x, part->w, vips_image_get_width(whole), &x, &w);
    part_span(part->y, part->h, vips_image_get_height(whole), &y, &h);
    if (!vips_extract_area(whole, &t[0], x, y, w, h, NULL) &&
        !vips_thumbnail_image(t[0], &t[1], size, "height", size, "size", VIPS_SIZE_DOWN, NULL) &&
        !vips_rot(t[1], &t[2], (VipsAngle)(part->turn & 3), NULL) && t[2])
        g_object_ref(t[2]);
    VipsImage *out = t[2];
    for (int i = 0; i < 3; i++)
        if (t[i]) g_object_unref(t[i]);
    return out;
}

int shim_cut(const void *file, size_t file_len, const shim_part *part,
             int size, int quality, int format,
             void **out, size_t *out_len, int *orig_w, int *orig_h) {
    VipsImage *whole = NULL;
    begin_call();
    int rc = decode_srgb(file, file_len, &whole);
    if (rc == SHIM_OK) {
        VipsImage *cut = cut_part(whole, part, size);
        rc = cut ? encode(cut, quality, format, out, out_len) : SHIM_DECODE_FAILED;
        if (rc == SHIM_OK) {
            *orig_w = vips_image_get_width(whole);
            *orig_h = vips_image_get_height(whole);
        }
        if (cut) g_object_unref(cut);
        g_object_unref(whole);
    }
    return end_call(rc);
}

/* Transparent parts on the spec's colour. Gives a new reference either way. */
static VipsImage *flatten_on(VipsImage *in, const unsigned char rgb[3]) {
    VipsImage *out = NULL;
    if (!vips_image_hasalpha(in)) {
        g_object_ref(in);
        return in;
    }
    VipsArrayDouble *bg = vips_array_double_newv(3, (double)rgb[0], (double)rgb[1], (double)rgb[2]);
    int failed = vips_flatten(in, &out, "background", bg, NULL);
    vips_area_unref(VIPS_AREA(bg));
    return failed ? NULL : out;
}

/* The image made square before it is resized: padded centred on the
   spec's colour (as JoyTag's reference does), or its centre cut out; a
   squash keeps it as it is. */
static int squared(VipsImage *in, const shim_prep *p, VipsImage **out) {
    int w = vips_image_get_width(in), h = vips_image_get_height(in);
    int side = p->fit == SHIM_FIT_PAD ? MAX(w, h) : MIN(w, h);
    if (p->fit == SHIM_FIT_SQUASH || w == h) {
        g_object_ref(in);
        *out = in;
        return 0;
    }
    if (p->fit == SHIM_FIT_CROP) return vips_extract_area(in, out, (w - side) / 2, (h - side) / 2, side, side, NULL);
    VipsArrayDouble *bg = vips_array_double_newv(3, (double)p->pad_rgb[0], (double)p->pad_rgb[1], (double)p->pad_rgb[2]);
    int failed = vips_gravity(in, out, VIPS_COMPASS_DIRECTION_CENTRE, side, side,
                              "extend", VIPS_EXTEND_BACKGROUND, "background", bg, NULL);
    vips_area_unref(VIPS_AREA(bg));
    return failed;
}

/* Resized to exactly size by size with the spec's kernel, with no box
   shrink first (gap 0), as a convolution resize such as Pillow's does. */
static int resized(VipsImage *in, const shim_prep *p, VipsImage **out) {
    double hs = (double)p->size / vips_image_get_width(in), vs = (double)p->size / vips_image_get_height(in);
    VipsKernel k = p->interp == SHIM_INTERP_BICUBIC ? VIPS_KERNEL_CUBIC : VIPS_KERNEL_LINEAR;
    VipsImage *r = NULL;
    if (vips_resize(in, &r, hs, "vscale", vs, "kernel", k, "gap", 0.0, NULL)) return -1;
    /* Rounding may leave a pixel more or less: the edge is copied or cut. */
    int failed = vips_embed(r, out, 0, 0, p->size, p->size, "extend", VIPS_EXTEND_COPY, NULL);
    g_object_unref(r);
    return failed;
}

/* The image's pixels as 8-bit RGB, row by row, into dst: size * size * 3
   bytes, or it is no input. */
static int copy_pixels(VipsImage *in, int size, unsigned char *dst) {
    VipsImage *bytes = NULL;
    size_t n = 0;
    int rc = SHIM_DECODE_FAILED;
    if (vips_cast_uchar(in, &bytes, NULL)) return rc;
    void *px = vips_image_write_to_memory(bytes, &n);
    if (px && n == (size_t)size * size * 3) {
        memcpy(dst, px, n);
        rc = SHIM_OK;
    }
    g_free(px);
    g_object_unref(bytes);
    return rc;
}

static int make_input(VipsImage *rgb, const shim_prep *p, unsigned char *dst) {
    VipsImage *t[3] = {NULL, NULL, NULL};
    int rc = SHIM_DECODE_FAILED;
    if (!(t[0] = flatten_on(rgb, p->pad_rgb))) goto done;
    if (squared(t[0], p, &t[1])) goto done;
    if (resized(t[1], p, &t[2])) goto done;
    rc = copy_pixels(t[2], p->size, dst);
done:
    for (int i = 0; i < 3; i++)
        if (t[i]) g_object_unref(t[i]);
    return rc;
}

int shim_prepare(const void *file, size_t file_len, const shim_prep *specs, int n, unsigned char *const *outs,
                 int *width, int *height) {
    VipsImage *rgb = NULL;
    begin_call();
    int rc = decode_srgb(file, file_len, &rgb);
    if (rc == SHIM_OK) {
        for (int i = 0; i < n && rc == SHIM_OK; i++) rc = make_input(rgb, &specs[i], outs[i]);
        if (rc == SHIM_OK) {
            *width = vips_image_get_width(rgb);
            *height = vips_image_get_height(rgb);
        }
        g_object_unref(rgb);
    }
    return end_call(rc);
}

/* The picture moved by the affine map m (a, b, c, d, tx, ty) into the
   spec's square: each output pixel is read from where the inverse map puts
   it, between the four pixels around that point. */
static int warped(VipsImage *in, const shim_prep *p, const double m[6], VipsImage **out) {
    VipsArrayDouble *bg = vips_array_double_newv(3, (double)p->pad_rgb[0], (double)p->pad_rgb[1], (double)p->pad_rgb[2]);
    VipsArrayInt *area = vips_array_int_newv(4, 0, 0, p->size, p->size);
    int failed = vips_affine(in, out, m[0], m[1], m[2], m[3], "odx", m[4], "ody", m[5], "oarea", area,
                             "interpolate", vips_interpolate_bilinear_static(),
                             "extend", VIPS_EXTEND_BACKGROUND, "background", bg, NULL);
    vips_area_unref(VIPS_AREA(area));
    vips_area_unref(VIPS_AREA(bg));
    return failed;
}

static int warp_input(VipsImage *rgb, const shim_prep *p, const double m[6], unsigned char *dst) {
    VipsImage *flat = flatten_on(rgb, p->pad_rgb), *moved = NULL;
    int rc = SHIM_DECODE_FAILED;
    if (flat && !warped(flat, p, m, &moved)) rc = copy_pixels(moved, p->size, dst);
    if (moved) g_object_unref(moved);
    if (flat) g_object_unref(flat);
    return rc;
}

int shim_prepare_warp(const void *file, size_t file_len, const shim_prep *spec, const double m[6], unsigned char *out,
                      int *width, int *height) {
    VipsImage *rgb = NULL;
    begin_call();
    int rc = decode_srgb(file, file_len, &rgb);
    if (rc == SHIM_OK) {
        rc = warp_input(rgb, spec, m, out);
        if (rc == SHIM_OK) {
            *width = vips_image_get_width(rgb);
            *height = vips_image_get_height(rgb);
        }
        g_object_unref(rgb);
    }
    return end_call(rc);
}
