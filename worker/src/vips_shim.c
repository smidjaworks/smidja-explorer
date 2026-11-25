/* vips_shim.c: see vips_shim.h. File names never reach libvips; it is given
   bytes, so the encoding of a path is not its concern. */
#include "vips_shim.h"

#include <ctype.h>
#include <string.h>
#include <vips/vips.h>

int rl_vips_init(int threads) {
    if (VIPS_INIT("rlworker")) return RL_INTERNAL;
    vips_concurrency_set(threads);
    /* Every request is a different file: a cache of operations only holds
       memory. */
    vips_cache_set_max(0);
    return RL_OK;
}

void rl_vips_free(void *p) { g_free(p); }

char *rl_vips_error(void) {
    char *text = vips_error_buffer_copy();
    size_t n = strlen(text);
    while (n > 0 && (text[n - 1] == '\n' || text[n - 1] == '\r')) text[--n] = 0;
    return text;
}

/* "jpegload_buffer" gives "jpeg". The AVIF loader is libheif's and is named
   for it; this build of libvips reads no other kind of HEIF. */
static void format_name(const char *loader, char out[RL_FORMAT_NAME]) {
    size_t n = 0;
    const char *end = loader ? strstr(loader, "load") : NULL;
    if (end)
        for (const char *p = loader; p < end && n < RL_FORMAT_NAME - 1; p++)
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

/* How much of a value is kept: up to its first zero byte, cut to
   RL_META_VALUE_MAX bytes back to the start of a character. */
static size_t kept_length(const char *value, size_t len) {
    len = strnlen(value, len);
    if (len <= RL_META_VALUE_MAX) return len;
    len = RL_META_VALUE_MAX;
    while (len > 0 && ((unsigned char)value[len] & 0xC0) == 0x80) len--;
    return len;
}

/* Adds one pair, the value as valid UTF-8: what is not becomes U+FFFD. */
static void meta_add(GString *out, const char *prefix, const char *key, const char *value, size_t len) {
    char *valid = g_utf8_make_valid(value, (gssize)kept_length(value, len));
    g_string_append(out, prefix);
    g_string_append(out, key);
    g_string_append_c(out, 0);
    g_string_append(out, valid);
    g_string_append_c(out, 0);
    g_free(valid);
}

/* libvips writes an EXIF field as "Canon (Canon, ASCII, 6 components, 6
   bytes)": the value, then in brackets libexif's reading of it and what it
   is. The value alone is kept. Text may hold " (" itself, as in
   "Photoshop 25.1 (Windows)"; libexif reads text as it is written, so the
   cut is where the brackets open on the value again. A number holds no
   " (", so for it the first is the cut. */
static size_t exif_value_length(const char *s) {
    size_t n = strlen(s);
    const char *first = strstr(s, " (");
    if (!first || n == 0 || s[n - 1] != ')') return n;
    for (const char *open = first; open; open = strstr(open + 1, " (")) {
        size_t len = (size_t)(open - s);
        if (strncmp(open + 2, s, len) == 0 && open[2 + len] == ',') return len;
    }
    return (size_t)(first - s);
}

/* An EXIF field: "exif-ifd0-Make" gives "exif.Make". IFD 1 is the embedded
   thumbnail's, which says nothing about the image. */
static void meta_exif(VipsImage *im, const char *name, GString *out) {
    const char *tag = strchr(name + strlen("exif-ifd"), '-');
    const char *s = NULL;
    if (!tag || g_str_has_prefix(name, "exif-ifd1-")) return;
    if (vips_image_get_string(im, name, &s) || !s) return;
    meta_add(out, "exif.", tag + 1, s, exif_value_length(s));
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
    char *text = g_base64_encode(data, MIN(len, RL_META_VALUE_MAX / 4 * 3));
    meta_add(out, "iptc.", "data", text, strlen(text));
    g_free(text);
}

/* A PNG text chunk: "png-comment-0-parameters" gives "png.parameters".
   libvips hands the text on as UTF-8: an iTXt chunk, or a tEXt chunk
   holding UTF-8, arrives whole; a letter beyond ASCII in a tEXt chunk
   written in Latin-1, as the PNG standard has it, is already U+FFFD here. */
static void meta_png(VipsImage *im, const char *name, GString *out) {
    const char *key = strchr(name + strlen("png-comment-"), '-');
    const char *s = NULL;
    if (!key || vips_image_get_string(im, name, &s) || !s) return;
    meta_add(out, "png.", key + 1, s, strlen(s));
}

static void *meta_field(VipsImage *im, const char *name, GValue *value, void *a) {
    (void)value;
    if (g_str_has_prefix(name, "exif-ifd"))
        meta_exif(im, name, a);
    else if (strcmp(name, VIPS_META_XMP_NAME) == 0 || strcmp(name, VIPS_META_IPTC_NAME) == 0)
        meta_blob(im, name, a);
    else if (g_str_has_prefix(name, "png-comment-"))
        meta_png(im, name, a);
    return NULL;
}

/* Reads only the header, for the size, the loader's name and, when meta is
   not NULL, the embedded metadata. */
static int probe_header(const void *file, size_t len, int *w, int *h, char name[RL_FORMAT_NAME], GString *meta) {
    if (!vips_foreign_find_load_buffer(file, len)) return RL_UNSUPPORTED;
    VipsImage *im = vips_image_new_from_buffer(file, len, "", NULL);
    if (!im) return RL_DECODE_FAILED;
    const char *loader = NULL;
    if (vips_image_get_typeof(im, VIPS_META_LOADER)) vips_image_get_string(im, VIPS_META_LOADER, &loader);
    format_name(loader, name);
    oriented_size(im, w, h);
    if (meta) vips_image_map(im, meta_field, meta);
    g_object_unref(im);
    return RL_OK;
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
    int rc = RL_DECODE_FAILED;
    size_t n = 0;
    void *px = NULL;
    if (!(t[0] = on_white(thumb))) goto done;
    if (vips_colourspace(t[0], &t[1], VIPS_INTERPRETATION_B_W, NULL)) goto done;
    if (vips_thumbnail_image(t[1], &t[2], RL_GREY_SIDE, "height", RL_GREY_SIDE, "size", VIPS_SIZE_FORCE, NULL)) goto done;
    if (vips_cast_uchar(t[2], &t[3], NULL)) goto done;
    if (!(px = vips_image_write_to_memory(t[3], &n))) goto done;
    /* One band is asked for; anything else would not be a grey image. */
    if (n == RL_GREY_SIDE * RL_GREY_SIDE) {
        memcpy(grey, px, n);
        rc = RL_OK;
    }
done:
    g_free(px);
    for (int i = 0; i < 4; i++)
        if (t[i]) g_object_unref(t[i]);
    return rc;
}

static int encode(VipsImage *thumb, int quality, int format, void **out, size_t *out_len) {
    int failed;
    if (format == RL_FORMAT_JPEG) {
        VipsImage *flat = on_white(thumb);
        if (!flat) return RL_INTERNAL;
        failed = vips_jpegsave_buffer(flat, out, out_len, "Q", quality, "keep", VIPS_FOREIGN_KEEP_NONE, NULL);
        g_object_unref(flat);
    } else {
        failed = vips_webpsave_buffer(thumb, out, out_len, "Q", quality, "keep", VIPS_FOREIGN_KEEP_NONE, NULL);
    }
    return failed ? RL_INTERNAL : RL_OK;
}

int rl_thumbnail(const void *file, size_t file_len,
                 int size, int quality, int format,
                 void **out, size_t *out_len,
                 int *orig_w, int *orig_h,
                 char source_format[RL_FORMAT_NAME],
                 unsigned char *grey,
                 char **meta, size_t *meta_len) {
    VipsImage *thumb = NULL;
    void *data = NULL;
    size_t data_len = 0;
    int w = 0, h = 0;
    char name[RL_FORMAT_NAME];
    GString *pairs = meta ? g_string_new(NULL) : NULL;

    /* A loader can leave text behind on a file it still managed to read. */
    vips_error_clear();
    int rc = probe_header(file, file_len, &w, &h, name, pairs);
    if (rc != RL_OK) goto done;
    /* Colours go to sRGB here, because the saved image keeps no profile. */
    if (vips_thumbnail_buffer((void *)file, file_len, &thumb, size,
                              "height", size, "size", VIPS_SIZE_DOWN,
                              "export_profile", "srgb", NULL)) {
        rc = RL_DECODE_FAILED;
        goto done;
    }
    /* The loaders read a file once, top to bottom, and the thumbnail is read
       twice below: hold its pixels in memory. */
    VipsImage *held = vips_image_copy_memory(thumb);
    if (!held) {
        rc = RL_DECODE_FAILED;
        goto done;
    }
    g_object_unref(thumb);
    thumb = held;
    if (grey && (rc = write_grey(thumb, grey)) != RL_OK) goto done;
    if ((rc = encode(thumb, quality, format, &data, &data_len)) != RL_OK) goto done;
    *out = data;
    *out_len = data_len;
    *orig_w = w;
    *orig_h = h;
    memcpy(source_format, name, RL_FORMAT_NAME);
    if (pairs) {
        *meta_len = pairs->len;
        *meta = g_string_free(pairs, FALSE);
        pairs = NULL;
    }
done:
    if (pairs) g_string_free(pairs, TRUE);
    if (thumb) g_object_unref(thumb);
    /* Pool threads are not libvips' own: give back what it kept for this one. */
    vips_thread_shutdown();
    return rc;
}

/* Collects the names of the buffer loaders: "jpeg", "png" and so on. */
static void *add_format(GType type, void *a) {
    GString *list = a;
    const char *nick = vips_nickname_find(type);
    char name[RL_FORMAT_NAME];
    if (!nick || !strstr(nick, "load_buffer")) return NULL;
    format_name(nick, name);
    if (!name[0]) return NULL;
    char *quoted = g_strdup_printf("\"%s\"", name);
    if (!strstr(list->str, quoted)) g_string_append_printf(list, "%s%s", list->len > 1 ? "," : "", quoted);
    g_free(quoted);
    return NULL;
}

char *rl_vips_formats(void) {
    GString *list = g_string_new("[");
    vips_type_map_all(g_type_from_name("VipsForeignLoad"), add_format, list);
    g_string_append_c(list, ']');
    return g_string_free(list, FALSE);
}
