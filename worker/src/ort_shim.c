/* ort_shim.c: see ort_shim.h. The session options are those of ADR 0047 §13:
   the CUDA provider with cuDNN's heuristic search, TF32 off, an arena that
   grows by what is asked, and a memory cap when one is given. */
#include "ort_shim.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "onnxruntime_c_api.h"

_Static_assert(ORT_API_VERSION == 32, "RL_ORT_VERSION names another release than the header");

struct rl_ort_session {
    OrtSession *session;
};

typedef const OrtApiBase *(ORT_API_CALL *get_api_base_fn)(void);

static const OrtApi *ort;
static OrtEnv *env;
static rl_ort_log_fn log_to;

/* Copies the status's message into err and releases it. */
static int failed(OrtStatus *st, char *err, size_t err_len) {
    if (!st) return RL_ORT_OK;
    snprintf(err, err_len, "%s", ort->GetErrorMessage(st));
    ort->ReleaseStatus(st);
    return RL_ORT_FAILED;
}

#define TRY(call)                                      \
    do {                                               \
        int rc_ = failed((call), err, err_len);        \
        if (rc_ != RL_ORT_OK) return rc_;              \
    } while (0)

static void ORT_API_CALL log_line(void *param, OrtLoggingLevel severity, const char *category, const char *logid,
                                  const char *where, const char *message) {
    (void)param, (void)category, (void)logid, (void)where;
    int level = severity >= ORT_LOGGING_LEVEL_ERROR ? 0 : severity == ORT_LOGGING_LEVEL_WARNING ? 1
                                                     : severity == ORT_LOGGING_LEVEL_INFO      ? 2
                                                                                               : 3;
    char line[2048];
    snprintf(line, sizeof line, "onnxruntime: %s", message);
    log_to(level, line);
}

static int find_cuda(int *has_cuda, char *err, size_t err_len) {
    char **names = NULL;
    int n = 0;
    TRY(ort->GetAvailableProviders(&names, &n));
    *has_cuda = 0;
    for (int i = 0; i < n; i++)
        if (strcmp(names[i], "CUDAExecutionProvider") == 0) *has_cuda = 1;
    ort->ReleaseAvailableProviders(names, n);
    return RL_ORT_OK;
}

/* Whether two versions are of one minor release: "1.32.0" and "1.32.1". */
static int same_release(const char *a, const char *b) {
    const char *dot = strchr(b, '.');
    dot = dot ? strchr(dot + 1, '.') : NULL;
    size_t n = dot ? (size_t)(dot - b) + 1 : strlen(b);
    return strncmp(a, b, n) == 0;
}

int rl_ort_init(void *get_api_base, rl_ort_log_fn log, int verbose, char version[32], int *has_cuda,
                char *err, size_t err_len) {
    const OrtApiBase *base = ((get_api_base_fn)get_api_base)();
    snprintf(version, 32, "%s", base->GetVersionString());
    ort = same_release(version, RL_ORT_VERSION) ? base->GetApi(ORT_API_VERSION) : NULL;
    if (!ort) {
        snprintf(err, err_len, "onnxruntime.dll is %s", version);
        return RL_ORT_NO_API;
    }
    log_to = log;
    OrtLoggingLevel level = verbose ? ORT_LOGGING_LEVEL_VERBOSE : ORT_LOGGING_LEVEL_WARNING;
    TRY(ort->CreateEnvWithCustomLogger(log_line, NULL, level, "smidja-worker", &env));
    return find_cuda(has_cuda, err, err_len);
}

/* The CUDA provider's options as ADR 0047 §13 has them. */
static int cuda_options(OrtCUDAProviderOptionsV2 *co, const rl_ort_options *opts, char *err, size_t err_len) {
    char device[16], limit[32];
    snprintf(device, sizeof device, "%d", opts->device_id);
    snprintf(limit, sizeof limit, "%zu", opts->gpu_mem_limit);
    const char *keys[] = {"device_id", "cudnn_conv_algo_search", "use_tf32", "arena_extend_strategy", "gpu_mem_limit"};
    const char *values[] = {device, "HEURISTIC", "0", "kSameAsRequested", limit};
    size_t n = opts->gpu_mem_limit > 0 ? 5 : 4;
    return failed(ort->UpdateCUDAProviderOptions(co, keys, values, n), err, err_len);
}

