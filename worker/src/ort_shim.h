/* ort_shim.h: plain functions over ONNX Runtime's C API, the only code that
   sees its header. Nothing is linked at build time: Zig loads onnxruntime.dll
   by full path (os.zig) and hands over OrtGetApiBase. Zig declares these by
   hand in shims.zig; keep the two in step. */
#ifndef SHIM_ORT_SHIM_H
#define SHIM_ORT_SHIM_H

#include <stddef.h>
#include <stdint.h>

/* The ONNX Runtime release the header is from; a DLL of another minor
   release is refused (docs/build.md, Pinning). */
#define SHIM_ORT_VERSION "1.32.0"

#define SHIM_ORT_OK 0
#define SHIM_ORT_FAILED 1 /* the runtime's message is in err */
#define SHIM_ORT_NO_API 2 /* the DLL is another release than the header's */
#define SHIM_ORT_NO_PROVIDER 3 /* the CUDA provider could not be appended */

/* Element types, numbered as ONNX numbers them. */
#define SHIM_ORT_FLOAT 1
#define SHIM_ORT_INT8 3
#define SHIM_ORT_INT32 6
#define SHIM_ORT_INT64 7
#define SHIM_ORT_FLOAT16 10

#define SHIM_ORT_NAME 128
#define SHIM_ORT_MAX_RANK 8
/* The most outputs one run reads. */
#define SHIM_ORT_MAX_OUTPUTS 32

/* A path's character: ONNX Runtime's ORTCHAR_T, wchar_t (UTF-16) on Windows
   and char (UTF-8) elsewhere; os.OrtChar in Zig. */
#ifdef _WIN32
#include <wchar.h>
typedef wchar_t shim_ort_char;
#else
typedef char shim_ort_char;
#endif

/* Receives one log line of ONNX Runtime with the worker's level (error 0,
   warn 1, info 2, debug 3). Called on any thread. */
typedef void (*shim_ort_log_fn)(int level, const char *text);

typedef struct shim_ort_session shim_ort_session;

/* One input or output of a session. A dimension that varies is -1. */
typedef struct {
    char name[SHIM_ORT_NAME];
    int elem;
    int rank;
    int64_t dims[SHIM_ORT_MAX_RANK];
} shim_ort_io;

typedef struct {
    int cuda; /* 0: the CPU only, for the worker's tests */
    int device_id;
    size_t gpu_mem_limit; /* bytes; 0 for no cap */
} shim_ort_options;

/* Takes the API from OrtGetApiBase and makes the environment, logging to
   log from verbose (ONNX Runtime's verbose level) or warnings up. version
   receives the DLL's own version; *has_cuda whether it offers the CUDA
   provider. Call once. */
int shim_ort_init(void *get_api_base, shim_ort_log_fn log, int verbose, char version[32], int *has_cuda,
                  char *err, size_t err_len);

/* Opens a session on the model at path. With cuda, the CUDA
   provider must be appended or this fails: no fallback to the CPU. */
int shim_ort_open(const shim_ort_char *path, const shim_ort_options *opts, shim_ort_session **out, char *err, size_t err_len);

void shim_ort_close(shim_ort_session *s);

/* The session's inputs or outputs, at most max of them; *n is how many the
   model has. */
int shim_ort_inputs(shim_ort_session *s, shim_ort_io *out, int max, int *n, char *err, size_t err_len);
int shim_ort_outputs(shim_ort_session *s, shim_ort_io *out, int max, int *n, char *err, size_t err_len);

/* One output of a run: its numbers as float32 whatever its type, in a
   buffer freed with shim_ort_free, and its shape. */
typedef struct {
    float *values;
    int rank;
    int64_t dims[SHIM_ORT_MAX_RANK];
} shim_ort_out;

/* Runs one input tensor and reads the n outputs named, in that order, into
   outs. On failure nothing is left to free. */
int shim_ort_run(shim_ort_session *s, const char *input, int elem, const void *data, size_t bytes,
                 const int64_t *dims, int rank, const char *const *outputs, int n,
                 shim_ort_out *outs, char *err, size_t err_len);

void shim_ort_free(void *p);

#endif