static int append_cuda(OrtSessionOptions *so, const rl_ort_options *opts, char *err, size_t err_len) {
    OrtCUDAProviderOptionsV2 *co = NULL;
    TRY(ort->CreateCUDAProviderOptions(&co));
    int rc = cuda_options(co, opts, err, err_len);
    if (rc == RL_ORT_OK) rc = failed(ort->SessionOptionsAppendExecutionProvider_CUDA_V2(so, co), err, err_len);
    ort->ReleaseCUDAProviderOptions(co);
    return rc;
}

int rl_ort_open(const uint16_t *path, const rl_ort_options *opts, rl_ort_session **out, char *err, size_t err_len) {
    OrtSessionOptions *so = NULL;
    TRY(ort->CreateSessionOptions(&so));
    OrtSession *session = NULL;
    int rc = opts->cuda && append_cuda(so, opts, err, err_len) != RL_ORT_OK ? RL_ORT_NO_PROVIDER : RL_ORT_OK;
    if (rc == RL_ORT_OK) rc = failed(ort->CreateSession(env, (const ORTCHAR_T *)path, so, &session), err, err_len);
    ort->ReleaseSessionOptions(so);
    if (rc != RL_ORT_OK) return rc;
    *out = calloc(1, sizeof **out);
    if (!*out) {
        ort->ReleaseSession(session);
        snprintf(err, err_len, "out of memory");
        return RL_ORT_FAILED;
    }
    (*out)->session = session;
    return RL_ORT_OK;
}

void rl_ort_close(rl_ort_session *s) {
    if (!s) return;
    ort->ReleaseSession(s->session);
    free(s);
}

/* The element type and shape of a type info. */
static int read_type(OrtTypeInfo *ti, rl_ort_io *io, char *err, size_t err_len) {
    const OrtTensorTypeAndShapeInfo *ts = NULL;
    ONNXTensorElementDataType elem;
    size_t rank = 0;
    TRY(ort->CastTypeInfoToTensorInfo(ti, &ts));
    if (!ts) {
        snprintf(err, err_len, "%s is not a tensor", io->name);
        return RL_ORT_FAILED;
    }
    TRY(ort->GetTensorElementType(ts, &elem));
    TRY(ort->GetDimensionsCount(ts, &rank));
    if (rank > RL_ORT_MAX_RANK) {
        snprintf(err, err_len, "%s has %zu dimensions", io->name, rank);
        return RL_ORT_FAILED;
    }
    TRY(ort->GetDimensions(ts, io->dims, rank));
    io->elem = (int)elem;
    io->rank = (int)rank;
    return RL_ORT_OK;
}

typedef OrtStatus *(ORT_API_CALL *name_fn)(const OrtSession *, size_t, OrtAllocator *, char **);
typedef OrtStatus *(ORT_API_CALL *type_fn)(const OrtSession *, size_t, OrtTypeInfo **);

/* One input or output: its name, then its type. */
static int read_io(rl_ort_session *s, size_t i, name_fn get_name, type_fn get_type, rl_ort_io *io, char *err,
                   size_t err_len) {
    OrtAllocator *alloc = NULL;
    char *name = NULL;
    OrtTypeInfo *ti = NULL;
    TRY(ort->GetAllocatorWithDefaultOptions(&alloc));
    TRY(get_name(s->session, i, alloc, &name));
    snprintf(io->name, RL_ORT_NAME, "%s", name);
    alloc->Free(alloc, name);
    TRY(get_type(s->session, i, &ti));
    int rc = read_type(ti, io, err, err_len);
    ort->ReleaseTypeInfo(ti);
    return rc;
}

static int list_io(rl_ort_session *s, int outputs, rl_ort_io *out, int max, int *n, char *err, size_t err_len) {
    size_t count = 0;
    TRY(outputs ? ort->SessionGetOutputCount(s->session, &count) : ort->SessionGetInputCount(s->session, &count));
    *n = (int)count;
    for (size_t i = 0; i < count && (int)i < max; i++) {
        int rc = outputs ? read_io(s, i, ort->SessionGetOutputName, ort->SessionGetOutputTypeInfo, &out[i], err, err_len)
                         : read_io(s, i, ort->SessionGetInputName, ort->SessionGetInputTypeInfo, &out[i], err, err_len);
        if (rc != RL_ORT_OK) return rc;
    }
    return RL_ORT_OK;
}

int rl_ort_inputs(rl_ort_session *s, rl_ort_io *out, int max, int *n, char *err, size_t err_len) {
    return list_io(s, 0, out, max, n, err, err_len);
}

int rl_ort_outputs(rl_ort_session *s, rl_ort_io *out, int max, int *n, char *err, size_t err_len) {
    return list_io(s, 1, out, max, n, err, err_len);
}

static float half_to_float(uint16_t h) {
    uint32_t sign = (uint32_t)(h & 0x8000) << 16, exp = (h >> 10) & 0x1f, mant = h & 0x3ff, x;
    if (exp == 0) {
        float v = (float)mant / 16777216.0f;
        return sign ? -v : v;
    }
    x = exp == 31 ? sign | 0x7f800000 | (mant << 13) : sign | ((exp - 15 + 127) << 23) | (mant << 13);
    float f;
    memcpy(&f, &x, 4);
    return f;
}

/* The output's shape and its numbers as float32, in a new buffer. */
static int copy_output(OrtValue *v, rl_ort_out *out, char *err, size_t err_len) {
    OrtTensorTypeAndShapeInfo *ts = NULL;
    ONNXTensorElementDataType elem;
    size_t nd = 0, count = 0;
    void *data = NULL;
    TRY(ort->GetTensorTypeAndShape(v, &ts));
    int rc = failed(ort->GetTensorElementType(ts, &elem), err, err_len);
    if (rc == RL_ORT_OK) rc = failed(ort->GetDimensionsCount(ts, &nd), err, err_len);
    if (rc == RL_ORT_OK && nd > RL_ORT_MAX_RANK) rc = failed(ort->CreateStatus(ORT_FAIL, "output rank too high"), err, err_len);
    if (rc == RL_ORT_OK) rc = failed(ort->GetDimensions(ts, out->dims, nd), err, err_len);
    if (rc == RL_ORT_OK) rc = failed(ort->GetTensorShapeElementCount(ts, &count), err, err_len);
    ort->ReleaseTensorTypeAndShapeInfo(ts);
    if (rc != RL_ORT_OK) return rc;
    if (elem != ONNX_TENSOR_ELEMENT_DATA_TYPE_FLOAT && elem != ONNX_TENSOR_ELEMENT_DATA_TYPE_FLOAT16) {
        snprintf(err, err_len, "the output is of type %d; only float and float16 are read", (int)elem);
        return RL_ORT_FAILED;
    }
    TRY(ort->GetTensorMutableData(v, &data));
    float *values = malloc(count ? count * sizeof(float) : 1);
    if (!values) return failed(ort->CreateStatus(ORT_FAIL, "out of memory"), err, err_len);
    for (size_t i = 0; i < count; i++)
        values[i] = elem == ONNX_TENSOR_ELEMENT_DATA_TYPE_FLOAT ? ((const float *)data)[i] : half_to_float(((const uint16_t *)data)[i]);
    out->values = values;
    out->rank = (int)nd;
    return RL_ORT_OK;
}

/* Copies each result out and releases it; after a failure the copies made
   so far are freed. */
static int copy_outputs(OrtValue **results, int n, rl_ort_out *outs, char *err, size_t err_len) {
    int rc = RL_ORT_OK;
    for (int i = 0; i < n; i++) {
        outs[i].values = NULL;
        if (rc == RL_ORT_OK) rc = copy_output(results[i], &outs[i], err, err_len);
        ort->ReleaseValue(results[i]);
    }
    for (int i = 0; i < n && rc != RL_ORT_OK; i++) {
        free(outs[i].values);
        outs[i].values = NULL;
    }
    return rc;
}

int rl_ort_run(rl_ort_session *s, const char *input, int elem, const void *data, size_t bytes,
               const int64_t *dims, int rank, const char *const *outputs, int n,
               rl_ort_out *outs, char *err, size_t err_len) {
    OrtMemoryInfo *mi = NULL;
    OrtValue *in = NULL;
    OrtValue *results[RL_ORT_MAX_OUTPUTS] = {NULL};
    if (n < 1 || n > RL_ORT_MAX_OUTPUTS) return failed(ort->CreateStatus(ORT_FAIL, "too many outputs asked for"), err, err_len);
    TRY(ort->CreateCpuMemoryInfo(OrtArenaAllocator, OrtMemTypeDefault, &mi));
    int rc = failed(ort->CreateTensorWithDataAsOrtValue(mi, (void *)data, bytes, dims, (size_t)rank,
                                                        (ONNXTensorElementDataType)elem, &in),
                    err, err_len);
    ort->ReleaseMemoryInfo(mi);
    if (rc != RL_ORT_OK) return rc;
    const OrtValue *const ins[] = {in};
    rc = failed(ort->Run(s->session, NULL, &input, ins, 1, outputs, (size_t)n, results), err, err_len);
    ort->ReleaseValue(in);
    if (rc != RL_ORT_OK) return rc;
    return copy_outputs(results, n, outs, err, err_len);
}

void rl_ort_free(void *p) { free(p); }
