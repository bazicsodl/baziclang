#ifdef __APPLE__
#ifndef _DARWIN_C_SOURCE
#define _DARWIN_C_SOURCE
#endif
#elif !defined(_WIN32)
#ifndef _GNU_SOURCE
#define _GNU_SOURCE
#endif
#ifndef _DEFAULT_SOURCE
#define _DEFAULT_SOURCE
#endif
#endif

#ifdef _WIN32
#define _CRT_SECURE_NO_WARNINGS
#endif

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdint.h>
#include <stdbool.h>
#include <ctype.h>
#include <errno.h>
#include <math.h>
#include <time.h>

#ifdef _WIN32
#include <winsock2.h>
#include <ws2tcpip.h>
#include <windows.h>
#include <commctrl.h>
#include <commdlg.h>
#include <winhttp.h>
#include <bcrypt.h>
#include <direct.h>
#include <io.h>
#if !defined(BAZIC_RT_CORE_ONLY) && defined(BAZIC_GFX_AUDIO)
#include <GL/gl.h>
#include <mmsystem.h>
#include <xinput.h>
#endif
#else
#include <dirent.h>
#include <fcntl.h>
#include <dlfcn.h>
#include <termios.h>
#include <sys/types.h>
#include <sys/socket.h>
#include <netdb.h>
#include <netinet/in.h>
#include <arpa/inet.h>
#include <sys/stat.h>
#include <sys/wait.h>
#include <poll.h>
#include <unistd.h>
#include <pthread.h>
#include <curl/curl.h>
#endif
#ifdef BAZIC_SQLITE
#include <sqlite3.h>
#endif
#ifdef __APPLE__
#include <mach-o/dyld.h>
#endif

typedef struct {
	char *message;
} Error;

typedef struct {
	bool is_ok;
	char *value;
	Error err;
} Result_string_Error;

typedef struct {
	bool is_ok;
	bool value;
	Error err;
} Result_bool_Error;

typedef struct {
	bool is_ok;
	int64_t value;
	Error err;
} Result_int_Error;

typedef struct {
	bool is_ok;
	double value;
	Error err;
} Result_float_Error;

typedef struct {
	int64_t status;
	char *headers;
	char *body;
} HttpResponse;

typedef struct {
	bool is_ok;
	HttpResponse value;
	Error err;
} Result_HttpResponse_Error;

typedef struct {
	char *method;
	char *path;
	char *query;
	char *headers;
	char *body;
	char *remote_addr;
	char *cookies;
	char *params;
} ServerRequest;

typedef struct {
	int64_t status;
	char *headers;
	char *body;
} ServerResponse;

typedef struct {
	char *method;
	char *path;
	ServerResponse (*handler)(ServerRequest);
} BazicRoute;

extern BazicRoute __bazic_routes[];
extern int64_t __bazic_routes_len;

static int bazic_argc = 0;
static char **bazic_argv = NULL;

Result_string_Error __std_http_get_opts(char *url, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, bool tls_insecure, char *ca_bundle_pem);
Result_string_Error __std_http_post_opts(char *url, char *body, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, char *content_type, bool tls_insecure, char *ca_bundle_pem);
Result_string_Error __std_http_request(char *method, char *url, char *body, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, char *content_type, bool tls_insecure, char *ca_bundle_pem);
Result_HttpResponse_Error __std_http_get_opts_resp(char *url, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, bool tls_insecure, char *ca_bundle_pem);
Result_HttpResponse_Error __std_http_post_opts_resp(char *url, char *body, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, char *content_type, bool tls_insecure, char *ca_bundle_pem);
Result_HttpResponse_Error __std_http_request_resp(char *method, char *url, char *body, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, char *content_type, bool tls_insecure, char *ca_bundle_pem);
Result_bool_Error __std_db_exec(char *path, char *sql);
Result_string_Error __std_db_query(char *path, char *sql);
Result_bool_Error __std_db_exec_with(char *driver, char *dsn, char *sql);
Result_string_Error __std_db_query_with(char *driver, char *dsn, char *sql);
Result_string_Error __std_db_query_json(char *path, char *sql);
Result_string_Error __std_db_query_json_with(char *driver, char *dsn, char *sql);
Result_string_Error __std_db_query_one_json(char *path, char *sql);
Result_string_Error __std_db_query_one_json_with(char *driver, char *dsn, char *sql);
Result_int_Error __std_db_exec_returning_id(char *path, char *sql);
Result_int_Error __std_db_exec_returning_id_with(char *driver, char *dsn, char *sql);
Result_bool_Error __std_db_exec_params(char *path, char *sql, char *params);
Result_bool_Error __std_db_exec_params_with(char *driver, char *dsn, char *sql, char *params);
Result_string_Error __std_db_query_params(char *path, char *sql, char *params);
Result_string_Error __std_db_query_params_with(char *driver, char *dsn, char *sql, char *params);
Result_string_Error __std_db_query_json_params(char *path, char *sql, char *params);
Result_string_Error __std_db_query_json_params_with(char *driver, char *dsn, char *sql, char *params);
Result_string_Error __std_db_query_one_json_params(char *path, char *sql, char *params);
Result_string_Error __std_db_query_one_json_params_with(char *driver, char *dsn, char *sql, char *params);
Result_int_Error __std_db_exec_returning_id_params(char *path, char *sql, char *params);
Result_int_Error __std_db_exec_returning_id_params_with(char *driver, char *dsn, char *sql, char *params);
bool __std_json_validate(char *s);
Result_string_Error __std_json_minify(char *s);
Result_string_Error __std_json_get_raw(char *s, char *key);
Result_string_Error __std_json_get_string(char *s, char *key);
Result_bool_Error __std_json_get_bool(char *s, char *key);
Result_int_Error __std_json_get_int(char *s, char *key);
Result_float_Error __std_json_get_float(char *s, char *key);
Result_string_Error __std_read_all(void);
void __bazic_set_args(int argc, char **argv);
void __bazic_print_str(char *s, int64_t newline);
char *__std_args(void);
Result_string_Error __std_getenv(char *key);
Result_string_Error __std_cwd(void);
Result_bool_Error __std_chdir(char *path);
Result_string_Error __std_env_list(void);
Result_string_Error __std_temp_dir(void);
Result_string_Error __std_exe_path(void);
Result_string_Error __std_home_dir(void);
Result_string_Error __std_web_get_json(char *key);
Result_bool_Error __std_web_set_json(char *key, char *jsonText);
char *__std_base64_encode(char *s);
Result_string_Error __std_base64_decode(char *s);
char *__std_path_basename(char *path);
char *__std_path_dirname(char *path);
char *__std_path_join(char *a, char *b);
Result_string_Error __std_time_add_days(char *rfc3339, int64_t days);
char *__std_hmac_sha256_hex(char *message, char *secret);
Result_string_Error __std_jwt_sign_hs256(char *header_json, char *payload_json, char *secret);
Result_string_Error __std_jwt_sign_hs256_prehdr(char *header_b64, char *payload_json, char *secret);
Result_bool_Error __std_jwt_verify_hs256(char *token, char *secret);
Result_string_Error __std_bcrypt_hash(char *password, int64_t cost);
Result_bool_Error __std_bcrypt_verify(char *password, char *hash);
Result_bool_Error __std_http_serve_app(char *addr);
char *__std_kv_get(char *kv, char *key);
char *__std_header_get(char *headers, char *key);
char *__std_query_get(char *query, char *key);
char *__std_strcat3(char *a, char *b, char *c);

static char *bazic_strdup(const char *s) {
	size_t n = s ? strlen(s) : 0;
	char *out = (char *)malloc(n + 1);
	if (!out) {
		return NULL;
	}
	if (n > 0) {
		memcpy(out, s, n);
	}
	out[n] = '\0';
	return out;
}

static char *bazic_strndup(const char *s, size_t n) {
	if (!s) {
		return bazic_strdup("");
	}
	char *out = (char *)malloc(n + 1);
	if (!out) {
		return NULL;
	}
	if (n > 0) {
		memcpy(out, s, n);
	}
	out[n] = '\0';
	return out;
}

/* ===== Deterministic Automatic Reference Counting (ARC) Runtime ===== */
#define BAZIC_ARC_MAGIC 0x42415A4943415243ULL
#define BAZIC_ARC_STRING  1
#define BAZIC_ARC_ARRAY   2
#define BAZIC_ARC_MAP     3
#define BAZIC_ARC_CLOSURE 4
#define BAZIC_ARC_KIND_POOLED 0x80000000u
#define BAZIC_ARC_TLS_MAX_PAYLOAD 64
#define BAZIC_ARC_TLS_MAX_CACHE 64

typedef void (*BazicDropFn)(void *payload);

typedef struct {
	uint64_t magic;
	int64_t refcount; /* atomic; -1 = immortal static literal */
	uint32_t kind;
	uint32_t flags;
	BazicDropFn drop_fn;
} BazicArcHeader;

static int64_t bazic_arc_live_objects = 0;
static int64_t bazic_arc_freed_objects = 0;

static _Thread_local BazicArcHeader *bazic_tls_str_free = NULL;
static _Thread_local int bazic_tls_str_free_cnt = 0;
static _Thread_local int64_t bazic_tls_live_delta = 0;
static _Thread_local int64_t bazic_tls_freed_delta = 0;
static _Thread_local uint32_t bazic_tls_stat_ops = 0;

static void bazic_arc_flush_tls(void) {
	if (bazic_tls_live_delta != 0) {
		__atomic_fetch_add(&bazic_arc_live_objects, bazic_tls_live_delta, __ATOMIC_RELAXED);
		bazic_tls_live_delta = 0;
	}
	if (bazic_tls_freed_delta != 0) {
		__atomic_fetch_add(&bazic_arc_freed_objects, bazic_tls_freed_delta, __ATOMIC_RELAXED);
		bazic_tls_freed_delta = 0;
	}
	bazic_tls_stat_ops = 0;
}

static inline void bazic_arc_note_alloc(void) {
	bazic_tls_live_delta++;
	if (++bazic_tls_stat_ops >= 256) {
		bazic_arc_flush_tls();
	}
}

static inline void bazic_arc_note_free(void) {
	bazic_tls_live_delta--;
	bazic_tls_freed_delta++;
	if (++bazic_tls_stat_ops >= 256) {
		bazic_arc_flush_tls();
	}
}

void *__bazic_rc_alloc(int64_t size, int32_t kind, BazicDropFn drop_fn) {
	size_t payload_sz = (size > 0) ? (size_t)size : 1;
	BazicArcHeader *h = NULL;
	if (kind == BAZIC_ARC_STRING && drop_fn == NULL && payload_sz <= BAZIC_ARC_TLS_MAX_PAYLOAD) {
		if (bazic_tls_str_free != NULL) {
			h = bazic_tls_str_free;
			bazic_tls_str_free = (BazicArcHeader *)(uintptr_t)h->drop_fn;
			bazic_tls_str_free_cnt--;
		} else {
			h = (BazicArcHeader *)malloc(sizeof(BazicArcHeader) + BAZIC_ARC_TLS_MAX_PAYLOAD);
			if (!h) {
				fprintf(stderr, "bazic runtime error: out of memory in ARC allocator\n");
				abort();
			}
		}
		h->magic = BAZIC_ARC_MAGIC;
		h->refcount = 1;
		h->kind = (uint32_t)kind | BAZIC_ARC_KIND_POOLED;
		h->flags = 0;
		h->drop_fn = NULL;
		bazic_arc_note_alloc();
		return (void *)(h + 1);
	}
	if (kind == BAZIC_ARC_STRING && drop_fn == NULL) {
		h = (BazicArcHeader *)malloc(sizeof(BazicArcHeader) + payload_sz);
	} else {
		h = (BazicArcHeader *)calloc(1, sizeof(BazicArcHeader) + payload_sz);
	}
	if (!h) {
		fprintf(stderr, "bazic runtime error: out of memory in ARC allocator\n");
		abort();
	}
	h->magic = BAZIC_ARC_MAGIC;
	h->refcount = 1;
	h->kind = (uint32_t)kind;
	h->flags = 0;
	h->drop_fn = drop_fn;
	bazic_arc_note_alloc();
	return (void *)(h + 1);
}

void *__bazic_rc_alloc_raw(int64_t size, int32_t kind) {
	return __bazic_rc_alloc(size, kind, NULL);
}

void __bazic_rc_retain(void *p) {
	if (!p) {
		return;
	}
	BazicArcHeader *h = ((BazicArcHeader *)p) - 1;
	if (h->magic != BAZIC_ARC_MAGIC || h->refcount < 0) {
		return;
	}
	__atomic_fetch_add(&h->refcount, 1, __ATOMIC_RELAXED);
}

void __bazic_rc_release(void *p) {
	if (!p) {
		return;
	}
	BazicArcHeader *h = ((BazicArcHeader *)p) - 1;
	if (h->magic != BAZIC_ARC_MAGIC) {
		return;
	}
	int64_t rc = __atomic_load_n(&h->refcount, __ATOMIC_ACQUIRE);
	if (rc < 0) {
		return;
	}
	if (rc == 1 || __atomic_sub_fetch(&h->refcount, 1, __ATOMIC_ACQ_REL) == 0) {
		h->magic = 0;
		if (h->drop_fn) {
			h->drop_fn(p);
		}
		bazic_arc_note_free();
		if ((h->kind & BAZIC_ARC_KIND_POOLED) && bazic_tls_str_free_cnt < BAZIC_ARC_TLS_MAX_CACHE) {
			h->drop_fn = (BazicDropFn)(uintptr_t)bazic_tls_str_free;
			bazic_tls_str_free = h;
			bazic_tls_str_free_cnt++;
			return;
		}
		free(h);
	}
}

static const char bazic_digit_pairs[200] =
	"0001020304050607080910111213141516171819"
	"2021222324252627282930313233343536373839"
	"4041424344454647484950515253545556575859"
	"6061626364656667686970717273747576777879"
	"8081828384858687888990919293949596979899";

char *__bazic_int_to_str(int64_t v) {
	char tmp[32];
	char *end = tmp + sizeof(tmp);
	char *p = end;
	bool neg = v < 0;
	uint64_t uv = neg ? (0ULL - (uint64_t)v) : (uint64_t)v;
	while (uv >= 100) {
		uint64_t q = uv / 100;
		uint64_t r = (uv - q * 100) * 2;
		uv = q;
		*--p = bazic_digit_pairs[r + 1];
		*--p = bazic_digit_pairs[r];
	}
	if (uv >= 10) {
		uint64_t r = uv * 2;
		*--p = bazic_digit_pairs[r + 1];
		*--p = bazic_digit_pairs[r];
	} else {
		*--p = (char)('0' + uv);
	}
	if (neg) {
		*--p = '-';
	}
	size_t len = (size_t)(end - p);
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)(len + 1), BAZIC_ARC_STRING);
	memcpy(out, p, len);
	out[len] = '\0';
	return out;
}

int64_t __bazic_arc_live_count(void) {
	bazic_arc_flush_tls();
	return __atomic_load_n(&bazic_arc_live_objects, __ATOMIC_ACQUIRE);
}

int64_t __bazic_arc_freed_count(void) {
	bazic_arc_flush_tls();
	return __atomic_load_n(&bazic_arc_freed_objects, __ATOMIC_ACQUIRE);
}

static char *bazic_arc_strdup(const char *s) {
	size_t n = s ? strlen(s) : 0;
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)(n + 1), BAZIC_ARC_STRING);
	if (n > 0) {
		memcpy(out, s, n);
	}
	out[n] = '\0';
	return out;
}

static char *bazic_arc_strndup(const char *s, size_t n) {
	if (!s) {
		return bazic_arc_strdup("");
	}
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)(n + 1), BAZIC_ARC_STRING);
	if (n > 0) {
		memcpy(out, s, n);
	}
	out[n] = '\0';
	return out;
}

static char *bazic_arc_take_cstr(char *s) {
	if (!s) {
		return bazic_arc_strdup("");
	}
	char *out = bazic_arc_strdup(s);
	free(s);
	return out;
}

char *__std_strcat3(char *a, char *b, char *c) {
	const char *as = a ? a : "";
	const char *bs = b ? b : "";
	const char *cs = c ? c : "";
	size_t alen = strlen(as);
	size_t blen = strlen(bs);
	size_t clen = strlen(cs);
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)(alen + blen + clen + 1), BAZIC_ARC_STRING);
	memcpy(out, as, alen);
	memcpy(out + alen, bs, blen);
	memcpy(out + alen + blen, cs, clen);
	out[alen + blen + clen] = '\0';
	return out;
}

char *__std_strcat3_int_lens(const char *a, int64_t alen_i, int64_t v, const char *c, int64_t clen_i) {
	const char *as = a ? a : "";
	const char *cs = c ? c : "";
	size_t alen = alen_i > 0 ? (size_t)alen_i : 0;
	size_t clen = clen_i > 0 ? (size_t)clen_i : 0;
	char tmp[32];
	char *end = tmp + sizeof(tmp);
	char *p = end;
	bool neg = v < 0;
	uint64_t uv = neg ? (0ULL - (uint64_t)v) : (uint64_t)v;
	while (uv >= 100) {
		uint64_t q = uv / 100;
		uint64_t r = (uv - q * 100) * 2;
		uv = q;
		*--p = bazic_digit_pairs[r + 1];
		*--p = bazic_digit_pairs[r];
	}
	if (uv >= 10) {
		uint64_t r = uv * 2;
		*--p = bazic_digit_pairs[r + 1];
		*--p = bazic_digit_pairs[r];
	} else {
		*--p = (char)('0' + uv);
	}
	if (neg) {
		*--p = '-';
	}
	size_t vlen = (size_t)(end - p);
	size_t total = alen + vlen + clen;
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)(total + 1), BAZIC_ARC_STRING);
	if (alen > 0) memcpy(out, as, alen);
	memcpy(out + alen, p, vlen);
	if (clen > 0) memcpy(out + alen + vlen, cs, clen);
	out[total] = '\0';
	return out;
}

char *__std_strcat3_int(char *a, int64_t v, char *c) {
	const char *as = a ? a : "";
	const char *cs = c ? c : "";
	return __std_strcat3_int_lens(as, (int64_t)strlen(as), v, cs, (int64_t)strlen(cs));
}

static size_t bazic_base64url_encoded_len(size_t len);
static void bazic_base64url_encode_into(const uint8_t *data, size_t len, char *out);
static char *bazic_base64url_encode_bytes(const uint8_t *data, size_t len);

static int bazic_stricmp(const char *a, const char *b) {
	if (a == b) {
		return 0;
	}
	if (!a || !b) {
		return a ? 1 : -1;
	}
	while (*a && *b) {
		int ca = tolower((unsigned char)*a);
		int cb = tolower((unsigned char)*b);
		if (ca != cb) {
			return ca - cb;
		}
		a++;
		b++;
	}
	return (unsigned char)*a - (unsigned char)*b;
}

static int bazic_strnicmp(const char *a, const char *b, size_t n) {
	for (size_t i = 0; i < n; i++) {
		unsigned char ca = (unsigned char)a[i];
		unsigned char cb = (unsigned char)b[i];
		ca = (unsigned char)tolower(ca);
		cb = (unsigned char)tolower(cb);
		if (ca != cb) {
			return (int)ca - (int)cb;
		}
		if (a[i] == '\0' || b[i] == '\0') {
			break;
		}
	}
	return 0;
}

#ifdef _WIN32
typedef SOCKET bazic_socket_t;
#else
typedef int bazic_socket_t;
#endif

int64_t bazic_len(char *s) {
	if (!s) {
		return 0;
	}
	const unsigned char *p = (const unsigned char *)s;
	int64_t count = 0;
	while (*p) {
		if ((*p & 0xC0) != 0x80) {
			count++;
		}
		p++;
	}
	return count;
}

void __bazic_overflow_trap(void) {
	fprintf(stderr, "bazic runtime error: integer arithmetic overflow\n");
	exit(1);
}

int64_t __std_str_byte_len(char *s) {
	return s ? (int64_t)strlen(s) : 0;
}

typedef struct {
	void *data;
	int64_t len;
	int64_t cap;
	void *owner;
} BazicArray;

enum {
	BAZIC_ELEM_NONE    = 0,
	BAZIC_ELEM_PTR     = 1, /* string or Map */
	BAZIC_ELEM_ARRAY   = 2, /* BazicArray (owner field) */
	BAZIC_ELEM_CLOSURE = 3  /* { fn_ptr, env_ptr } */
};

typedef struct {
	void *fn;
	void *env;
} BazicClosureSlot;

static void bazic_elem_retain(int32_t ekind, const void *slot) {
	if (!slot || ekind == BAZIC_ELEM_NONE) return;
	if (ekind == BAZIC_ELEM_PTR) {
		void *p = *(void *const *)slot;
		if (p) __bazic_rc_retain(p);
	} else if (ekind == BAZIC_ELEM_ARRAY) {
		const BazicArray *a = (const BazicArray *)slot;
		if (a->owner) __bazic_rc_retain(a->owner);
	} else if (ekind == BAZIC_ELEM_CLOSURE) {
		const BazicClosureSlot *c = (const BazicClosureSlot *)slot;
		if (c->env) __bazic_rc_retain(c->env);
	}
}

static void bazic_elem_release(int32_t ekind, const void *slot) {
	if (!slot || ekind == BAZIC_ELEM_NONE) return;
	if (ekind == BAZIC_ELEM_PTR) {
		void *p = *(void *const *)slot;
		if (p) __bazic_rc_release(p);
	} else if (ekind == BAZIC_ELEM_ARRAY) {
		const BazicArray *a = (const BazicArray *)slot;
		if (a->owner) __bazic_rc_release(a->owner);
	} else if (ekind == BAZIC_ELEM_CLOSURE) {
		const BazicClosureSlot *c = (const BazicClosureSlot *)slot;
		if (c->env) __bazic_rc_release(c->env);
	}
}

static void bazic_arr_drop(void *buf) {
	if (!buf) return;
	BazicArcHeader *h = ((BazicArcHeader *)buf) - 1;
	int32_t ekind = (int32_t)((h->kind >> 8) & 0xFF);
	uint32_t cap = h->flags;
	if (ekind == BAZIC_ELEM_PTR) {
		void **ptrs = (void **)buf;
		for (uint32_t i = 0; i < cap; i++) {
			if (ptrs[i]) __bazic_rc_release(ptrs[i]);
		}
	} else if (ekind == BAZIC_ELEM_ARRAY) {
		BazicArray *arrs = (BazicArray *)buf;
		for (uint32_t i = 0; i < cap; i++) {
			if (arrs[i].owner) __bazic_rc_release(arrs[i].owner);
		}
	} else if (ekind == BAZIC_ELEM_CLOSURE) {
		BazicClosureSlot *clos = (BazicClosureSlot *)buf;
		for (uint32_t i = 0; i < cap; i++) {
			if (clos[i].env) __bazic_rc_release(clos[i].env);
		}
	}
}

void *__bazic_arr_alloc_managed(int64_t elem_size, int64_t count, int32_t elem_kind) {
	if (count <= 0 || elem_size <= 0) {
		return NULL;
	}
	int32_t kind = BAZIC_ARC_ARRAY | ((elem_kind & 0xFF) << 8);
	BazicDropFn drop_fn = (elem_kind != BAZIC_ELEM_NONE) ? bazic_arr_drop : NULL;
	void *buf = __bazic_rc_alloc(count * elem_size, kind, drop_fn);
	BazicArcHeader *h = ((BazicArcHeader *)buf) - 1;
	h->flags = (uint32_t)count;
	return buf;
}

void *__bazic_arr_alloc(int64_t elem_size, int64_t count) {
	return __bazic_arr_alloc_managed(elem_size, count, BAZIC_ELEM_NONE);
}

void *__bazic_arr_alloc_uninit(int64_t elem_size, int64_t count) {
	if (count <= 0 || elem_size <= 0) {
		return NULL;
	}
	size_t payload_sz = (size_t)count * (size_t)elem_size;
	BazicArcHeader *h = (BazicArcHeader *)malloc(sizeof(BazicArcHeader) + payload_sz);
	if (!h) {
		fprintf(stderr, "bazic runtime error: out of memory in array allocator\n");
		abort();
	}
	h->magic = BAZIC_ARC_MAGIC;
	h->refcount = 1;
	h->kind = BAZIC_ARC_ARRAY;
	h->flags = (uint32_t)count;
	h->drop_fn = NULL;
	__atomic_fetch_add(&bazic_arc_live_objects, 1, __ATOMIC_RELAXED);
	return (void *)(h + 1);
}

void *__bazic_closure_env_alloc(int64_t size) {
	if (size <= 0) {
		return NULL;
	}
	return __bazic_rc_alloc_raw(size, BAZIC_ARC_CLOSURE);
}

void __bazic_arr_bounds_check(int64_t idx, int64_t len) {
	if (idx < 0 || idx >= len) {
		fprintf(stderr, "bazic runtime error: array index out of bounds: index %lld with length %lld\n",
			(long long)idx, (long long)len);
		abort();
	}
}

void __bazic_arr_grow_managed(BazicArray *arr, int64_t elem_size, int32_t elem_kind) {
	if (!arr || elem_size <= 0) {
		return;
	}
	int32_t ekind = elem_kind;
	bool can_reuse = false;
	if (arr->owner != NULL) {
		BazicArcHeader *h = ((BazicArcHeader *)arr->owner) - 1;
		if (h->magic == BAZIC_ARC_MAGIC) {
			if (ekind == BAZIC_ELEM_NONE) {
				ekind = (int32_t)((h->kind >> 8) & 0xFF);
			}
			if (arr->data == arr->owner && arr->len < arr->cap &&
				__atomic_load_n(&h->refcount, __ATOMIC_ACQUIRE) == 1) {
				can_reuse = true;
			}
		}
	}
	if (can_reuse) {
		__bazic_rc_retain(arr->owner);
		return;
	}
	int64_t new_cap = arr->cap;
	if (arr->len >= arr->cap) {
		new_cap = arr->cap > 0 ? arr->cap * 2 : 4;
		if (new_cap <= arr->len) {
			new_cap = arr->len + 1;
		}
	}
	if (new_cap < 4) {
		new_cap = 4;
	}
	void *new_data = __bazic_arr_alloc_managed(elem_size, new_cap, ekind);
	if (arr->len > 0 && arr->data != NULL) {
		memcpy(new_data, arr->data, (size_t)(arr->len * elem_size));
		if (ekind != BAZIC_ELEM_NONE) {
			const uint8_t *p = (const uint8_t *)new_data;
			for (int64_t i = 0; i < arr->len; i++) {
				bazic_elem_retain(ekind, p + (size_t)i * (size_t)elem_size);
			}
		}
	}
	arr->data = new_data;
	arr->owner = new_data;
	arr->cap = new_cap;
}

void __bazic_arr_grow(BazicArray *arr, int64_t elem_size) {
	__bazic_arr_grow_managed(arr, elem_size, BAZIC_ELEM_NONE);
}

static Error bazic_error(const char *msg) {
	Error e;
	e.message = bazic_arc_strdup(msg ? msg : "");
	return e;
}

static Result_string_Error ok_string(const char *s) {
	Result_string_Error r;
	r.is_ok = true;
	r.value = bazic_arc_strdup(s ? s : "");
	r.err = bazic_error("");
	return r;
}

static Result_string_Error ok_string_owned(char *s) {
	Result_string_Error r;
	r.is_ok = true;
	r.value = bazic_arc_take_cstr(s);
	r.err = bazic_error("");
	return r;
}

static bool json_validate(const char *s, size_t *i);
static void append_str(char **buf, size_t *cap, size_t *len, const char *s);

static Result_string_Error err_string(const char *msg) {
	Result_string_Error r;
	r.is_ok = false;
	r.value = bazic_arc_strdup("");
	r.err = bazic_error(msg ? msg : "error");
	return r;
}

typedef struct BazicStringBuilderEntry {
	char handle[32];
	char *buf;
	size_t len;
	size_t cap;
} BazicStringBuilderEntry;

static BazicStringBuilderEntry **bazic_sb_table = NULL;
static size_t bazic_sb_table_cap = 0;
static uint64_t bazic_sb_seq = 0;

static uint64_t bazic_sb_parse_id(const char *handle) {
	if (!handle || handle[0] == '\0') {
		return 0;
	}
	char *endp = NULL;
	unsigned long long id = strtoull(handle, &endp, 10);
	if (!endp || *endp != '\0') {
		return 0;
	}
	return (uint64_t)id;
}

static BazicStringBuilderEntry *bazic_sb_find(const char *handle) {
	uint64_t id = bazic_sb_parse_id(handle);
	if (id == 0 || id >= (uint64_t)bazic_sb_table_cap) {
		return NULL;
	}
	return bazic_sb_table[id];
}

static BazicStringBuilderEntry *bazic_sb_create_id(uint64_t id) {
	if (id >= (uint64_t)bazic_sb_table_cap) {
		size_t nextCap = bazic_sb_table_cap ? bazic_sb_table_cap * 2 : 64;
		while ((uint64_t)nextCap <= id) {
			nextCap *= 2;
		}
		BazicStringBuilderEntry **nextTbl = (BazicStringBuilderEntry **)realloc(
			bazic_sb_table, nextCap * sizeof(BazicStringBuilderEntry *));
		if (!nextTbl) {
			return NULL;
		}
		memset(nextTbl + bazic_sb_table_cap, 0, (nextCap - bazic_sb_table_cap) * sizeof(BazicStringBuilderEntry *));
		bazic_sb_table = nextTbl;
		bazic_sb_table_cap = nextCap;
	}
	BazicStringBuilderEntry *entry = (BazicStringBuilderEntry *)calloc(1, sizeof(BazicStringBuilderEntry));
	if (!entry) {
		return NULL;
	}
	snprintf(entry->handle, sizeof(entry->handle), "%llu", (unsigned long long)id);
	entry->cap = 64;
	entry->buf = (char *)malloc(entry->cap);
	if (!entry->buf) {
		free(entry);
		return NULL;
	}
	entry->buf[0] = '\0';
	bazic_sb_table[id] = entry;
	return entry;
}

static BazicStringBuilderEntry *bazic_sb_new_entry(void) {
	bazic_sb_seq++;
	return bazic_sb_create_id(bazic_sb_seq);
}

static BazicStringBuilderEntry *bazic_sb_get(const char *handle) {
	if (!handle || handle[0] == '\0') {
		return NULL;
	}
	BazicStringBuilderEntry *entry = bazic_sb_find(handle);
	if (entry) {
		return entry;
	}
	uint64_t id = bazic_sb_parse_id(handle);
	if (id == 0) {
		return bazic_sb_new_entry();
	}
	if (id > bazic_sb_seq) {
		bazic_sb_seq = id;
	}
	return bazic_sb_create_id(id);
}

static bool bazic_sb_append_bytes(BazicStringBuilderEntry *entry, const char *s) {
	if (!entry || !s) {
		return true;
	}
	size_t add = strlen(s);
	size_t need = entry->len + add + 1;
	if (need > entry->cap) {
		size_t nextCap = entry->cap;
		while (nextCap < need) {
			nextCap *= 2;
		}
		char *next = (char *)realloc(entry->buf, nextCap);
		if (!next) {
			return false;
		}
		entry->buf = next;
		entry->cap = nextCap;
	}
	memcpy(entry->buf + entry->len, s, add + 1);
	entry->len += add;
	return true;
}

char *__std_sb_new(void) {
	BazicStringBuilderEntry *entry = bazic_sb_new_entry();
	if (!entry) {
		return bazic_arc_strdup("");
	}
	return bazic_arc_strdup(entry->handle);
}

char *__std_sb_append(char *handle, char *s) {
	BazicStringBuilderEntry *entry = NULL;
	if (!handle || handle[0] == '\0') {
		entry = bazic_sb_new_entry();
	} else {
		entry = bazic_sb_get(handle);
	}
	if (!entry) {
		return bazic_arc_strdup("");
	}
	bazic_sb_append_bytes(entry, s ? s : "");
	return bazic_arc_strdup(entry->handle);
}

char *__std_sb_string(char *handle) {
	if (!handle || handle[0] == '\0') {
		return bazic_arc_strdup("");
	}
	BazicStringBuilderEntry *entry = bazic_sb_find(handle);
	if (!entry || !entry->buf) {
		return bazic_arc_strdup("");
	}
	return bazic_arc_strdup(entry->buf);
}

int64_t __std_sb_len(char *handle) {
	if (!handle || handle[0] == '\0') {
		return 0;
	}
	BazicStringBuilderEntry *entry = bazic_sb_find(handle);
	if (!entry) {
		return 0;
	}
	return (int64_t)entry->len;
}

char *__std_sb_clear(char *handle) {
	if (!handle || handle[0] == '\0') {
		return __std_sb_new();
	}
	BazicStringBuilderEntry *entry = bazic_sb_get(handle);
	if (!entry || !entry->buf) {
		return bazic_arc_strdup("");
	}
	entry->len = 0;
	entry->buf[0] = '\0';
	return bazic_arc_strdup(entry->handle);
}

static Result_bool_Error ok_bool(bool v) {
	Result_bool_Error r;
	r.is_ok = true;
	r.value = v;
	r.err = bazic_error("");
	return r;
}

static Result_bool_Error err_bool(const char *msg) {
	Result_bool_Error r;
	r.is_ok = false;
	r.value = false;
	r.err = bazic_error(msg ? msg : "error");
	return r;
}

static Result_int_Error ok_int(int64_t v) {
	Result_int_Error r;
	r.is_ok = true;
	r.value = v;
	r.err = bazic_error("");
	return r;
}

static Result_int_Error err_int(const char *msg) {
	Result_int_Error r;
	r.is_ok = false;
	r.value = 0;
	r.err = bazic_error(msg ? msg : "error");
	return r;
}

static Result_float_Error ok_float(double v) {
	Result_float_Error r;
	r.is_ok = true;
	r.value = v;
	r.err = bazic_error("");
	return r;
}

static Result_float_Error err_float(const char *msg) {
	Result_float_Error r;
	r.is_ok = false;
	r.value = 0.0;
	r.err = bazic_error(msg ? msg : "error");
	return r;
}

static Result_HttpResponse_Error ok_http_response(int64_t status, char *headers, char *body) {
	Result_HttpResponse_Error r;
	r.is_ok = true;
	r.value.status = status;
	r.value.headers = bazic_arc_take_cstr(headers);
	r.value.body = bazic_arc_take_cstr(body);
	r.err = bazic_error("");
	return r;
}

static Result_HttpResponse_Error err_http_response(const char *msg) {
	Result_HttpResponse_Error r;
	r.is_ok = false;
	r.value.status = 0;
	r.value.headers = bazic_arc_strdup("");
	r.value.body = bazic_arc_strdup("");
	r.err = bazic_error(msg ? msg : "error");
	return r;
}

#ifdef _WIN32
static char *win_last_error(void) {
	DWORD code = GetLastError();
	if (code == 0) {
		return bazic_strdup("unknown error");
	}
	LPSTR msg = NULL;
	DWORD len = FormatMessageA(
		FORMAT_MESSAGE_ALLOCATE_BUFFER | FORMAT_MESSAGE_FROM_SYSTEM | FORMAT_MESSAGE_IGNORE_INSERTS,
		NULL, code, MAKELANGID(LANG_NEUTRAL, SUBLANG_DEFAULT), (LPSTR)&msg, 0, NULL);
	if (len == 0 || msg == NULL) {
		return bazic_strdup("unknown error");
	}
	char *out = bazic_strdup(msg);
	LocalFree(msg);
	return out;
}

static wchar_t *utf8_to_wide(const char *s) {
	if (!s) {
		return NULL;
	}
	int needed = MultiByteToWideChar(CP_UTF8, 0, s, -1, NULL, 0);
	if (needed <= 0) {
		return NULL;
	}
	wchar_t *w = (wchar_t *)malloc((size_t)needed * sizeof(wchar_t));
	if (!w) {
		return NULL;
	}
	if (MultiByteToWideChar(CP_UTF8, 0, s, -1, w, needed) == 0) {
		free(w);
		return NULL;
	}
	return w;
}

static char *wide_to_utf8(const wchar_t *w) {
	if (!w) {
		return bazic_strdup("");
	}
	int needed = WideCharToMultiByte(CP_UTF8, 0, w, -1, NULL, 0, NULL, NULL);
	if (needed <= 0) {
		return bazic_strdup("");
	}
	char *out = (char *)malloc((size_t)needed);
	if (!out) {
		return bazic_strdup("");
	}
	if (WideCharToMultiByte(CP_UTF8, 0, w, -1, out, needed, NULL, NULL) == 0) {
		free(out);
		return bazic_strdup("");
	}
	return out;
}

static char *build_header_block(const char *hdrs, const char *accept, const char *content_type) {
	size_t cap = 256;
	size_t len = 0;
	char *out = (char *)malloc(cap);
	if (!out) {
		return NULL;
	}
	out[0] = '\0';
	if (hdrs && hdrs[0] != '\0') {
		char *copy = bazic_strdup(hdrs);
		char *line = strtok(copy, "\n");
		while (line) {
			while (*line == ' ' || *line == '\t') { line++; }
			if (*line != '\0') {
				append_str(&out, &cap, &len, line);
				append_str(&out, &cap, &len, "\r\n");
			}
			line = strtok(NULL, "\n");
		}
		free(copy);
	}
	if (accept && accept[0] != '\0') {
		append_str(&out, &cap, &len, "Accept: ");
		append_str(&out, &cap, &len, accept);
		append_str(&out, &cap, &len, "\r\n");
	}
	if (content_type && content_type[0] != '\0') {
		append_str(&out, &cap, &len, "Content-Type: ");
		append_str(&out, &cap, &len, content_type);
		append_str(&out, &cap, &len, "\r\n");
	}
	return out;
}
#endif

#ifndef _WIN32
static size_t curl_write_cb(char *ptr, size_t size, size_t nmemb, void *userdata) {
	size_t total = size * nmemb;
	if (total == 0) {
		return 0;
	}
	struct {
		char *buf;
		size_t len;
		size_t cap;
	} *ctx = userdata;
	if (ctx->len + total + 1 > ctx->cap) {
		size_t next = ctx->cap == 0 ? 4096 : ctx->cap * 2;
		while (ctx->len + total + 1 > next) {
			next *= 2;
		}
		char *tmp = (char *)realloc(ctx->buf, next);
		if (!tmp) {
			return 0;
		}
		ctx->buf = tmp;
		ctx->cap = next;
	}
	memcpy(ctx->buf + ctx->len, ptr, total);
	ctx->len += total;
	ctx->buf[ctx->len] = '\0';
	return total;
}

static size_t curl_header_cb(char *ptr, size_t size, size_t nmemb, void *userdata) {
	size_t total = size * nmemb;
	if (total == 0) {
		return 0;
	}
	struct {
		char *buf;
		size_t len;
		size_t cap;
	} *ctx = userdata;
	if (total >= 5 && strncmp(ptr, "HTTP/", 5) == 0) {
		return total;
	}
	size_t trim = total;
	while (trim > 0 && (ptr[trim - 1] == '\n' || ptr[trim - 1] == '\r')) {
		trim--;
	}
	if (trim == 0) {
		return total;
	}
	if (ctx->len + trim + 2 > ctx->cap) {
		size_t next = ctx->cap == 0 ? 256 : ctx->cap * 2;
		while (ctx->len + trim + 2 > next) {
			next *= 2;
		}
		char *tmp = (char *)realloc(ctx->buf, next);
		if (!tmp) {
			return 0;
		}
		ctx->buf = tmp;
		ctx->cap = next;
	}
	memcpy(ctx->buf + ctx->len, ptr, trim);
	ctx->len += trim;
	ctx->buf[ctx->len++] = '\n';
	ctx->buf[ctx->len] = '\0';
	return total;
}

static char *write_temp_ca(const char *pem) {
	if (!pem || pem[0] == '\0') {
		return NULL;
	}
	char tmpl[] = "/tmp/bazic_ca_XXXXXX";
	int fd = mkstemp(tmpl);
	if (fd < 0) {
		return NULL;
	}
	size_t len = strlen(pem);
	size_t written = 0;
	while (written < len) {
		ssize_t n = write(fd, pem + written, len - written);
		if (n <= 0) {
			close(fd);
			unlink(tmpl);
			return NULL;
		}
		written += (size_t)n;
	}
	close(fd);
	return bazic_strdup(tmpl);
}
#endif

Result_string_Error __std_read_file(char *path) {
	if (!path) {
		return err_string("read_file: null path");
	}
	FILE *f = fopen(path, "rb");
	if (!f) {
		return err_string(strerror(errno));
	}
	if (fseek(f, 0, SEEK_END) != 0) {
		fclose(f);
		return err_string("read_file: seek failed");
	}
	long size = ftell(f);
	if (size < 0) {
		fclose(f);
		return err_string("read_file: size failed");
	}
	if (fseek(f, 0, SEEK_SET) != 0) {
		fclose(f);
		return err_string("read_file: seek failed");
	}
	char *buf = (char *)malloc((size_t)size + 1);
	if (!buf) {
		fclose(f);
		return err_string("read_file: out of memory");
	}
	size_t n = fread(buf, 1, (size_t)size, f);
	fclose(f);
	buf[n] = '\0';
	return ok_string_owned(buf);
}

Result_bool_Error __std_write_file(char *path, char *data) {
	if (!path) {
		return err_bool("write_file: null path");
	}
	FILE *f = fopen(path, "wb");
	if (!f) {
		return err_bool(strerror(errno));
	}
	size_t len = data ? strlen(data) : 0;
	if (len > 0) {
		size_t n = fwrite(data, 1, len, f);
		if (n != len) {
			fclose(f);
			return err_bool("write_file: short write");
		}
	}
	fclose(f);
	return ok_bool(true);
}

Result_string_Error __std_read_line(void) {
	size_t cap = 128;
	size_t len = 0;
	char *buf = (char *)malloc(cap);
	if (!buf) {
		return err_string("read_line: out of memory");
	}
	int ch;
	while ((ch = fgetc(stdin)) != EOF) {
		if (ch == '\n') {
			break;
		}
		if (len + 1 >= cap) {
			cap *= 2;
			char *next = (char *)realloc(buf, cap);
			if (!next) {
				free(buf);
				return err_string("read_line: out of memory");
			}
			buf = next;
		}
		buf[len++] = (char)ch;
	}
	buf[len] = '\0';
	return ok_string_owned(buf);
}

Result_string_Error __std_read_all(void) {
	size_t cap = 4096;
	size_t len = 0;
	char *buf = (char *)malloc(cap);
	if (!buf) {
		return err_string("read_all: out of memory");
	}
	for (;;) {
		size_t n = fread(buf + len, 1, cap - len, stdin);
		len += n;
		if (n == 0) {
			if (feof(stdin)) {
				break;
			}
			free(buf);
			return err_string("read_all: failed");
		}
		if (len + 1 >= cap) {
			size_t next = cap * 2;
			char *tmp = (char *)realloc(buf, next);
			if (!tmp) {
				free(buf);
				return err_string("read_all: out of memory");
			}
			buf = tmp;
			cap = next;
		}
	}
	buf[len] = '\0';
	return ok_string_owned(buf);
}

bool __std_exists(char *path) {
	if (!path) {
		return false;
	}
#ifdef _WIN32
	return _access(path, 0) == 0;
#else
	return access(path, F_OK) == 0;
#endif
}

static int bazic_mkdir_one(const char *path) {
#ifdef _WIN32
	return _mkdir(path);
#else
	return mkdir(path, 0755);
#endif
}

Result_bool_Error __std_mkdir_all(char *path) {
	if (!path) {
		return err_bool("mkdir_all: null path");
	}
	size_t len = strlen(path);
	if (len == 0) {
		return ok_bool(true);
	}
	char *tmp = bazic_strdup(path);
	if (!tmp) {
		return err_bool("mkdir_all: out of memory");
	}
	size_t start = 0;
#ifdef _WIN32
	if (len >= 3 && tmp[1] == ':' && (tmp[2] == '\\' || tmp[2] == '/')) {
		start = 3;
	}
#endif
	for (size_t i = start; i < len; i++) {
		char c = tmp[i];
		if (c == '/' || c == '\\') {
			tmp[i] = '\0';
			if (strlen(tmp) > 0) {
				if (bazic_mkdir_one(tmp) != 0 && errno != EEXIST) {
					free(tmp);
					return err_bool(strerror(errno));
				}
			}
			tmp[i] = c;
		}
	}
	if (bazic_mkdir_one(tmp) != 0 && errno != EEXIST) {
		free(tmp);
		return err_bool(strerror(errno));
	}
	free(tmp);
	return ok_bool(true);
}

Result_bool_Error __std_remove(char *path) {
	if (!path) {
		return err_bool("remove: null path");
	}
	if (remove(path) == 0) {
		return ok_bool(true);
	}
#ifdef _WIN32
	if (_rmdir(path) == 0) {
		return ok_bool(true);
	}
#else
	if (rmdir(path) == 0) {
		return ok_bool(true);
	}
#endif
	return err_bool(strerror(errno));
}

static void append_str(char **buf, size_t *cap, size_t *len, const char *s) {
	if (!s) {
		return;
	}
	size_t n = strlen(s);
	if (*cap == 0) {
		*cap = 256;
		*buf = (char *)malloc(*cap);
		if (!*buf) {
			*cap = 0;
			return;
		}
		(*buf)[0] = '\0';
	}
	if (*len + n + 1 > *cap) {
		size_t next = (*cap) * 2;
		while (*len + n + 1 > next) {
			next *= 2;
		}
		char *tmp = (char *)realloc(*buf, next);
		if (!tmp) {
			return;
		}
		*buf = tmp;
		*cap = next;
	}
	memcpy(*buf + *len, s, n);
	*len += n;
	(*buf)[*len] = '\0';
}

Result_string_Error __std_list_dir(char *path) {
	if (!path) {
		return err_string("list_dir: null path");
	}
	size_t cap = 256;
	size_t len = 0;
	char *out = (char *)malloc(cap);
	if (!out) {
		return err_string("list_dir: out of memory");
	}
	out[0] = '\0';
#ifdef _WIN32
	char pattern[MAX_PATH];
	snprintf(pattern, MAX_PATH, "%s\\*", path);
	WIN32_FIND_DATAA data;
	HANDLE h = FindFirstFileA(pattern, &data);
	if (h == INVALID_HANDLE_VALUE) {
		free(out);
		return err_string(strerror(errno));
	}
	do {
		const char *name = data.cFileName;
		if (strcmp(name, ".") == 0 || strcmp(name, "..") == 0) {
			continue;
		}
		if (len > 0) {
			append_str(&out, &cap, &len, "\n");
		}
		append_str(&out, &cap, &len, name);
	} while (FindNextFileA(h, &data));
	FindClose(h);
#else
	DIR *dir = opendir(path);
	if (!dir) {
		free(out);
		return err_string(strerror(errno));
	}
	struct dirent *ent;
	while ((ent = readdir(dir)) != NULL) {
		const char *name = ent->d_name;
		if (strcmp(name, ".") == 0 || strcmp(name, "..") == 0) {
			continue;
		}
		if (len > 0) {
			append_str(&out, &cap, &len, "\n");
		}
		append_str(&out, &cap, &len, name);
	}
	closedir(dir);
#endif
	return ok_string_owned(out);
}

int64_t __std_unix_millis(void) {
#ifdef _WIN32
	FILETIME ft;
	ULARGE_INTEGER ui;
	GetSystemTimeAsFileTime(&ft);
	ui.LowPart = ft.dwLowDateTime;
	ui.HighPart = ft.dwHighDateTime;
	uint64_t t = ui.QuadPart;
	uint64_t unix100ns = t - 116444736000000000ULL;
	return (int64_t)(unix100ns / 10000ULL);
#else
	struct timespec ts;
	clock_gettime(CLOCK_REALTIME, &ts);
	return (int64_t)ts.tv_sec * 1000LL + (int64_t)(ts.tv_nsec / 1000000LL);
#endif
}

void __std_sleep_ms(int64_t ms) {
	if (ms <= 0) {
		return;
	}
#ifdef _WIN32
	Sleep((DWORD)ms);
#else
	usleep((useconds_t)(ms * 1000));
#endif
}

char *__std_now_rfc3339(void) {
	time_t now = time(NULL);
	struct tm tmv;
#ifdef _WIN32
	gmtime_s(&tmv, &now);
#else
	gmtime_r(&now, &tmv);
#endif
	char buf[32];
	snprintf(buf, sizeof(buf), "%04d-%02d-%02dT%02d:%02d:%02dZ",
		tmv.tm_year + 1900, tmv.tm_mon + 1, tmv.tm_mday,
		tmv.tm_hour, tmv.tm_min, tmv.tm_sec);
	return bazic_arc_strdup(buf);
}

static time_t bazic_timegm(struct tm *tm) {
#ifdef _WIN32
	return _mkgmtime(tm);
#elif defined(__APPLE__)
	char *saved_tz_copy = NULL;
	char *saved_tz = getenv("TZ");
	if (saved_tz) {
		saved_tz_copy = bazic_strdup(saved_tz);
	}
	setenv("TZ", "UTC", 1);
	tzset();
	time_t out = mktime(tm);
	if (saved_tz_copy) {
		setenv("TZ", saved_tz_copy, 1);
		free(saved_tz_copy);
	} else {
		unsetenv("TZ");
	}
	tzset();
	return out;
#else
	return timegm(tm);
#endif
}

static void bazic_gmtime_r(time_t t, struct tm *out) {
#ifdef _WIN32
	gmtime_s(out, &t);
#else
	gmtime_r(&t, out);
#endif
}

Result_string_Error __std_time_add_days(char *rfc3339, int64_t days) {
	int year, month, day, hour, minute, second;
	if (sscanf(rfc3339, "%4d-%2d-%2dT%2d:%2d:%2dZ", &year, &month, &day, &hour, &minute, &second) != 6) {
		return err_string("time_add_days: invalid format");
	}
	struct tm tmv;
	memset(&tmv, 0, sizeof(tmv));
	tmv.tm_year = year - 1900;
	tmv.tm_mon = month - 1;
	tmv.tm_mday = day;
	tmv.tm_hour = hour;
	tmv.tm_min = minute;
	tmv.tm_sec = second;
	tmv.tm_isdst = 0;

	time_t ts = bazic_timegm(&tmv);
	if (ts == (time_t)-1) {
		return err_string("time_add_days: conversion failed");
	}
	if (days != 0) {
		const int64_t delta = days * 86400LL;
		ts += delta;
	}
	struct tm out_tm;
	bazic_gmtime_r(ts, &out_tm);

	char buf[32];
	if (strftime(buf, sizeof(buf), "%Y-%m-%dT%H:%M:%SZ", &out_tm) == 0) {
		return err_string("time_add_days: format failed");
	}
	return ok_string(buf);
}

char *__std_json_escape(char *s) {
	if (!s) {
		return bazic_arc_strdup("");
	}
	size_t n = strlen(s);
	size_t cap = n * 6 + 1;
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)cap, BAZIC_ARC_STRING);
	size_t j = 0;
	for (size_t i = 0; i < n; i++) {
		unsigned char c = (unsigned char)s[i];
		switch (c) {
		case '\\':
			out[j++] = '\\'; out[j++] = '\\';
			break;
		case '\"':
			out[j++] = '\\'; out[j++] = '\"';
			break;
		case '\b':
			out[j++] = '\\'; out[j++] = 'b';
			break;
		case '\f':
			out[j++] = '\\'; out[j++] = 'f';
			break;
		case '\n':
			out[j++] = '\\'; out[j++] = 'n';
			break;
		case '\r':
			out[j++] = '\\'; out[j++] = 'r';
			break;
		case '\t':
			out[j++] = '\\'; out[j++] = 't';
			break;
		default:
			if (c < 0x20) {
				snprintf(out + j, 7, "\\u%04X", (unsigned)c);
				j += 6;
			} else {
				out[j++] = (char)c;
			}
		}
	}
	out[j] = '\0';
	return out;
}

Result_string_Error __std_json_pretty(char *s) {
	if (!s) {
		return err_string("json_pretty: null input");
	}
	size_t vi = 0;
	if (!json_validate(s, &vi)) {
		return err_string("json_pretty: invalid json");
	}
	while (s[vi] == ' ' || s[vi] == '\t' || s[vi] == '\n' || s[vi] == '\r') {
		vi++;
	}
	if (s[vi] != '\0') {
		return err_string("json_pretty: invalid json");
	}
	size_t n = strlen(s);
	size_t cap = n * 2 + 64;
	char *out = (char *)malloc(cap);
	if (!out) {
		return err_string("json_pretty: out of memory");
	}
	size_t len = 0;
	int indent = 0;
	bool in_string = false;
	bool escape = false;
	bool need_indent = false;

	for (size_t i = 0; i < n; i++) {
		char c = s[i];
		if (escape) {
			escape = false;
			if (len + 1 >= cap) {
				cap *= 2;
				char *tmp = (char *)realloc(out, cap);
				if (!tmp) {
					free(out);
					return err_string("json_pretty: out of memory");
				}
				out = tmp;
			}
			out[len++] = c;
			continue;
		}
		if (c == '\\' && in_string) {
			escape = true;
			if (len + 1 >= cap) {
				cap *= 2;
				char *tmp = (char *)realloc(out, cap);
				if (!tmp) {
					free(out);
					return err_string("json_pretty: out of memory");
				}
				out = tmp;
			}
			out[len++] = c;
			continue;
		}
		if (c == '"' ) {
			in_string = !in_string;
			if (len + 1 >= cap) {
				cap *= 2;
				char *tmp = (char *)realloc(out, cap);
				if (!tmp) {
					free(out);
					return err_string("json_pretty: out of memory");
				}
				out = tmp;
			}
			out[len++] = c;
			continue;
		}
		if (in_string) {
			if (len + 1 >= cap) {
				cap *= 2;
				char *tmp = (char *)realloc(out, cap);
				if (!tmp) {
					free(out);
					return err_string("json_pretty: out of memory");
				}
				out = tmp;
			}
			out[len++] = c;
			continue;
		}

		if (c == ' ' || c == '\t' || c == '\n' || c == '\r') {
			continue;
		}
		if (need_indent) {
			for (int k = 0; k < indent; k++) {
				if (len + 1 >= cap) {
					cap *= 2;
					char *tmp = (char *)realloc(out, cap);
					if (!tmp) {
						free(out);
						return err_string("json_pretty: out of memory");
					}
					out = tmp;
				}
				out[len++] = ' ';
			}
			need_indent = false;
		}

		switch (c) {
		case '{':
		case '[':
			if (len + 1 >= cap) {
				cap *= 2;
				char *tmp = (char *)realloc(out, cap);
				if (!tmp) {
					free(out);
					return err_string("json_pretty: out of memory");
				}
				out = tmp;
			}
			out[len++] = c;
			if (len + 1 >= cap) {
				cap *= 2;
				char *tmp = (char *)realloc(out, cap);
				if (!tmp) {
					free(out);
					return err_string("json_pretty: out of memory");
				}
				out = tmp;
			}
			out[len++] = '\n';
			indent += 2;
			need_indent = true;
			break;
		case '}':
		case ']':
			if (len + 1 >= cap) {
				cap *= 2;
				char *tmp = (char *)realloc(out, cap);
				if (!tmp) {
					free(out);
					return err_string("json_pretty: out of memory");
				}
				out = tmp;
			}
			out[len++] = '\n';
			if (indent >= 2) {
				indent -= 2;
			}
			for (int k = 0; k < indent; k++) {
				if (len + 1 >= cap) {
					cap *= 2;
					char *tmp = (char *)realloc(out, cap);
					if (!tmp) {
						free(out);
						return err_string("json_pretty: out of memory");
					}
					out = tmp;
				}
				out[len++] = ' ';
			}
			out[len++] = c;
			break;
		case ',':
			if (len + 1 >= cap) {
				cap *= 2;
				char *tmp = (char *)realloc(out, cap);
				if (!tmp) {
					free(out);
					return err_string("json_pretty: out of memory");
				}
				out = tmp;
			}
			out[len++] = c;
			if (len + 1 >= cap) {
				cap *= 2;
				char *tmp = (char *)realloc(out, cap);
				if (!tmp) {
					free(out);
					return err_string("json_pretty: out of memory");
				}
				out = tmp;
			}
			out[len++] = '\n';
			need_indent = true;
			break;
		case ':':
			if (len + 2 >= cap) {
				cap *= 2;
				char *tmp = (char *)realloc(out, cap);
				if (!tmp) {
					free(out);
					return err_string("json_pretty: out of memory");
				}
				out = tmp;
			}
			out[len++] = c;
			out[len++] = ' ';
			break;
		default:
			if (len + 1 >= cap) {
				cap *= 2;
				char *tmp = (char *)realloc(out, cap);
				if (!tmp) {
					free(out);
					return err_string("json_pretty: out of memory");
				}
				out = tmp;
			}
			out[len++] = c;
			break;
		}
	}
	out[len] = '\0';
	return ok_string_owned(out);
}

bool __std_json_validate(char *s) {
	if (!s) {
		return false;
	}
	size_t vi = 0;
	if (!json_validate(s, &vi)) {
		return false;
	}
	while (s[vi] == ' ' || s[vi] == '\t' || s[vi] == '\n' || s[vi] == '\r') {
		vi++;
	}
	return s[vi] == '\0';
}

Result_string_Error __std_json_minify(char *s) {
	if (!s) {
		return err_string("json_minify: null input");
	}
	if (!__std_json_validate(s)) {
		return err_string("json_minify: invalid json");
	}
	size_t n = strlen(s);
	size_t cap = n + 1;
	char *out = (char *)malloc(cap);
	if (!out) {
		return err_string("json_minify: out of memory");
	}
	size_t len = 0;
	bool in_string = false;
	bool escape = false;
	for (size_t i = 0; i < n; i++) {
		char c = s[i];
		if (escape) {
			escape = false;
			out[len++] = c;
			continue;
		}
		if (c == '\\' && in_string) {
			escape = true;
			out[len++] = c;
			continue;
		}
		if (c == '"') {
			in_string = !in_string;
			out[len++] = c;
			continue;
		}
		if (!in_string) {
			if (c == ' ' || c == '\t' || c == '\n' || c == '\r') {
				continue;
			}
		}
		out[len++] = c;
	}
	out[len] = '\0';
	return ok_string_owned(out);
}

static bool json_find_value_range(const char *s, const char *key, size_t *val_start, size_t *val_end);
static bool json_decode_string_at(const char *s, size_t *i, char **out);
static void json_trim_ws(const char *s, size_t *start, size_t *end);
static bool json_parse_int64_simple(const char *s, size_t len, int64_t *out);
static bool json_parse_float_simple(const char *s, size_t len, double *out);

typedef struct BazicSessionEntry {
	char *token;
	char *user;
	time_t expires;
	struct BazicSessionEntry *next;
} BazicSessionEntry;

static BazicSessionEntry *bazic_session_head = NULL;

Result_string_Error __std_json_get_raw(char *s, char *key) {
	if (!s || !key) {
		return err_string("json_get_raw: null input");
	}
	size_t vs = 0;
	size_t ve = 0;
	if (!json_find_value_range(s, key, &vs, &ve)) {
		return err_string("key not found");
	}
	if (ve <= vs) {
		return err_string("json_get_raw: invalid value");
	}
	size_t n = ve - vs;
	char *raw = (char *)malloc(n + 1);
	if (!raw) {
		return err_string("json_get_raw: out of memory");
	}
	memcpy(raw, s + vs, n);
	raw[n] = '\0';
	Result_string_Error min = __std_json_minify(raw);
	free(raw);
	if (!min.is_ok) {
		return min;
	}
	return min;
}

Result_string_Error __std_json_get_string(char *s, char *key) {
	if (!s || !key) {
		return err_string("json_get_string: null input");
	}
	Result_string_Error raw = __std_json_get_raw(s, key);
	if (!raw.is_ok) {
		return err_string(raw.err.message);
	}
	size_t vs = 0;
	size_t ve = strlen(raw.value);
	json_trim_ws(raw.value, &vs, &ve);
	if (raw.value[vs] != '"') {
		return err_string("not a string");
	}
	size_t i = vs;
	char *out = NULL;
	if (!json_decode_string_at(raw.value, &i, &out)) {
		return err_string("json_get_string: invalid string");
	}
	if (!out) {
		return err_string("json_get_string: out of memory");
	}
	return ok_string_owned(out);
}

Result_bool_Error __std_json_get_bool(char *s, char *key) {
	if (!s || !key) {
		return err_bool("json_get_bool: null input");
	}
	Result_string_Error raw = __std_json_get_raw(s, key);
	if (!raw.is_ok) {
		return err_bool(raw.err.message);
	}
	size_t vs = 0;
	size_t ve = strlen(raw.value);
	json_trim_ws(raw.value, &vs, &ve);
	size_t n = ve - vs;
	if (n == 4 && strncmp(raw.value + vs, "true", 4) == 0) {
		return ok_bool(true);
	}
	if (n == 5 && strncmp(raw.value + vs, "false", 5) == 0) {
		return ok_bool(false);
	}
	return err_bool("not a bool");
}

Result_int_Error __std_json_get_int(char *s, char *key) {
	if (!s || !key) {
		return err_int("json_get_int: null input");
	}
	Result_string_Error raw = __std_json_get_raw(s, key);
	if (!raw.is_ok) {
		return err_int(raw.err.message);
	}
	size_t vs = 0;
	size_t ve = strlen(raw.value);
	json_trim_ws(raw.value, &vs, &ve);
	for (size_t i = vs; i < ve; i++) {
		char c = raw.value[i];
		if (c == '.' || c == 'e' || c == 'E') {
			return err_int("not an int");
		}
	}
	int64_t v = 0;
	if (!json_parse_int64_simple(raw.value + vs, ve - vs, &v)) {
		return err_int("not an int");
	}
	return ok_int(v);
}

Result_float_Error __std_json_get_float(char *s, char *key) {
	if (!s || !key) {
		return err_float("json_get_float: null input");
	}
	Result_string_Error raw = __std_json_get_raw(s, key);
	if (!raw.is_ok) {
		return err_float(raw.err.message);
	}
	size_t vs = 0;
	size_t ve = strlen(raw.value);
	json_trim_ws(raw.value, &vs, &ve);
	double v = 0.0;
	if (!json_parse_float_simple(raw.value + vs, ve - vs, &v)) {
		return err_float("not a float");
	}
	return ok_float(v);
}

static void json_skip_ws(const char *s, size_t *i) {
	while (s[*i] == ' ' || s[*i] == '\t' || s[*i] == '\n' || s[*i] == '\r') {
		(*i)++;
	}
}

static void json_trim_ws(const char *s, size_t *start, size_t *end) {
	while (*start < *end && (s[*start] == ' ' || s[*start] == '\t' || s[*start] == '\n' || s[*start] == '\r')) {
		(*start)++;
	}
	while (*end > *start && (s[*end - 1] == ' ' || s[*end - 1] == '\t' || s[*end - 1] == '\n' || s[*end - 1] == '\r')) {
		(*end)--;
	}
}

static bool json_parse_int64_simple(const char *s, size_t len, int64_t *out) {
	if (!s || len == 0) {
		return false;
	}
	int sign = 1;
	size_t i = 0;
	if (s[i] == '-') {
		sign = -1;
		i++;
	}
	if (i >= len) {
		return false;
	}
	int64_t v = 0;
	for (; i < len; i++) {
		char c = s[i];
		if (c < '0' || c > '9') {
			return false;
		}
		int64_t digit = (int64_t)(c - '0');
		if (v > (INT64_MAX - digit) / 10) {
			return false;
		}
		v = v * 10 + digit;
	}
	*out = (sign < 0) ? -v : v;
	return true;
}

static double json_pow10_int(int exp) {
	double result = 1.0;
	double base = 10.0;
	int e = exp < 0 ? -exp : exp;
	while (e > 0) {
		if (e & 1) {
			result *= base;
		}
		base *= base;
		e >>= 1;
	}
	if (exp < 0) {
		return 1.0 / result;
	}
	return result;
}

static bool json_parse_float_simple(const char *s, size_t len, double *out) {
	if (!s || len == 0) {
		return false;
	}
	size_t i = 0;
	int sign = 1;
	if (s[i] == '-') {
		sign = -1;
		i++;
	}
	if (i >= len) {
		return false;
	}
	double v = 0.0;
	int digits = 0;
	while (i < len && s[i] >= '0' && s[i] <= '9') {
		v = v * 10.0 + (double)(s[i] - '0');
		i++;
		digits++;
	}
	int fracDigits = 0;
	if (i < len && s[i] == '.') {
		i++;
		while (i < len && s[i] >= '0' && s[i] <= '9') {
			v = v * 10.0 + (double)(s[i] - '0');
			i++;
			fracDigits++;
		}
	}
	if (digits == 0 && fracDigits == 0) {
		return false;
	}
	int exp = 0;
	if (i < len && (s[i] == 'e' || s[i] == 'E')) {
		i++;
		int expSign = 1;
		if (i < len && (s[i] == '+' || s[i] == '-')) {
			if (s[i] == '-') expSign = -1;
			i++;
		}
		if (i >= len || s[i] < '0' || s[i] > '9') {
			return false;
		}
		while (i < len && s[i] >= '0' && s[i] <= '9') {
			exp = exp * 10 + (int)(s[i] - '0');
			i++;
		}
		exp *= expSign;
	}
	if (i != len) {
		return false;
	}
	exp -= fracDigits;
	v = v * json_pow10_int(exp);
	*out = (sign < 0) ? -v : v;
	return true;
}

static bool json_parse_string(const char *s, size_t *i) {
	if (s[*i] != '"') {
		return false;
	}
	(*i)++;
	for (;;) {
		char c = s[*i];
		if (c == '\0') {
			return false;
		}
		if (c == '"') {
			(*i)++;
			return true;
		}
		if ((unsigned char)c < 0x20) {
			return false;
		}
		if (c == '\\') {
			(*i)++;
			char e = s[*i];
			if (e == '\0') {
				return false;
			}
			switch (e) {
			case '"':
			case '\\':
			case '/':
			case 'b':
			case 'f':
			case 'n':
			case 'r':
			case 't':
				(*i)++;
				break;
			case 'u':
				(*i)++;
				for (int k = 0; k < 4; k++) {
					char h = s[*i];
					if (!((h >= '0' && h <= '9') || (h >= 'a' && h <= 'f') || (h >= 'A' && h <= 'F'))) {
						return false;
					}
					(*i)++;
				}
				break;
			default:
				return false;
			}
			continue;
		}
		(*i)++;
	}
}

static bool json_parse_number(const char *s, size_t *i) {
	size_t start = *i;
	if (s[*i] == '-') {
		(*i)++;
	}
	if (s[*i] == '0') {
		(*i)++;
	} else if (s[*i] >= '1' && s[*i] <= '9') {
		while (s[*i] >= '0' && s[*i] <= '9') {
			(*i)++;
		}
	} else {
		return false;
	}
	if (s[*i] == '.') {
		(*i)++;
		if (!(s[*i] >= '0' && s[*i] <= '9')) {
			return false;
		}
		while (s[*i] >= '0' && s[*i] <= '9') {
			(*i)++;
		}
	}
	if (s[*i] == 'e' || s[*i] == 'E') {
		(*i)++;
		if (s[*i] == '+' || s[*i] == '-') {
			(*i)++;
		}
		if (!(s[*i] >= '0' && s[*i] <= '9')) {
			return false;
		}
		while (s[*i] >= '0' && s[*i] <= '9') {
			(*i)++;
		}
	}
	return *i > start;
}

static bool json_parse_value(const char *s, size_t *i);

static bool json_parse_array(const char *s, size_t *i) {
	if (s[*i] != '[') {
		return false;
	}
	(*i)++;
	json_skip_ws(s, i);
	if (s[*i] == ']') {
		(*i)++;
		return true;
	}
	for (;;) {
		if (!json_parse_value(s, i)) {
			return false;
		}
		json_skip_ws(s, i);
		if (s[*i] == ']') {
			(*i)++;
			return true;
		}
		if (s[*i] != ',') {
			return false;
		}
		(*i)++;
		json_skip_ws(s, i);
	}
}

static bool json_parse_object(const char *s, size_t *i) {
	if (s[*i] != '{') {
		return false;
	}
	(*i)++;
	json_skip_ws(s, i);
	if (s[*i] == '}') {
		(*i)++;
		return true;
	}
	for (;;) {
		if (!json_parse_string(s, i)) {
			return false;
		}
		json_skip_ws(s, i);
		if (s[*i] != ':') {
			return false;
		}
		(*i)++;
		json_skip_ws(s, i);
		if (!json_parse_value(s, i)) {
			return false;
		}
		json_skip_ws(s, i);
		if (s[*i] == '}') {
			(*i)++;
			return true;
		}
		if (s[*i] != ',') {
			return false;
		}
		(*i)++;
		json_skip_ws(s, i);
	}
}

static bool json_parse_value(const char *s, size_t *i) {
	json_skip_ws(s, i);
	char c = s[*i];
	if (c == '"') {
		return json_parse_string(s, i);
	}
	if (c == '{') {
		return json_parse_object(s, i);
	}
	if (c == '[') {
		return json_parse_array(s, i);
	}
	if (c == '-' || (c >= '0' && c <= '9')) {
		return json_parse_number(s, i);
	}
	if (strncmp(&s[*i], "true", 4) == 0) {
		*i += 4;
		return true;
	}
	if (strncmp(&s[*i], "false", 5) == 0) {
		*i += 5;
		return true;
	}
	if (strncmp(&s[*i], "null", 4) == 0) {
		*i += 4;
		return true;
	}
	return false;
}

static bool json_decode_string_at(const char *s, size_t *i, char **out) {
	if (s[*i] != '"') {
		return false;
	}
	(*i)++;
	size_t cap = 16;
	size_t len = 0;
	char *buf = (char *)malloc(cap);
	if (!buf) {
		return false;
	}
	for (;;) {
		char c = s[*i];
		if (c == '\0') {
			free(buf);
			return false;
		}
		if (c == '"') {
			(*i)++;
			buf[len] = '\0';
			*out = buf;
			return true;
		}
		if ((unsigned char)c < 0x20) {
			free(buf);
			return false;
		}
		if (c == '\\') {
			(*i)++;
			char e = s[*i];
			if (e == '\0') {
				free(buf);
				return false;
			}
			char outc = 0;
			switch (e) {
			case '"': outc = '"'; break;
			case '\\': outc = '\\'; break;
			case '/': outc = '/'; break;
			case 'b': outc = '\b'; break;
			case 'f': outc = '\f'; break;
			case 'n': outc = '\n'; break;
			case 'r': outc = '\r'; break;
			case 't': outc = '\t'; break;
			case 'u': {
				(*i)++;
				int code = 0;
				for (int k = 0; k < 4; k++) {
					char h = s[*i];
					int v = 0;
					if (h >= '0' && h <= '9') v = h - '0';
					else if (h >= 'a' && h <= 'f') v = 10 + (h - 'a');
					else if (h >= 'A' && h <= 'F') v = 10 + (h - 'A');
					else { free(buf); return false; }
					code = (code << 4) | v;
					(*i)++;
				}
				if (code >= 0xD800 && code <= 0xDBFF) {
					size_t save = *i;
					if (s[*i] == '\\' && s[*i + 1] == 'u') {
						*i += 2;
						int code2 = 0;
						for (int k = 0; k < 4; k++) {
							char h = s[*i];
							int v = 0;
							if (h >= '0' && h <= '9') v = h - '0';
							else if (h >= 'a' && h <= 'f') v = 10 + (h - 'a');
							else if (h >= 'A' && h <= 'F') v = 10 + (h - 'A');
							else { free(buf); return false; }
							code2 = (code2 << 4) | v;
							(*i)++;
						}
						if (code2 >= 0xDC00 && code2 <= 0xDFFF) {
							code = 0x10000 + (((code - 0xD800) << 10) | (code2 - 0xDC00));
						} else {
							*i = save;
						}
					} else {
						*i = save;
					}
				}
				char tmp[4];
				int tlen = 0;
				if (code <= 0x7F) {
					tmp[tlen++] = (char)code;
				} else if (code <= 0x7FF) {
					tmp[tlen++] = (char)(0xC0 | ((code >> 6) & 0x1F));
					tmp[tlen++] = (char)(0x80 | (code & 0x3F));
				} else if (code <= 0xFFFF) {
					tmp[tlen++] = (char)(0xE0 | ((code >> 12) & 0x0F));
					tmp[tlen++] = (char)(0x80 | ((code >> 6) & 0x3F));
					tmp[tlen++] = (char)(0x80 | (code & 0x3F));
				} else {
					tmp[tlen++] = (char)(0xF0 | ((code >> 18) & 0x07));
					tmp[tlen++] = (char)(0x80 | ((code >> 12) & 0x3F));
					tmp[tlen++] = (char)(0x80 | ((code >> 6) & 0x3F));
					tmp[tlen++] = (char)(0x80 | (code & 0x3F));
				}
				while (len + (size_t)tlen + 1 > cap) {
					cap *= 2;
					char *nb = (char *)realloc(buf, cap);
					if (!nb) { free(buf); return false; }
					buf = nb;
				}
				for (int k = 0; k < tlen; k++) {
					buf[len++] = tmp[k];
				}
				continue;
			}
			default:
				free(buf);
				return false;
			}
			(*i)++;
			if (len + 2 > cap) {
				cap *= 2;
				char *nb = (char *)realloc(buf, cap);
				if (!nb) { free(buf); return false; }
				buf = nb;
			}
			buf[len++] = outc;
			continue;
		}
		if (len + 2 > cap) {
			cap *= 2;
			char *nb = (char *)realloc(buf, cap);
			if (!nb) { free(buf); return false; }
			buf = nb;
		}
		buf[len++] = c;
		(*i)++;
	}
}

static bool json_find_value_range(const char *s, const char *key, size_t *val_start, size_t *val_end) {
	if (!s || !key) {
		return false;
	}
	size_t i = 0;
	json_skip_ws(s, &i);
	if (s[i] != '{') {
		return false;
	}
	i++;
	json_skip_ws(s, &i);
	if (s[i] == '}') {
		return false;
	}
	for (;;) {
		if (s[i] != '"') {
			return false;
		}
		char *decoded = NULL;
		if (!json_decode_string_at(s, &i, &decoded)) {
			free(decoded);
			return false;
		}
		bool match = (decoded && strcmp(decoded, key) == 0);
		free(decoded);
		json_skip_ws(s, &i);
		if (s[i] != ':') {
			return false;
		}
		i++;
		json_skip_ws(s, &i);
		size_t vstart = i;
		if (!json_parse_value(s, &i)) {
			return false;
		}
		size_t vend = i;
		if (match) {
			*val_start = vstart;
			*val_end = vend;
			return true;
		}
		json_skip_ws(s, &i);
		if (s[i] == ',') {
			i++;
			json_skip_ws(s, &i);
			continue;
		}
		if (s[i] == '}') {
			return false;
		}
		return false;
	}
}

static bool json_validate(const char *s, size_t *i) {
	if (!s) {
		return false;
	}
	return json_parse_value(s, i);
}

#ifndef BAZIC_RT_CORE_ONLY

Result_string_Error __std_http_get(char *url) {
	return __std_http_get_opts(url, 5000, 15000, "", "Bazic/1.0", false, "");
}

Result_string_Error __std_http_get_opts(char *url, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, bool tls_insecure, char *ca_bundle_pem) {
#ifdef _WIN32
	if (!url) {
		return err_string("http_get: null url");
	}
	if (ca_bundle_pem && ca_bundle_pem[0] != '\0') {
		return err_string("http_get: custom CA bundle not supported on Windows");
	}
	wchar_t *wurl = utf8_to_wide(url);
	if (!wurl) {
		return err_string("http_get: url conversion failed");
	}
	URL_COMPONENTS parts;
	memset(&parts, 0, sizeof(parts));
	parts.dwStructSize = sizeof(parts);
	parts.dwSchemeLength = (DWORD)-1;
	parts.dwHostNameLength = (DWORD)-1;
	parts.dwUrlPathLength = (DWORD)-1;
	parts.dwExtraInfoLength = (DWORD)-1;
	if (!WinHttpCrackUrl(wurl, 0, 0, &parts)) {
		free(wurl);
		return err_string("http_get: invalid url");
	}
	const char *ua = (user_agent && user_agent[0] != '\0') ? user_agent : "Bazic/1.0";
	wchar_t *wua = utf8_to_wide(ua);
	if (!wua) {
		free(wurl);
		return err_string("http_get: user agent conversion failed");
	}
	HINTERNET hSession = WinHttpOpen(wua, WINHTTP_ACCESS_TYPE_DEFAULT_PROXY, NULL, NULL, 0);
	if (!hSession) {
		free(wurl);
		free(wua);
		char *msg = win_last_error();
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	HINTERNET hConnect = WinHttpConnect(hSession, parts.lpszHostName, parts.nPort, 0);
	if (!hConnect) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	DWORD flags = 0;
	if (parts.nScheme == INTERNET_SCHEME_HTTPS) {
		flags |= WINHTTP_FLAG_SECURE;
	}
	wchar_t path[2048];
	path[0] = L'\0';
	if (parts.lpszUrlPath && parts.dwUrlPathLength > 0) {
		wcsncat(path, parts.lpszUrlPath, parts.dwUrlPathLength);
	}
	if (parts.lpszExtraInfo && parts.dwExtraInfoLength > 0) {
		wcsncat(path, parts.lpszExtraInfo, parts.dwExtraInfoLength);
	}
	if (wcslen(path) == 0) {
		wcscpy(path, L"/");
	}
	HINTERNET hRequest = WinHttpOpenRequest(hConnect, L"GET", path, NULL, WINHTTP_NO_REFERER, WINHTTP_DEFAULT_ACCEPT_TYPES, flags);
	if (!hRequest) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	int ct = (int)(connect_timeout_ms > 0 ? connect_timeout_ms : 5000);
	int tt = (int)(timeout_ms > 0 ? timeout_ms : 15000);
	WinHttpSetTimeouts(hRequest, ct, ct, tt, tt);
	if (tls_insecure) {
		DWORD flags = SECURITY_FLAG_IGNORE_CERT_CN_INVALID |
			SECURITY_FLAG_IGNORE_CERT_DATE_INVALID |
			SECURITY_FLAG_IGNORE_UNKNOWN_CA |
			SECURITY_FLAG_IGNORE_CERT_WRONG_USAGE;
		WinHttpSetOption(hRequest, WINHTTP_OPTION_SECURITY_FLAGS, &flags, sizeof(flags));
	}
	char *hdrBlock = build_header_block(hdrs, "*/*", "");
	if (hdrBlock) {
		wchar_t *whdr = utf8_to_wide(hdrBlock);
		if (whdr) {
			WinHttpAddRequestHeaders(hRequest, whdr, (DWORD)-1L, WINHTTP_ADDREQ_FLAG_ADD);
			free(whdr);
		}
		free(hdrBlock);
	}
	BOOL ok = WinHttpSendRequest(hRequest, WINHTTP_NO_ADDITIONAL_HEADERS, 0, WINHTTP_NO_REQUEST_DATA, 0, 0, 0);
	if (!ok || !WinHttpReceiveResponse(hRequest, NULL)) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hRequest);
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	size_t cap = 4096;
	size_t len = 0;
	char *buf = (char *)malloc(cap);
	if (!buf) {
		WinHttpCloseHandle(hRequest);
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		return err_string("http_get: out of memory");
	}
	buf[0] = '\0';
	for (;;) {
		DWORD available = 0;
		if (!WinHttpQueryDataAvailable(hRequest, &available)) {
			char *msg = win_last_error();
			free(buf);
			WinHttpCloseHandle(hRequest);
			WinHttpCloseHandle(hConnect);
			WinHttpCloseHandle(hSession);
			free(wurl);
			free(wua);
			Result_string_Error r = err_string(msg);
			free(msg);
			return r;
		}
		if (available == 0) {
			break;
		}
		if (len + available + 1 > cap) {
			size_t next = cap * 2;
			while (len + available + 1 > next) {
				next *= 2;
			}
			char *tmp = (char *)realloc(buf, next);
			if (!tmp) {
				free(buf);
				WinHttpCloseHandle(hRequest);
				WinHttpCloseHandle(hConnect);
				WinHttpCloseHandle(hSession);
				free(wurl);
				free(wua);
				return err_string("http_get: out of memory");
			}
			buf = tmp;
			cap = next;
		}
		DWORD read = 0;
		if (!WinHttpReadData(hRequest, buf + len, available, &read)) {
			char *msg = win_last_error();
			free(buf);
			WinHttpCloseHandle(hRequest);
			WinHttpCloseHandle(hConnect);
			WinHttpCloseHandle(hSession);
			free(wurl);
			free(wua);
			Result_string_Error r = err_string(msg);
			free(msg);
			return r;
		}
		len += read;
		buf[len] = '\0';
	}
	WinHttpCloseHandle(hRequest);
	WinHttpCloseHandle(hConnect);
	WinHttpCloseHandle(hSession);
	free(wurl);
	free(wua);
	return ok_string_owned(buf);
#else
	if (!url) {
		return err_string("http_get: null url");
	}
	static bool curl_inited = false;
	if (!curl_inited) {
		curl_global_init(CURL_GLOBAL_DEFAULT);
		curl_inited = true;
	}
	CURL *curl = curl_easy_init();
	if (!curl) {
		return err_string("http_get: curl init failed");
	}
	struct {
		char *buf;
		size_t len;
		size_t cap;
	} ctx = {0};
	curl_easy_setopt(curl, CURLOPT_URL, url);
	curl_easy_setopt(curl, CURLOPT_FOLLOWLOCATION, 1L);
	curl_easy_setopt(curl, CURLOPT_CONNECTTIMEOUT_MS, (long)(connect_timeout_ms > 0 ? connect_timeout_ms : 5000));
	curl_easy_setopt(curl, CURLOPT_TIMEOUT_MS, (long)(timeout_ms > 0 ? timeout_ms : 15000));
	curl_easy_setopt(curl, CURLOPT_USERAGENT, (user_agent && user_agent[0] != '\0') ? user_agent : "Bazic/1.0");
	if (tls_insecure) {
		curl_easy_setopt(curl, CURLOPT_SSL_VERIFYPEER, 0L);
		curl_easy_setopt(curl, CURLOPT_SSL_VERIFYHOST, 0L);
	}
	char *ca_path = NULL;
	if (ca_bundle_pem && ca_bundle_pem[0] != '\0') {
		ca_path = write_temp_ca(ca_bundle_pem);
		if (!ca_path) {
			curl_easy_cleanup(curl);
			return err_string("http_get: failed to write CA bundle");
		}
		curl_easy_setopt(curl, CURLOPT_CAINFO, ca_path);
	}
	struct curl_slist *headers = NULL;
	if (hdrs && hdrs[0] != '\0') {
		char *copy = bazic_strdup(hdrs);
		char *line = strtok(copy, "\n");
		while (line) {
			while (*line == ' ' || *line == '\t') { line++; }
			if (*line != '\0') {
				headers = curl_slist_append(headers, line);
			}
			line = strtok(NULL, "\n");
		}
		free(copy);
	}
	headers = curl_slist_append(headers, "Accept: */*");
	curl_easy_setopt(curl, CURLOPT_HTTPHEADER, headers);
	curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, curl_write_cb);
	curl_easy_setopt(curl, CURLOPT_WRITEDATA, &ctx);
	CURLcode res = curl_easy_perform(curl);
	if (res != CURLE_OK) {
		const char *msg = curl_easy_strerror(res);
		curl_slist_free_all(headers);
		curl_easy_cleanup(curl);
		if (ca_path) {
			unlink(ca_path);
			free(ca_path);
		}
		if (ctx.buf) {
			free(ctx.buf);
		}
		return err_string(msg);
	}
	curl_slist_free_all(headers);
	curl_easy_cleanup(curl);
	if (ca_path) {
		unlink(ca_path);
		free(ca_path);
	}
	if (!ctx.buf) {
		return ok_string("");
	}
	return ok_string_owned(ctx.buf);
#endif
}

Result_string_Error __std_http_post(char *url, char *body) {
	return __std_http_post_opts(url, body, 5000, 15000, "", "Bazic/1.0", "text/plain; charset=utf-8", false, "");
}

Result_string_Error __std_http_post_opts(char *url, char *body, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, char *content_type, bool tls_insecure, char *ca_bundle_pem) {
#ifdef _WIN32
	if (!url) {
		return err_string("http_post: null url");
	}
	if (!body) {
		body = "";
	}
	if (ca_bundle_pem && ca_bundle_pem[0] != '\0') {
		return err_string("http_post: custom CA bundle not supported on Windows");
	}
	wchar_t *wurl = utf8_to_wide(url);
	if (!wurl) {
		return err_string("http_post: url conversion failed");
	}
	URL_COMPONENTS parts;
	memset(&parts, 0, sizeof(parts));
	parts.dwStructSize = sizeof(parts);
	parts.dwSchemeLength = (DWORD)-1;
	parts.dwHostNameLength = (DWORD)-1;
	parts.dwUrlPathLength = (DWORD)-1;
	parts.dwExtraInfoLength = (DWORD)-1;
	if (!WinHttpCrackUrl(wurl, 0, 0, &parts)) {
		free(wurl);
		return err_string("http_post: invalid url");
	}
	const char *ua = (user_agent && user_agent[0] != '\0') ? user_agent : "Bazic/1.0";
	wchar_t *wua = utf8_to_wide(ua);
	if (!wua) {
		free(wurl);
		return err_string("http_post: user agent conversion failed");
	}
	HINTERNET hSession = WinHttpOpen(wua, WINHTTP_ACCESS_TYPE_DEFAULT_PROXY, NULL, NULL, 0);
	if (!hSession) {
		free(wurl);
		free(wua);
		char *msg = win_last_error();
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	HINTERNET hConnect = WinHttpConnect(hSession, parts.lpszHostName, parts.nPort, 0);
	if (!hConnect) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	DWORD flags = 0;
	if (parts.nScheme == INTERNET_SCHEME_HTTPS) {
		flags |= WINHTTP_FLAG_SECURE;
	}
	wchar_t path[2048];
	path[0] = L'\0';
	if (parts.lpszUrlPath && parts.dwUrlPathLength > 0) {
		wcsncat(path, parts.lpszUrlPath, parts.dwUrlPathLength);
	}
	if (parts.lpszExtraInfo && parts.dwExtraInfoLength > 0) {
		wcsncat(path, parts.lpszExtraInfo, parts.dwExtraInfoLength);
	}
	if (wcslen(path) == 0) {
		wcscpy(path, L"/");
	}
	HINTERNET hRequest = WinHttpOpenRequest(hConnect, L"POST", path, NULL, WINHTTP_NO_REFERER, WINHTTP_DEFAULT_ACCEPT_TYPES, flags);
	if (!hRequest) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	int ct = (int)(connect_timeout_ms > 0 ? connect_timeout_ms : 5000);
	int tt = (int)(timeout_ms > 0 ? timeout_ms : 15000);
	WinHttpSetTimeouts(hRequest, ct, ct, tt, tt);
	if (tls_insecure) {
		DWORD flags = SECURITY_FLAG_IGNORE_CERT_CN_INVALID |
			SECURITY_FLAG_IGNORE_CERT_DATE_INVALID |
			SECURITY_FLAG_IGNORE_UNKNOWN_CA |
			SECURITY_FLAG_IGNORE_CERT_WRONG_USAGE;
		WinHttpSetOption(hRequest, WINHTTP_OPTION_SECURITY_FLAGS, &flags, sizeof(flags));
	}
	const char *ctHeader = (content_type && content_type[0] != '\0') ? content_type : "text/plain; charset=utf-8";
	char *hdrBlock = build_header_block(hdrs, "*/*", ctHeader);
	wchar_t *whdr = NULL;
	if (hdrBlock) {
		whdr = utf8_to_wide(hdrBlock);
	}
	DWORD bodyLen = (DWORD)strlen(body);
	BOOL ok = WinHttpSendRequest(hRequest, whdr ? whdr : WINHTTP_NO_ADDITIONAL_HEADERS, whdr ? (DWORD)-1L : 0, (LPVOID)body, bodyLen, bodyLen, 0);
	if (whdr) {
		free(whdr);
	}
	if (hdrBlock) {
		free(hdrBlock);
	}
	if (!ok || !WinHttpReceiveResponse(hRequest, NULL)) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hRequest);
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	size_t cap = 4096;
	size_t len = 0;
	char *buf = (char *)malloc(cap);
	if (!buf) {
		WinHttpCloseHandle(hRequest);
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		return err_string("http_post: out of memory");
	}
	buf[0] = '\0';
	for (;;) {
		DWORD available = 0;
		if (!WinHttpQueryDataAvailable(hRequest, &available)) {
			char *msg = win_last_error();
			free(buf);
			WinHttpCloseHandle(hRequest);
			WinHttpCloseHandle(hConnect);
			WinHttpCloseHandle(hSession);
			free(wurl);
			free(wua);
			Result_string_Error r = err_string(msg);
			free(msg);
			return r;
		}
		if (available == 0) {
			break;
		}
		if (len + available + 1 > cap) {
			size_t next = cap * 2;
			while (len + available + 1 > next) {
				next *= 2;
			}
			char *tmp = (char *)realloc(buf, next);
			if (!tmp) {
				free(buf);
				WinHttpCloseHandle(hRequest);
				WinHttpCloseHandle(hConnect);
				WinHttpCloseHandle(hSession);
				free(wurl);
				free(wua);
				return err_string("http_post: out of memory");
			}
			buf = tmp;
			cap = next;
		}
		DWORD read = 0;
		if (!WinHttpReadData(hRequest, buf + len, available, &read)) {
			char *msg = win_last_error();
			free(buf);
			WinHttpCloseHandle(hRequest);
			WinHttpCloseHandle(hConnect);
			WinHttpCloseHandle(hSession);
			free(wurl);
			free(wua);
			Result_string_Error r = err_string(msg);
			free(msg);
			return r;
		}
		len += read;
		buf[len] = '\0';
	}
	WinHttpCloseHandle(hRequest);
	WinHttpCloseHandle(hConnect);
	WinHttpCloseHandle(hSession);
	free(wurl);
	free(wua);
	return ok_string_owned(buf);
#else
	if (!url) {
		return err_string("http_post: null url");
	}
	if (!body) {
		body = "";
	}
	static bool curl_inited = false;
	if (!curl_inited) {
		curl_global_init(CURL_GLOBAL_DEFAULT);
		curl_inited = true;
	}
	CURL *curl = curl_easy_init();
	if (!curl) {
		return err_string("http_post: curl init failed");
	}
	struct {
		char *buf;
		size_t len;
		size_t cap;
	} ctx = {0};
	curl_easy_setopt(curl, CURLOPT_URL, url);
	curl_easy_setopt(curl, CURLOPT_POST, 1L);
	curl_easy_setopt(curl, CURLOPT_POSTFIELDS, body);
	curl_easy_setopt(curl, CURLOPT_POSTFIELDSIZE, (long)strlen(body));
	curl_easy_setopt(curl, CURLOPT_FOLLOWLOCATION, 1L);
	curl_easy_setopt(curl, CURLOPT_CONNECTTIMEOUT_MS, (long)(connect_timeout_ms > 0 ? connect_timeout_ms : 5000));
	curl_easy_setopt(curl, CURLOPT_TIMEOUT_MS, (long)(timeout_ms > 0 ? timeout_ms : 15000));
	curl_easy_setopt(curl, CURLOPT_USERAGENT, (user_agent && user_agent[0] != '\0') ? user_agent : "Bazic/1.0");
	if (tls_insecure) {
		curl_easy_setopt(curl, CURLOPT_SSL_VERIFYPEER, 0L);
		curl_easy_setopt(curl, CURLOPT_SSL_VERIFYHOST, 0L);
	}
	char *ca_path = NULL;
	if (ca_bundle_pem && ca_bundle_pem[0] != '\0') {
		ca_path = write_temp_ca(ca_bundle_pem);
		if (!ca_path) {
			curl_easy_cleanup(curl);
			return err_string("http_post: failed to write CA bundle");
		}
		curl_easy_setopt(curl, CURLOPT_CAINFO, ca_path);
	}
	struct curl_slist *headers = NULL;
	if (hdrs && hdrs[0] != '\0') {
		char *copy = bazic_strdup(hdrs);
		char *line = strtok(copy, "\n");
		while (line) {
			while (*line == ' ' || *line == '\t') { line++; }
			if (*line != '\0') {
				headers = curl_slist_append(headers, line);
			}
			line = strtok(NULL, "\n");
		}
		free(copy);
	}
	if (content_type && content_type[0] != '\0') {
		char ctLine[256];
		snprintf(ctLine, sizeof(ctLine), "Content-Type: %s", content_type);
		headers = curl_slist_append(headers, ctLine);
	} else {
		headers = curl_slist_append(headers, "Content-Type: text/plain; charset=utf-8");
	}
	headers = curl_slist_append(headers, "Accept: */*");
	curl_easy_setopt(curl, CURLOPT_HTTPHEADER, headers);
	curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, curl_write_cb);
	curl_easy_setopt(curl, CURLOPT_WRITEDATA, &ctx);
	CURLcode res = curl_easy_perform(curl);
	if (res != CURLE_OK) {
		const char *msg = curl_easy_strerror(res);
		curl_slist_free_all(headers);
		curl_easy_cleanup(curl);
		if (ca_path) {
			unlink(ca_path);
			free(ca_path);
		}
		if (ctx.buf) {
			free(ctx.buf);
		}
		return err_string(msg);
	}
	curl_slist_free_all(headers);
	curl_easy_cleanup(curl);
	if (ca_path) {
		unlink(ca_path);
		free(ca_path);
	}
	if (!ctx.buf) {
		return ok_string("");
	}
	return ok_string_owned(ctx.buf);
#endif
}

Result_string_Error __std_http_request(char *method, char *url, char *body, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, char *content_type, bool tls_insecure, char *ca_bundle_pem) {
	if (!method || method[0] == '\0') {
		method = "GET";
	}
	if (!url) {
		return err_string("http_request: null url");
	}
#ifdef _WIN32
	if (ca_bundle_pem && ca_bundle_pem[0] != '\0') {
		return err_string("http_request: custom CA bundle not supported on Windows");
	}
	wchar_t *wurl = utf8_to_wide(url);
	if (!wurl) {
		return err_string("http_request: url conversion failed");
	}
	URL_COMPONENTS parts;
	memset(&parts, 0, sizeof(parts));
	parts.dwStructSize = sizeof(parts);
	parts.dwSchemeLength = (DWORD)-1;
	parts.dwHostNameLength = (DWORD)-1;
	parts.dwUrlPathLength = (DWORD)-1;
	parts.dwExtraInfoLength = (DWORD)-1;
	if (!WinHttpCrackUrl(wurl, 0, 0, &parts)) {
		free(wurl);
		return err_string("http_request: invalid url");
	}
	const char *ua = (user_agent && user_agent[0] != '\0') ? user_agent : "Bazic/1.0";
	wchar_t *wua = utf8_to_wide(ua);
	if (!wua) {
		free(wurl);
		return err_string("http_request: user agent conversion failed");
	}
	HINTERNET hSession = WinHttpOpen(wua, WINHTTP_ACCESS_TYPE_DEFAULT_PROXY, NULL, NULL, 0);
	if (!hSession) {
		free(wurl);
		free(wua);
		char *msg = win_last_error();
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	HINTERNET hConnect = WinHttpConnect(hSession, parts.lpszHostName, parts.nPort, 0);
	if (!hConnect) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	DWORD flags = 0;
	if (parts.nScheme == INTERNET_SCHEME_HTTPS) {
		flags |= WINHTTP_FLAG_SECURE;
	}
	wchar_t path[2048];
	path[0] = L'\0';
	if (parts.lpszUrlPath && parts.dwUrlPathLength > 0) {
		wcsncat(path, parts.lpszUrlPath, parts.dwUrlPathLength);
	}
	if (parts.lpszExtraInfo && parts.dwExtraInfoLength > 0) {
		wcsncat(path, parts.lpszExtraInfo, parts.dwExtraInfoLength);
	}
	if (wcslen(path) == 0) {
		wcscpy(path, L"/");
	}
	wchar_t *wmethod = utf8_to_wide(method);
	if (!wmethod) {
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		return err_string("http_request: method conversion failed");
	}
	HINTERNET hRequest = WinHttpOpenRequest(hConnect, wmethod, path, NULL, WINHTTP_NO_REFERER, WINHTTP_DEFAULT_ACCEPT_TYPES, flags);
	free(wmethod);
	if (!hRequest) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	int ct = (int)(connect_timeout_ms > 0 ? connect_timeout_ms : 5000);
	int tt = (int)(timeout_ms > 0 ? timeout_ms : 15000);
	WinHttpSetTimeouts(hRequest, ct, ct, tt, tt);
	if (tls_insecure) {
		DWORD flags = SECURITY_FLAG_IGNORE_CERT_CN_INVALID |
			SECURITY_FLAG_IGNORE_CERT_DATE_INVALID |
			SECURITY_FLAG_IGNORE_UNKNOWN_CA |
			SECURITY_FLAG_IGNORE_CERT_WRONG_USAGE;
		WinHttpSetOption(hRequest, WINHTTP_OPTION_SECURITY_FLAGS, &flags, sizeof(flags));
	}
	const char *ctHeader = (content_type && content_type[0] != '\0') ? content_type : "text/plain; charset=utf-8";
	char *hdrBlock = build_header_block(hdrs, "*/*", ctHeader);
	wchar_t *whdr = NULL;
	if (hdrBlock) {
		whdr = utf8_to_wide(hdrBlock);
	}
	DWORD bodyLen = (DWORD)(body ? strlen(body) : 0);
	BOOL ok = WinHttpSendRequest(hRequest, whdr ? whdr : WINHTTP_NO_ADDITIONAL_HEADERS, whdr ? (DWORD)-1L : 0, body ? (LPVOID)body : WINHTTP_NO_REQUEST_DATA, bodyLen, bodyLen, 0);
	if (whdr) {
		free(whdr);
	}
	if (hdrBlock) {
		free(hdrBlock);
	}
	if (!ok || !WinHttpReceiveResponse(hRequest, NULL)) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hRequest);
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_string_Error r = err_string(msg);
		free(msg);
		return r;
	}
	size_t cap = 4096;
	size_t len = 0;
	char *buf = (char *)malloc(cap);
	if (!buf) {
		WinHttpCloseHandle(hRequest);
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		return err_string("http_request: out of memory");
	}
	buf[0] = '\0';
	for (;;) {
		DWORD available = 0;
		if (!WinHttpQueryDataAvailable(hRequest, &available)) {
			char *msg = win_last_error();
			free(buf);
			WinHttpCloseHandle(hRequest);
			WinHttpCloseHandle(hConnect);
			WinHttpCloseHandle(hSession);
			free(wurl);
			free(wua);
			Result_string_Error r = err_string(msg);
			free(msg);
			return r;
		}
		if (available == 0) {
			break;
		}
		if (len + available + 1 > cap) {
			size_t next = cap * 2;
			while (len + available + 1 > next) {
				next *= 2;
			}
			char *tmp = (char *)realloc(buf, next);
			if (!tmp) {
				free(buf);
				WinHttpCloseHandle(hRequest);
				WinHttpCloseHandle(hConnect);
				WinHttpCloseHandle(hSession);
				free(wurl);
				free(wua);
				return err_string("http_request: out of memory");
			}
			buf = tmp;
			cap = next;
		}
		DWORD read = 0;
		if (!WinHttpReadData(hRequest, buf + len, available, &read)) {
			char *msg = win_last_error();
			free(buf);
			WinHttpCloseHandle(hRequest);
			WinHttpCloseHandle(hConnect);
			WinHttpCloseHandle(hSession);
			free(wurl);
			free(wua);
			Result_string_Error r = err_string(msg);
			free(msg);
			return r;
		}
		len += read;
		buf[len] = '\0';
	}
	WinHttpCloseHandle(hRequest);
	WinHttpCloseHandle(hConnect);
	WinHttpCloseHandle(hSession);
	free(wurl);
	free(wua);
	return ok_string_owned(buf);
#else
	static bool curl_inited = false;
	if (!curl_inited) {
		curl_global_init(CURL_GLOBAL_DEFAULT);
		curl_inited = true;
	}
	CURL *curl = curl_easy_init();
	if (!curl) {
		return err_string("http_request: curl init failed");
	}
	struct {
		char *buf;
		size_t len;
		size_t cap;
	} ctx = {0};
	curl_easy_setopt(curl, CURLOPT_URL, url);
	curl_easy_setopt(curl, CURLOPT_CUSTOMREQUEST, method);
	if (body && body[0] != '\0') {
		curl_easy_setopt(curl, CURLOPT_POSTFIELDS, body);
		curl_easy_setopt(curl, CURLOPT_POSTFIELDSIZE, (long)strlen(body));
	}
	curl_easy_setopt(curl, CURLOPT_FOLLOWLOCATION, 1L);
	curl_easy_setopt(curl, CURLOPT_CONNECTTIMEOUT_MS, (long)(connect_timeout_ms > 0 ? connect_timeout_ms : 5000));
	curl_easy_setopt(curl, CURLOPT_TIMEOUT_MS, (long)(timeout_ms > 0 ? timeout_ms : 15000));
	curl_easy_setopt(curl, CURLOPT_USERAGENT, (user_agent && user_agent[0] != '\0') ? user_agent : "Bazic/1.0");
	if (tls_insecure) {
		curl_easy_setopt(curl, CURLOPT_SSL_VERIFYPEER, 0L);
		curl_easy_setopt(curl, CURLOPT_SSL_VERIFYHOST, 0L);
	}
	char *ca_path = NULL;
	if (ca_bundle_pem && ca_bundle_pem[0] != '\0') {
		ca_path = write_temp_ca(ca_bundle_pem);
		if (!ca_path) {
			curl_easy_cleanup(curl);
			return err_string("http_request: failed to write CA bundle");
		}
		curl_easy_setopt(curl, CURLOPT_CAINFO, ca_path);
	}
	struct curl_slist *headers = NULL;
	if (hdrs && hdrs[0] != '\0') {
		char *copy = bazic_strdup(hdrs);
		char *line = strtok(copy, "\n");
		while (line) {
			while (*line == ' ' || *line == '\t') { line++; }
			if (*line != '\0') {
				headers = curl_slist_append(headers, line);
			}
			line = strtok(NULL, "\n");
		}
		free(copy);
	}
	if (content_type && content_type[0] != '\0') {
		char ctLine[256];
		snprintf(ctLine, sizeof(ctLine), "Content-Type: %s", content_type);
		headers = curl_slist_append(headers, ctLine);
	}
	headers = curl_slist_append(headers, "Accept: */*");
	curl_easy_setopt(curl, CURLOPT_HTTPHEADER, headers);
	curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, curl_write_cb);
	curl_easy_setopt(curl, CURLOPT_WRITEDATA, &ctx);
	CURLcode res = curl_easy_perform(curl);
	if (res != CURLE_OK) {
		const char *msg = curl_easy_strerror(res);
		curl_slist_free_all(headers);
		curl_easy_cleanup(curl);
		if (ca_path) {
			unlink(ca_path);
			free(ca_path);
		}
		if (ctx.buf) {
			free(ctx.buf);
		}
		return err_string(msg);
	}
	curl_slist_free_all(headers);
	curl_easy_cleanup(curl);
	if (ca_path) {
		unlink(ca_path);
		free(ca_path);
	}
	if (!ctx.buf) {
		return ok_string("");
	}
	return ok_string_owned(ctx.buf);
#endif
}

Result_HttpResponse_Error __std_http_get_opts_resp(char *url, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, bool tls_insecure, char *ca_bundle_pem) {
	return __std_http_request_resp("GET", url, NULL, connect_timeout_ms, timeout_ms, hdrs, user_agent, "", tls_insecure, ca_bundle_pem);
}

Result_HttpResponse_Error __std_http_post_opts_resp(char *url, char *body, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, char *content_type, bool tls_insecure, char *ca_bundle_pem) {
	return __std_http_request_resp("POST", url, body, connect_timeout_ms, timeout_ms, hdrs, user_agent, content_type, tls_insecure, ca_bundle_pem);
}

Result_HttpResponse_Error __std_http_request_resp(char *method, char *url, char *body, int64_t connect_timeout_ms, int64_t timeout_ms, char *hdrs, char *user_agent, char *content_type, bool tls_insecure, char *ca_bundle_pem) {
	if (!method || method[0] == '\0') {
		method = "GET";
	}
	if (!url) {
		return err_http_response("http_request: null url");
	}
#ifdef _WIN32
	if (ca_bundle_pem && ca_bundle_pem[0] != '\0') {
		return err_http_response("http_request: custom CA bundle not supported on Windows");
	}
	wchar_t *wurl = utf8_to_wide(url);
	if (!wurl) {
		return err_http_response("http_request: url conversion failed");
	}
	URL_COMPONENTS parts;
	memset(&parts, 0, sizeof(parts));
	parts.dwStructSize = sizeof(parts);
	parts.dwSchemeLength = (DWORD)-1;
	parts.dwHostNameLength = (DWORD)-1;
	parts.dwUrlPathLength = (DWORD)-1;
	parts.dwExtraInfoLength = (DWORD)-1;
	if (!WinHttpCrackUrl(wurl, 0, 0, &parts)) {
		free(wurl);
		return err_http_response("http_request: invalid url");
	}
	const char *ua = (user_agent && user_agent[0] != '\0') ? user_agent : "Bazic/1.0";
	wchar_t *wua = utf8_to_wide(ua);
	if (!wua) {
		free(wurl);
		return err_http_response("http_request: user agent conversion failed");
	}
	HINTERNET hSession = WinHttpOpen(wua, WINHTTP_ACCESS_TYPE_DEFAULT_PROXY, NULL, NULL, 0);
	if (!hSession) {
		free(wurl);
		free(wua);
		char *msg = win_last_error();
		Result_HttpResponse_Error r = err_http_response(msg);
		free(msg);
		return r;
	}
	HINTERNET hConnect = WinHttpConnect(hSession, parts.lpszHostName, parts.nPort, 0);
	if (!hConnect) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_HttpResponse_Error r = err_http_response(msg);
		free(msg);
		return r;
	}
	DWORD flags = 0;
	if (parts.nScheme == INTERNET_SCHEME_HTTPS) {
		flags |= WINHTTP_FLAG_SECURE;
	}
	wchar_t path[2048];
	path[0] = L'\0';
	if (parts.lpszUrlPath && parts.dwUrlPathLength > 0) {
		wcsncat(path, parts.lpszUrlPath, parts.dwUrlPathLength);
	}
	if (parts.lpszExtraInfo && parts.dwExtraInfoLength > 0) {
		wcsncat(path, parts.lpszExtraInfo, parts.dwExtraInfoLength);
	}
	if (wcslen(path) == 0) {
		wcscpy(path, L"/");
	}
	wchar_t *wmethod = utf8_to_wide(method);
	if (!wmethod) {
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		return err_http_response("http_request: method conversion failed");
	}
	HINTERNET hRequest = WinHttpOpenRequest(hConnect, wmethod, path, NULL, WINHTTP_NO_REFERER, WINHTTP_DEFAULT_ACCEPT_TYPES, flags);
	free(wmethod);
	if (!hRequest) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_HttpResponse_Error r = err_http_response(msg);
		free(msg);
		return r;
	}
	int ct = (int)(connect_timeout_ms > 0 ? connect_timeout_ms : 5000);
	int tt = (int)(timeout_ms > 0 ? timeout_ms : 15000);
	WinHttpSetTimeouts(hRequest, ct, ct, tt, tt);
	if (tls_insecure) {
		DWORD secFlags = SECURITY_FLAG_IGNORE_CERT_CN_INVALID |
			SECURITY_FLAG_IGNORE_CERT_DATE_INVALID |
			SECURITY_FLAG_IGNORE_UNKNOWN_CA |
			SECURITY_FLAG_IGNORE_CERT_WRONG_USAGE;
		WinHttpSetOption(hRequest, WINHTTP_OPTION_SECURITY_FLAGS, &secFlags, sizeof(secFlags));
	}
	const char *ctHeader = (content_type && content_type[0] != '\0') ? content_type : "text/plain; charset=utf-8";
	char *hdrBlock = build_header_block(hdrs, "*/*", ctHeader);
	wchar_t *whdr = NULL;
	if (hdrBlock) {
		whdr = utf8_to_wide(hdrBlock);
	}
	DWORD bodyLen = (DWORD)(body ? strlen(body) : 0);
	BOOL ok = WinHttpSendRequest(hRequest, whdr ? whdr : WINHTTP_NO_ADDITIONAL_HEADERS, whdr ? (DWORD)-1L : 0, body ? (LPVOID)body : WINHTTP_NO_REQUEST_DATA, bodyLen, bodyLen, 0);
	if (whdr) {
		free(whdr);
	}
	if (hdrBlock) {
		free(hdrBlock);
	}
	if (!ok || !WinHttpReceiveResponse(hRequest, NULL)) {
		char *msg = win_last_error();
		WinHttpCloseHandle(hRequest);
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		Result_HttpResponse_Error r = err_http_response(msg);
		free(msg);
		return r;
	}
	DWORD status = 0;
	DWORD statusSize = sizeof(status);
	WinHttpQueryHeaders(hRequest, WINHTTP_QUERY_STATUS_CODE | WINHTTP_QUERY_FLAG_NUMBER, WINHTTP_HEADER_NAME_BY_INDEX, &status, &statusSize, WINHTTP_NO_HEADER_INDEX);
	DWORD rawSize = 0;
	WinHttpQueryHeaders(hRequest, WINHTTP_QUERY_RAW_HEADERS_CRLF, WINHTTP_HEADER_NAME_BY_INDEX, NULL, &rawSize, WINHTTP_NO_HEADER_INDEX);
	wchar_t *rawW = NULL;
	char *rawHeaders = NULL;
	if (rawSize > 0) {
		rawW = (wchar_t *)malloc(rawSize);
		if (rawW && WinHttpQueryHeaders(hRequest, WINHTTP_QUERY_RAW_HEADERS_CRLF, WINHTTP_HEADER_NAME_BY_INDEX, rawW, &rawSize, WINHTTP_NO_HEADER_INDEX)) {
			rawHeaders = wide_to_utf8(rawW);
		}
		if (rawW) {
			free(rawW);
		}
	}
	size_t cap = 4096;
	size_t len = 0;
	char *buf = (char *)malloc(cap);
	if (!buf) {
		WinHttpCloseHandle(hRequest);
		WinHttpCloseHandle(hConnect);
		WinHttpCloseHandle(hSession);
		free(wurl);
		free(wua);
		if (rawHeaders) {
			free(rawHeaders);
		}
		return err_http_response("http_request: out of memory");
	}
	buf[0] = '\0';
	for (;;) {
		DWORD available = 0;
		if (!WinHttpQueryDataAvailable(hRequest, &available)) {
			char *msg = win_last_error();
			free(buf);
			WinHttpCloseHandle(hRequest);
			WinHttpCloseHandle(hConnect);
			WinHttpCloseHandle(hSession);
			free(wurl);
			free(wua);
			if (rawHeaders) {
				free(rawHeaders);
			}
			Result_HttpResponse_Error r = err_http_response(msg);
			free(msg);
			return r;
		}
		if (available == 0) {
			break;
		}
		if (len + available + 1 > cap) {
			size_t next = cap * 2;
			while (len + available + 1 > next) {
				next *= 2;
			}
			char *tmp = (char *)realloc(buf, next);
			if (!tmp) {
				free(buf);
				WinHttpCloseHandle(hRequest);
				WinHttpCloseHandle(hConnect);
				WinHttpCloseHandle(hSession);
				free(wurl);
				free(wua);
				if (rawHeaders) {
					free(rawHeaders);
				}
				return err_http_response("http_request: out of memory");
			}
			buf = tmp;
			cap = next;
		}
		DWORD read = 0;
		if (!WinHttpReadData(hRequest, buf + len, available, &read)) {
			char *msg = win_last_error();
			free(buf);
			WinHttpCloseHandle(hRequest);
			WinHttpCloseHandle(hConnect);
			WinHttpCloseHandle(hSession);
			free(wurl);
			free(wua);
			if (rawHeaders) {
				free(rawHeaders);
			}
			Result_HttpResponse_Error r = err_http_response(msg);
			free(msg);
			return r;
		}
		len += read;
		buf[len] = '\0';
	}
	WinHttpCloseHandle(hRequest);
	WinHttpCloseHandle(hConnect);
	WinHttpCloseHandle(hSession);
	free(wurl);
	free(wua);
	return ok_http_response((int64_t)status, rawHeaders ? rawHeaders : bazic_strdup(""), buf);
#else
	static bool curl_inited = false;
	if (!curl_inited) {
		curl_global_init(CURL_GLOBAL_DEFAULT);
		curl_inited = true;
	}
	CURL *curl = curl_easy_init();
	if (!curl) {
		return err_http_response("http_request: curl init failed");
	}
	struct {
		char *buf;
		size_t len;
		size_t cap;
	} bodyCtx = {0};
	struct {
		char *buf;
		size_t len;
		size_t cap;
	} hdrCtx = {0};
	curl_easy_setopt(curl, CURLOPT_URL, url);
	curl_easy_setopt(curl, CURLOPT_CUSTOMREQUEST, method);
	if (body && body[0] != '\0') {
		curl_easy_setopt(curl, CURLOPT_POSTFIELDS, body);
		curl_easy_setopt(curl, CURLOPT_POSTFIELDSIZE, (long)strlen(body));
	}
	curl_easy_setopt(curl, CURLOPT_FOLLOWLOCATION, 1L);
	curl_easy_setopt(curl, CURLOPT_CONNECTTIMEOUT_MS, (long)(connect_timeout_ms > 0 ? connect_timeout_ms : 5000));
	curl_easy_setopt(curl, CURLOPT_TIMEOUT_MS, (long)(timeout_ms > 0 ? timeout_ms : 15000));
	curl_easy_setopt(curl, CURLOPT_USERAGENT, (user_agent && user_agent[0] != '\0') ? user_agent : "Bazic/1.0");
	if (tls_insecure) {
		curl_easy_setopt(curl, CURLOPT_SSL_VERIFYPEER, 0L);
		curl_easy_setopt(curl, CURLOPT_SSL_VERIFYHOST, 0L);
	}
	char *ca_path = NULL;
	if (ca_bundle_pem && ca_bundle_pem[0] != '\0') {
		ca_path = write_temp_ca(ca_bundle_pem);
		if (!ca_path) {
			curl_easy_cleanup(curl);
			return err_http_response("http_request: failed to write CA bundle");
		}
		curl_easy_setopt(curl, CURLOPT_CAINFO, ca_path);
	}
	struct curl_slist *headers = NULL;
	if (hdrs && hdrs[0] != '\0') {
		char *copy = bazic_strdup(hdrs);
		char *line = strtok(copy, "\n");
		while (line) {
			while (*line == ' ' || *line == '\t') { line++; }
			if (*line != '\0') {
				headers = curl_slist_append(headers, line);
			}
			line = strtok(NULL, "\n");
		}
		free(copy);
	}
	if (content_type && content_type[0] != '\0') {
		char ctLine[256];
		snprintf(ctLine, sizeof(ctLine), "Content-Type: %s", content_type);
		headers = curl_slist_append(headers, ctLine);
	}
	headers = curl_slist_append(headers, "Accept: */*");
	curl_easy_setopt(curl, CURLOPT_HTTPHEADER, headers);
	curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, curl_write_cb);
	curl_easy_setopt(curl, CURLOPT_WRITEDATA, &bodyCtx);
	curl_easy_setopt(curl, CURLOPT_HEADERFUNCTION, curl_header_cb);
	curl_easy_setopt(curl, CURLOPT_HEADERDATA, &hdrCtx);
	CURLcode res = curl_easy_perform(curl);
	if (res != CURLE_OK) {
		const char *msg = curl_easy_strerror(res);
		curl_slist_free_all(headers);
		curl_easy_cleanup(curl);
		if (ca_path) {
			unlink(ca_path);
			free(ca_path);
		}
		if (bodyCtx.buf) {
			free(bodyCtx.buf);
		}
		if (hdrCtx.buf) {
			free(hdrCtx.buf);
		}
		return err_http_response(msg);
	}
	long status = 0;
	curl_easy_getinfo(curl, CURLINFO_RESPONSE_CODE, &status);
	curl_slist_free_all(headers);
	curl_easy_cleanup(curl);
	if (ca_path) {
		unlink(ca_path);
		free(ca_path);
	}
	char *headersOut = hdrCtx.buf ? hdrCtx.buf : bazic_strdup("");
	char *bodyOut = bodyCtx.buf ? bodyCtx.buf : bazic_strdup("");
	return ok_http_response((int64_t)status, headersOut, bodyOut);
#endif
}

Result_bool_Error __std_db_exec(char *path, char *sql) {
	if (!path || !sql) {
		return err_bool("db_exec: null input");
	}
#ifdef BAZIC_SQLITE
	sqlite3 *db = NULL;
	if (sqlite3_open(path, &db) != SQLITE_OK) {
		if (db) sqlite3_close(db);
		return err_bool("db_exec: open failed");
	}
	char *errmsg = NULL;
	if (sqlite3_exec(db, sql, NULL, NULL, &errmsg) != SQLITE_OK) {
		if (errmsg) sqlite3_free(errmsg);
		sqlite3_close(db);
		return err_bool("db_exec: exec failed");
	}
	sqlite3_close(db);
	return ok_bool(true);
#else
	(void)path;
	(void)sql;
	return err_bool("db_exec not implemented in native runtime (enable BAZIC_SQLITE)");
#endif
}

Result_string_Error __std_db_query(char *path, char *sql) {
	if (!path || !sql) {
		return err_string("db_query: null input");
	}
#ifdef BAZIC_SQLITE
	sqlite3 *db = NULL;
	if (sqlite3_open(path, &db) != SQLITE_OK) {
		if (db) sqlite3_close(db);
		return err_string("db_query: open failed");
	}
	sqlite3_stmt *stmt = NULL;
	if (sqlite3_prepare_v2(db, sql, -1, &stmt, NULL) != SQLITE_OK) {
		sqlite3_close(db);
		return err_string("db_query: prepare failed");
	}
	int cols = sqlite3_column_count(stmt);
	size_t cap = 256;
	size_t len = 0;
	char *out = (char *)malloc(cap);
	if (!out) {
		sqlite3_finalize(stmt);
		sqlite3_close(db);
		return err_string("db_query: out of memory");
	}
	out[0] = '\0';
	for (int i = 0; i < cols; i++) {
		const char *name = sqlite3_column_name(stmt, i);
		if (i > 0) append_str(&out, &cap, &len, "\t");
		append_str(&out, &cap, &len, name ? name : "");
	}
	append_str(&out, &cap, &len, "\n");
	while (sqlite3_step(stmt) == SQLITE_ROW) {
		for (int i = 0; i < cols; i++) {
			if (i > 0) append_str(&out, &cap, &len, "\t");
			const unsigned char *txt = sqlite3_column_text(stmt, i);
			if (txt) {
				append_str(&out, &cap, &len, (const char *)txt);
			} else {
				append_str(&out, &cap, &len, "null");
			}
		}
		append_str(&out, &cap, &len, "\n");
	}
	sqlite3_finalize(stmt);
	sqlite3_close(db);
	if (len > 0 && out[len - 1] == '\n') {
		out[len - 1] = '\0';
	}
	return ok_string_owned(out);
#else
	(void)path;
	(void)sql;
	return err_string("db_query not implemented in native runtime (enable BAZIC_SQLITE)");
#endif
}

Result_bool_Error __std_db_exec_with(char *driver, char *dsn, char *sql) {
	if (!driver || driver[0] == '\0') {
		return err_bool("db_exec_with: empty driver");
	}
	if (!sql) {
		return err_bool("db_exec_with: null sql");
	}
	if (!dsn) {
		dsn = "";
	}
	if (bazic_stricmp(driver, "sqlite") == 0 || bazic_stricmp(driver, "sqlite3") == 0) {
		return __std_db_exec(dsn, sql);
	}
	return err_bool("db_exec_with: unsupported driver (native supports sqlite/sqlite3)");
}

Result_string_Error __std_db_query_with(char *driver, char *dsn, char *sql) {
	if (!driver || driver[0] == '\0') {
		return err_string("db_query_with: empty driver");
	}
	if (!sql) {
		return err_string("db_query_with: null sql");
	}
	if (!dsn) {
		dsn = "";
	}
	if (bazic_stricmp(driver, "sqlite") == 0 || bazic_stricmp(driver, "sqlite3") == 0) {
		return __std_db_query(dsn, sql);
	}
	return err_string("db_query_with: unsupported driver (native supports sqlite/sqlite3)");
}

Result_string_Error __std_db_query_json(char *path, char *sql) {
	if (!path || !sql) {
		return err_string("db_query_json: null input");
	}
#ifdef BAZIC_SQLITE
	sqlite3 *db = NULL;
	if (sqlite3_open(path, &db) != SQLITE_OK) {
		if (db) sqlite3_close(db);
		return err_string("db_query_json: open failed");
	}
	sqlite3_stmt *stmt = NULL;
	if (sqlite3_prepare_v2(db, sql, -1, &stmt, NULL) != SQLITE_OK) {
		sqlite3_close(db);
		return err_string("db_query_json: prepare failed");
	}
	int cols = sqlite3_column_count(stmt);
	size_t cap = 256;
	size_t len = 0;
	char *out = (char *)malloc(cap);
	if (!out) {
		sqlite3_finalize(stmt);
		sqlite3_close(db);
		return err_string("db_query_json: out of memory");
	}
	out[0] = '\0';
	append_str(&out, &cap, &len, "[");
	bool firstRow = true;
	while (sqlite3_step(stmt) == SQLITE_ROW) {
		if (!firstRow) {
			append_str(&out, &cap, &len, ",");
		}
		firstRow = false;
		append_str(&out, &cap, &len, "{");
		for (int i = 0; i < cols; i++) {
			if (i > 0) append_str(&out, &cap, &len, ",");
			const char *name = sqlite3_column_name(stmt, i);
			char *escapedName = __std_json_escape((char *)(name ? name : ""));
			append_str(&out, &cap, &len, "\"");
			append_str(&out, &cap, &len, escapedName ? escapedName : "");
			append_str(&out, &cap, &len, "\":");
			if (escapedName) free(escapedName);
			int t = sqlite3_column_type(stmt, i);
			if (t == SQLITE_NULL) {
				append_str(&out, &cap, &len, "null");
			} else if (t == SQLITE_INTEGER) {
				char buf[64];
				snprintf(buf, sizeof(buf), "%lld", (long long)sqlite3_column_int64(stmt, i));
				append_str(&out, &cap, &len, buf);
			} else if (t == SQLITE_FLOAT) {
				char buf[64];
				snprintf(buf, sizeof(buf), "%g", sqlite3_column_double(stmt, i));
				append_str(&out, &cap, &len, buf);
			} else {
				const unsigned char *txt = sqlite3_column_text(stmt, i);
				char *escaped = __std_json_escape((char *)(txt ? (const char *)txt : ""));
				append_str(&out, &cap, &len, "\"");
				append_str(&out, &cap, &len, escaped ? escaped : "");
				append_str(&out, &cap, &len, "\"");
				if (escaped) free(escaped);
			}
		}
		append_str(&out, &cap, &len, "}");
	}
	append_str(&out, &cap, &len, "]");
	sqlite3_finalize(stmt);
	sqlite3_close(db);
	return ok_string_owned(out);
#else
	(void)path;
	(void)sql;
	return err_string("db_query_json not implemented in native runtime (enable BAZIC_SQLITE)");
#endif
}

Result_string_Error __std_db_query_json_with(char *driver, char *dsn, char *sql) {
	if (!driver || driver[0] == '\0') {
		return err_string("db_query_json_with: empty driver");
	}
	if (!sql) {
		return err_string("db_query_json_with: null sql");
	}
	if (!dsn) {
		dsn = "";
	}
	if (bazic_stricmp(driver, "sqlite") == 0 || bazic_stricmp(driver, "sqlite3") == 0) {
		return __std_db_query_json(dsn, sql);
	}
	return err_string("db_query_json_with: unsupported driver (native supports sqlite/sqlite3)");
}

Result_string_Error __std_db_query_one_json(char *path, char *sql) {
	if (!path || !sql) {
		return err_string("db_query_one_json: null input");
	}
#ifdef BAZIC_SQLITE
	sqlite3 *db = NULL;
	if (sqlite3_open(path, &db) != SQLITE_OK) {
		if (db) sqlite3_close(db);
		return err_string("db_query_one_json: open failed");
	}
	sqlite3_stmt *stmt = NULL;
	if (sqlite3_prepare_v2(db, sql, -1, &stmt, NULL) != SQLITE_OK) {
		sqlite3_close(db);
		return err_string("db_query_one_json: prepare failed");
	}
	int cols = sqlite3_column_count(stmt);
	int rc = sqlite3_step(stmt);
	if (rc != SQLITE_ROW) {
		sqlite3_finalize(stmt);
		sqlite3_close(db);
		return err_string("db_query_one_json: not found");
	}
	size_t cap = 256;
	size_t len = 0;
	char *out = (char *)malloc(cap);
	if (!out) {
		sqlite3_finalize(stmt);
		sqlite3_close(db);
		return err_string("db_query_one_json: out of memory");
	}
	out[0] = '\0';
	append_str(&out, &cap, &len, "{");
	for (int i = 0; i < cols; i++) {
		if (i > 0) append_str(&out, &cap, &len, ",");
		const char *name = sqlite3_column_name(stmt, i);
		char *escapedName = __std_json_escape((char *)(name ? name : ""));
		append_str(&out, &cap, &len, "\"");
		append_str(&out, &cap, &len, escapedName ? escapedName : "");
		append_str(&out, &cap, &len, "\":");
		if (escapedName) free(escapedName);
		int t = sqlite3_column_type(stmt, i);
		if (t == SQLITE_NULL) {
			append_str(&out, &cap, &len, "null");
		} else if (t == SQLITE_INTEGER) {
			char buf[64];
			snprintf(buf, sizeof(buf), "%lld", (long long)sqlite3_column_int64(stmt, i));
			append_str(&out, &cap, &len, buf);
		} else if (t == SQLITE_FLOAT) {
			char buf[64];
			snprintf(buf, sizeof(buf), "%g", sqlite3_column_double(stmt, i));
			append_str(&out, &cap, &len, buf);
		} else {
			const unsigned char *txt = sqlite3_column_text(stmt, i);
			char *escaped = __std_json_escape((char *)(txt ? (const char *)txt : ""));
			append_str(&out, &cap, &len, "\"");
			append_str(&out, &cap, &len, escaped ? escaped : "");
			append_str(&out, &cap, &len, "\"");
			if (escaped) free(escaped);
		}
	}
	append_str(&out, &cap, &len, "}");
	sqlite3_finalize(stmt);
	sqlite3_close(db);
	return ok_string_owned(out);
#else
	(void)path;
	(void)sql;
	return err_string("db_query_one_json not implemented in native runtime (enable BAZIC_SQLITE)");
#endif
}

Result_string_Error __std_db_query_one_json_with(char *driver, char *dsn, char *sql) {
	if (!driver || driver[0] == '\0') {
		return err_string("db_query_one_json_with: empty driver");
	}
	if (!sql) {
		return err_string("db_query_one_json_with: null sql");
	}
	if (!dsn) {
		dsn = "";
	}
	if (bazic_stricmp(driver, "sqlite") == 0 || bazic_stricmp(driver, "sqlite3") == 0) {
		return __std_db_query_one_json(dsn, sql);
	}
	return err_string("db_query_one_json_with: unsupported driver (native supports sqlite/sqlite3)");
}

Result_bool_Error __std_db_exec_params(char *path, char *sql, char *params) {
	(void)path;
	(void)sql;
	(void)params;
	return err_bool("db_exec_params not supported in llvm backend");
}

Result_bool_Error __std_db_exec_params_with(char *driver, char *dsn, char *sql, char *params) {
	(void)driver;
	(void)dsn;
	(void)sql;
	(void)params;
	return err_bool("db_exec_params_with not supported in llvm backend");
}

Result_string_Error __std_db_query_params(char *path, char *sql, char *params) {
	(void)path;
	(void)sql;
	(void)params;
	return err_string("db_query_params not supported in llvm backend");
}

Result_string_Error __std_db_query_params_with(char *driver, char *dsn, char *sql, char *params) {
	(void)driver;
	(void)dsn;
	(void)sql;
	(void)params;
	return err_string("db_query_params_with not supported in llvm backend");
}

Result_string_Error __std_db_query_json_params(char *path, char *sql, char *params) {
	(void)path;
	(void)sql;
	(void)params;
	return err_string("db_query_json_params not supported in llvm backend");
}

Result_string_Error __std_db_query_json_params_with(char *driver, char *dsn, char *sql, char *params) {
	(void)driver;
	(void)dsn;
	(void)sql;
	(void)params;
	return err_string("db_query_json_params_with not supported in llvm backend");
}

Result_string_Error __std_db_query_one_json_params(char *path, char *sql, char *params) {
	(void)path;
	(void)sql;
	(void)params;
	return err_string("db_query_one_json_params not supported in llvm backend");
}

Result_string_Error __std_db_query_one_json_params_with(char *driver, char *dsn, char *sql, char *params) {
	(void)driver;
	(void)dsn;
	(void)sql;
	(void)params;
	return err_string("db_query_one_json_params_with not supported in llvm backend");
}

Result_int_Error __std_db_exec_returning_id_params(char *path, char *sql, char *params) {
	(void)path;
	(void)sql;
	(void)params;
	return err_int("db_exec_returning_id_params not supported in llvm backend");
}

Result_int_Error __std_db_exec_returning_id_params_with(char *driver, char *dsn, char *sql, char *params) {
	(void)driver;
	(void)dsn;
	(void)sql;
	(void)params;
	return err_int("db_exec_returning_id_params_with not supported in llvm backend");
}

Result_int_Error __std_db_exec_returning_id(char *path, char *sql) {
	if (!path || !sql) {
		return err_int("db_exec_returning_id: null input");
	}
#ifdef BAZIC_SQLITE
	sqlite3 *db = NULL;
	if (sqlite3_open(path, &db) != SQLITE_OK) {
		if (db) sqlite3_close(db);
		return err_int("db_exec_returning_id: open failed");
	}
	char *errmsg = NULL;
	if (sqlite3_exec(db, sql, NULL, NULL, &errmsg) != SQLITE_OK) {
		if (errmsg) sqlite3_free(errmsg);
		sqlite3_close(db);
		return err_int("db_exec_returning_id: exec failed");
	}
	int64_t id = sqlite3_last_insert_rowid(db);
	sqlite3_close(db);
	return ok_int(id);
#else
	(void)path;
	(void)sql;
	return err_int("db_exec_returning_id not implemented in native runtime (enable BAZIC_SQLITE)");
#endif
}

Result_int_Error __std_db_exec_returning_id_with(char *driver, char *dsn, char *sql) {
	if (!driver || driver[0] == '\0') {
		return err_int("db_exec_returning_id_with: empty driver");
	}
	if (!sql) {
		return err_int("db_exec_returning_id_with: null sql");
	}
	if (!dsn) {
		dsn = "";
	}
	if (bazic_stricmp(driver, "sqlite") == 0 || bazic_stricmp(driver, "sqlite3") == 0) {
		return __std_db_exec_returning_id(dsn, sql);
	}
	return err_int("db_exec_returning_id_with: unsupported driver (native supports sqlite/sqlite3)");
}

static int64_t bazic_env_int64(const char *key, int64_t def) {
	const char *val = getenv(key);
	if (!val || val[0] == '\0') {
		return def;
	}
	char *end = NULL;
	long long v = strtoll(val, &end, 10);
	if (!end || end == val) {
		return def;
	}
	return (int64_t)v;
}

static int bazic_headers_has(const char *headers, const char *key) {
	if (!headers || !key || key[0] == '\0') {
		return 0;
	}
	size_t keylen = strlen(key);
	const char *p = headers;
	while (*p) {
		const char *line_end = strchr(p, '\n');
		if (!line_end) {
			line_end = p + strlen(p);
		}
		const char *colon = memchr(p, ':', (size_t)(line_end - p));
		if (colon) {
			size_t klen = (size_t)(colon - p);
			while (klen > 0 && p[klen - 1] == ' ') {
				klen--;
			}
			if (klen == keylen && bazic_strnicmp(p, key, klen) == 0) {
				return 1;
			}
		}
		if (*line_end == '\0') {
			break;
		}
		p = line_end + 1;
	}
	return 0;
}

static const char *bazic_status_text(int64_t status) {
	switch (status) {
	case 200: return "OK";
	case 201: return "Created";
	case 202: return "Accepted";
	case 204: return "No Content";
	case 400: return "Bad Request";
	case 401: return "Unauthorized";
	case 403: return "Forbidden";
	case 404: return "Not Found";
	case 405: return "Method Not Allowed";
	case 409: return "Conflict";
	case 413: return "Payload Too Large";
	case 422: return "Unprocessable Entity";
	case 500: return "Internal Server Error";
	default: return "OK";
	}
}

static void bazic_upper_inplace(char *s) {
	if (!s) return;
	for (; *s; s++) {
		*s = (char)toupper((unsigned char)*s);
	}
}

static int bazic_send_all_socket(bazic_socket_t sock, const char *buf, int len) {
	int sent = 0;
	while (sent < len) {
		int n = send(sock, buf + sent, len - sent, 0);
		if (n <= 0) {
			return 0;
		}
		sent += n;
	}
	return 1;
}

static void bazic_append_str(char **buf, size_t *len, size_t *cap, const char *s, size_t n) {
	if (!s || n == 0) {
		return;
	}
	if (*cap < *len + n + 1) {
		size_t next = (*cap == 0) ? 128 : *cap * 2;
		while (next < *len + n + 1) {
			next *= 2;
		}
		char *nbuf = (char *)realloc(*buf, next);
		if (!nbuf) {
			return;
		}
		*buf = nbuf;
		*cap = next;
	}
	memcpy(*buf + *len, s, n);
	*len += n;
	(*buf)[*len] = '\0';
}

static void bazic_params_add(char **buf, size_t *len, size_t *cap, const char *key, size_t klen, const char *val, size_t vlen) {
	bazic_append_str(buf, len, cap, key, klen);
	bazic_append_str(buf, len, cap, "=", 1);
	bazic_append_str(buf, len, cap, val, vlen);
	bazic_append_str(buf, len, cap, "\n", 1);
}

static int bazic_match_route(const char *path, const char *pattern, char **params_out) {
	if (!path || !pattern) {
		return 0;
	}
	if (strcmp(pattern, "/") == 0) {
		if (strcmp(path, "/") == 0) {
			if (params_out) {
				*params_out = bazic_strdup("");
			}
			return 1;
		}
		return 0;
	}
	const char *p = pattern;
	const char *s = path;
	if (*p != '/' || *s != '/') {
		return 0;
	}
	p++;
	s++;
	char *params = NULL;
	size_t params_len = 0;
	size_t params_cap = 0;
	while (1) {
		if (*p == '\0' && *s == '\0') {
			if (params_out) {
				*params_out = params ? params : bazic_strdup("");
			} else if (params) {
				free(params);
			}
			return 1;
		}
		if (*p == '\0' || *s == '\0') {
			if (params) free(params);
			return 0;
		}
		const char *pnext = strchr(p, '/');
		const char *snext = strchr(s, '/');
		if (!pnext) pnext = p + strlen(p);
		if (!snext) snext = s + strlen(s);
		size_t plen = (size_t)(pnext - p);
		size_t slen = (size_t)(snext - s);
		if (plen == 0 || slen == 0) {
			if (params) free(params);
			return 0;
		}
		if (p[0] == ':') {
			if (plen == 1) {
				if (params) free(params);
				return 0;
			}
			bazic_params_add(&params, &params_len, &params_cap, p + 1, plen - 1, s, slen);
		} else {
			if (plen != slen || strncmp(p, s, plen) != 0) {
				if (params) free(params);
				return 0;
			}
		}
		if (*pnext == '\0' && *snext == '\0') {
			break;
		}
		if ((*pnext == '\0') != (*snext == '\0')) {
			if (params) free(params);
			return 0;
		}
		p = (*pnext == '\0') ? pnext : pnext + 1;
		s = (*snext == '\0') ? snext : snext + 1;
	}
	if (params_out) {
		*params_out = params ? params : bazic_strdup("");
	} else if (params) {
		free(params);
	}
	return 1;
}

static void bazic_send_simple_response(bazic_socket_t sock, int64_t status, const char *body) {
	if (!body) body = "";
	char header[512];
	size_t body_len = strlen(body);
	const char *status_text = bazic_status_text(status);
	snprintf(header, sizeof(header),
		"HTTP/1.1 %lld %s\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: %u\r\nConnection: close\r\n\r\n",
		(long long)status, status_text, (unsigned)body_len);
	bazic_send_all_socket(sock, header, (int)strlen(header));
	if (body_len > 0) {
		bazic_send_all_socket(sock, body, (int)body_len);
	}
}

static void bazic_normalize_path(char *path) {
	if (!path || path[0] == '\0') {
		return;
	}
	size_t len = strlen(path);
	if (len == 0) return;
	if (path[0] != '/') {
		return;
	}
	while (len > 1 && path[len - 1] == '/') {
		path[len - 1] = '\0';
		len--;
	}
}

Result_bool_Error __std_http_serve_app(char *addr) {
	if (!addr) {
		return err_bool("http_serve_app: null addr");
	}
	if (__bazic_routes_len <= 0) {
		return err_bool("http_serve_app: no http handlers found");
	}
	int64_t max_body = bazic_env_int64("BAZIC_HTTP_MAX_BODY", 1048576);
	int64_t read_timeout_ms = bazic_env_int64("BAZIC_HTTP_READ_TIMEOUT_MS", 10000);
	int64_t write_timeout_ms = bazic_env_int64("BAZIC_HTTP_WRITE_TIMEOUT_MS", 15000);

#ifdef _WIN32
	char host[256];
	char port[16];
	host[0] = '\0';
	port[0] = '\0';
	if (addr[0] == ':') {
		strcpy(host, "0.0.0.0");
		strncpy(port, addr + 1, sizeof(port) - 1);
		port[sizeof(port) - 1] = '\0';
	} else {
		const char *colon = strrchr(addr, ':');
		if (!colon) {
			return err_bool("http_serve_app: addr must be host:port or :port");
		}
		size_t hlen = (size_t)(colon - addr);
		if (hlen >= sizeof(host)) {
			return err_bool("http_serve_app: host too long");
		}
		memcpy(host, addr, hlen);
		host[hlen] = '\0';
		strncpy(port, colon + 1, sizeof(port) - 1);
		port[sizeof(port) - 1] = '\0';
		if (host[0] == '\0') {
			strcpy(host, "0.0.0.0");
		}
	}
	WSADATA wsa;
	if (WSAStartup(MAKEWORD(2, 2), &wsa) != 0) {
		return err_bool("http_serve_app: WSAStartup failed");
	}
	struct addrinfo hints;
	memset(&hints, 0, sizeof(hints));
	hints.ai_family = AF_INET;
	hints.ai_socktype = SOCK_STREAM;
	hints.ai_protocol = IPPROTO_TCP;
	hints.ai_flags = AI_PASSIVE;
	struct addrinfo *res = NULL;
	if (getaddrinfo(host, port, &hints, &res) != 0) {
		WSACleanup();
		return err_bool("http_serve_app: getaddrinfo failed");
	}
	SOCKET server = socket(res->ai_family, res->ai_socktype, res->ai_protocol);
	if (server == INVALID_SOCKET) {
		freeaddrinfo(res);
		WSACleanup();
		return err_bool("http_serve_app: socket failed");
	}
	int opt = 1;
	setsockopt(server, SOL_SOCKET, SO_REUSEADDR, (const char *)&opt, sizeof(opt));
	if (bind(server, res->ai_addr, (int)res->ai_addrlen) == SOCKET_ERROR) {
		closesocket(server);
		freeaddrinfo(res);
		WSACleanup();
		return err_bool("http_serve_app: bind failed");
	}
	freeaddrinfo(res);
	if (listen(server, 64) == SOCKET_ERROR) {
		closesocket(server);
		WSACleanup();
		return err_bool("http_serve_app: listen failed");
	}
	for (;;) {
		struct sockaddr_storage peer;
		int peerlen = sizeof(peer);
		SOCKET client = accept(server, (struct sockaddr *)&peer, &peerlen);
		if (client == INVALID_SOCKET) {
			closesocket(server);
			WSACleanup();
			return err_bool("http_serve_app: accept failed");
		}
		DWORD rcv_timeout = (DWORD)read_timeout_ms;
		DWORD snd_timeout = (DWORD)write_timeout_ms;
		setsockopt(client, SOL_SOCKET, SO_RCVTIMEO, (const char *)&rcv_timeout, sizeof(rcv_timeout));
		setsockopt(client, SOL_SOCKET, SO_SNDTIMEO, (const char *)&snd_timeout, sizeof(snd_timeout));

		char *buf = NULL;
		size_t len = 0;
		size_t cap = 0;
		const size_t max_header = 65536;
		int header_found = 0;
		while (!header_found) {
			char tmp[4096];
			int n = recv(client, tmp, sizeof(tmp), 0);
			if (n <= 0) {
				break;
			}
			if (cap < len + (size_t)n + 1) {
				size_t next = cap == 0 ? 8192 : cap * 2;
				while (next < len + (size_t)n + 1) next *= 2;
				char *nbuf = (char *)realloc(buf, next);
				if (!nbuf) {
					free(buf);
					buf = NULL;
					break;
				}
				buf = nbuf;
				cap = next;
			}
			memcpy(buf + len, tmp, (size_t)n);
			len += (size_t)n;
			buf[len] = '\0';
			if (len >= 4 && strstr(buf, "\r\n\r\n")) {
				header_found = 1;
				break;
			}
			if (len > max_header) {
				break;
			}
		}
		if (!buf || !header_found) {
			if (buf) free(buf);
			bazic_send_simple_response(client, 400, "bad request");
			closesocket(client);
			continue;
		}
		char *header_end = strstr(buf, "\r\n\r\n");
		size_t header_len = (size_t)(header_end - buf);
		char *line_end = strstr(buf, "\r\n");
		if (!line_end) {
			free(buf);
			bazic_send_simple_response(client, 400, "bad request");
			closesocket(client);
			continue;
		}
		size_t line_len = (size_t)(line_end - buf);
		char *sp1 = memchr(buf, ' ', line_len);
		char *sp2 = sp1 ? memchr(sp1 + 1, ' ', (size_t)(buf + line_len - (sp1 + 1))) : NULL;
		if (!sp1 || !sp2) {
			free(buf);
			bazic_send_simple_response(client, 400, "bad request");
			closesocket(client);
			continue;
		}
		char *method = bazic_strndup(buf, (size_t)(sp1 - buf));
		char *target = bazic_strndup(sp1 + 1, (size_t)(sp2 - sp1 - 1));
		if (!method || !target) {
			free(buf);
			free(method);
			free(target);
			bazic_send_simple_response(client, 500, "server error");
			closesocket(client);
			continue;
		}
		bazic_upper_inplace(method);
		char *query = NULL;
		char *qmark = strchr(target, '?');
		if (qmark) {
			query = bazic_strdup(qmark + 1);
			*qmark = '\0';
		} else {
			query = bazic_strdup("");
		}
		if (!query) query = bazic_strdup("");
		char *path = target;
		if (path[0] == '\0') {
			free(path);
			path = bazic_strdup("/");
		}
		if (path) {
			bazic_normalize_path(path);
		}

		char *headers = NULL;
		size_t headers_len = 0;
		size_t headers_cap = 0;
		char *cookies = NULL;
		size_t cookies_len = 0;
		size_t cookies_cap = 0;
		int64_t content_length = 0;
		char *hptr = line_end + 2;
		char *hend = buf + header_len;
		while (hptr < hend) {
			char *eol = strstr(hptr, "\r\n");
			if (!eol || eol > hend) {
				break;
			}
			if (eol == hptr) {
				break;
			}
			char *colon = memchr(hptr, ':', (size_t)(eol - hptr));
			if (colon) {
				size_t klen = (size_t)(colon - hptr);
				char *val = colon + 1;
				while (val < eol && (*val == ' ' || *val == '\t')) val++;
				size_t vlen = (size_t)(eol - val);
				bazic_append_str(&headers, &headers_len, &headers_cap, hptr, klen);
				bazic_append_str(&headers, &headers_len, &headers_cap, ": ", 2);
				bazic_append_str(&headers, &headers_len, &headers_cap, val, vlen);
				bazic_append_str(&headers, &headers_len, &headers_cap, "\n", 1);
				if (klen == strlen("Content-Length") && bazic_strnicmp(hptr, "Content-Length", klen) == 0) {
					char *endp = NULL;
					long long v = strtoll(val, &endp, 10);
					if (endp && endp != val && v > 0) {
						content_length = (int64_t)v;
					}
				}
				if (klen == strlen("Cookie") && bazic_strnicmp(hptr, "Cookie", klen) == 0) {
					const char *c = val;
					const char *cend = eol;
					while (c < cend) {
						while (c < cend && (*c == ' ' || *c == '\t' || *c == ';')) c++;
						const char *eq = memchr(c, '=', (size_t)(cend - c));
						if (!eq) break;
						const char *vstart = eq + 1;
						const char *vend = vstart;
						while (vend < cend && *vend != ';') vend++;
						bazic_append_str(&cookies, &cookies_len, &cookies_cap, c, (size_t)(eq - c));
						bazic_append_str(&cookies, &cookies_len, &cookies_cap, "=", 1);
						bazic_append_str(&cookies, &cookies_len, &cookies_cap, vstart, (size_t)(vend - vstart));
						bazic_append_str(&cookies, &cookies_len, &cookies_cap, "\n", 1);
						c = vend;
					}
				}
			}
			hptr = eol + 2;
		}
		if (!headers) headers = bazic_strdup("");
		if (!cookies) cookies = bazic_strdup("");
		if (content_length < 0) content_length = 0;
		if (max_body > 0 && content_length > max_body) {
			free(buf);
			free(method);
			free(query);
			free(headers);
			free(cookies);
			free(path);
			bazic_send_simple_response(client, 413, "payload too large");
			closesocket(client);
			continue;
		}
		size_t body_in_buf = len - (header_len + 4);
		char *body = NULL;
		if (content_length > 0) {
			body = (char *)malloc((size_t)content_length + 1);
			if (!body) {
				free(buf);
				free(method);
				free(query);
				free(headers);
				free(cookies);
				free(path);
				bazic_send_simple_response(client, 500, "server error");
				closesocket(client);
				continue;
			}
			size_t copied = 0;
			if (body_in_buf > 0) {
				size_t ncopy = body_in_buf < (size_t)content_length ? body_in_buf : (size_t)content_length;
				memcpy(body, header_end + 4, ncopy);
				copied = ncopy;
			}
			while (copied < (size_t)content_length) {
				int n = recv(client, body + copied, (int)((size_t)content_length - copied), 0);
				if (n <= 0) break;
				copied += (size_t)n;
			}
			body[copied] = '\0';
		} else {
			body = bazic_strdup("");
		}
		free(buf);

		char remote[128];
		remote[0] = '\0';
		if (peer.ss_family == AF_INET) {
			struct sockaddr_in *sa = (struct sockaddr_in *)&peer;
			char ip[64];
			inet_ntop(AF_INET, &sa->sin_addr, ip, sizeof(ip));
			snprintf(remote, sizeof(remote), "%s:%d", ip, ntohs(sa->sin_port));
		}
		char *remote_addr = bazic_strdup(remote[0] ? remote : "");

		ServerResponse resp;
		int handled = 0;
		char *params_out = NULL;
		for (int64_t i = 0; i < __bazic_routes_len; i++) {
			BazicRoute *route = &__bazic_routes[i];
			if (route->method && strcmp(route->method, method) == 0) {
				if (bazic_match_route(path, route->path ? route->path : "", &params_out)) {
					ServerRequest req;
					req.method = bazic_arc_strdup(method);
					req.path = bazic_arc_strdup(path);
					req.query = bazic_arc_strdup(query);
					req.headers = bazic_arc_strdup(headers);
					req.body = bazic_arc_strdup(body);
					req.remote_addr = bazic_arc_strdup(remote_addr ? remote_addr : "");
					req.cookies = bazic_arc_strdup(cookies);
					req.params = bazic_arc_strdup(params_out ? params_out : "");
					resp = route->handler(req);
					__bazic_rc_release(req.method);
					__bazic_rc_release(req.path);
					__bazic_rc_release(req.query);
					__bazic_rc_release(req.headers);
					__bazic_rc_release(req.body);
					__bazic_rc_release(req.remote_addr);
					__bazic_rc_release(req.cookies);
					__bazic_rc_release(req.params);
					handled = 1;
					break;
				}
			}
		}
		if (!handled) {
			resp.status = 404;
			resp.headers = bazic_strdup("Content-Type: text/plain; charset=utf-8");
			resp.body = bazic_strdup("not found");
		}
		if (resp.status <= 0) resp.status = 200;
		if (!resp.headers) resp.headers = bazic_strdup("");
		if (!resp.body) resp.body = bazic_strdup("");

		int has_len = bazic_headers_has(resp.headers, "Content-Length");
		int has_conn = bazic_headers_has(resp.headers, "Connection");
		char status_line[128];
		snprintf(status_line, sizeof(status_line), "HTTP/1.1 %lld %s\r\n", (long long)resp.status, bazic_status_text(resp.status));
		bazic_send_all_socket(client, status_line, (int)strlen(status_line));
		const char *hptr2 = resp.headers;
		while (*hptr2) {
			const char *line_end2 = strchr(hptr2, '\n');
			if (!line_end2) line_end2 = hptr2 + strlen(hptr2);
			size_t l2 = (size_t)(line_end2 - hptr2);
			if (l2 > 0) {
				char *line = bazic_strndup(hptr2, l2);
				if (line && line[l2 - 1] == '\r') line[l2 - 1] = '\0';
				if (line && line[0] != '\0') {
					bazic_send_all_socket(client, line, (int)strlen(line));
					bazic_send_all_socket(client, "\r\n", 2);
				}
				if (line) free(line);
			}
			if (*line_end2 == '\0') break;
			hptr2 = line_end2 + 1;
		}
		if (!has_len) {
			char lenbuf[64];
			snprintf(lenbuf, sizeof(lenbuf), "Content-Length: %u\r\n", (unsigned)strlen(resp.body));
			bazic_send_all_socket(client, lenbuf, (int)strlen(lenbuf));
		}
		if (!has_conn) {
			bazic_send_all_socket(client, "Connection: close\r\n", 19);
		}
		bazic_send_all_socket(client, "\r\n", 2);
		if (resp.body && resp.body[0] != '\0') {
			bazic_send_all_socket(client, resp.body, (int)strlen(resp.body));
		}
		if (params_out) {
			free(params_out);
		}
		closesocket(client);
		free(method);
		free(query);
		free(headers);
		free(cookies);
		free(body);
		free(path);
		free(remote_addr);
	}
	closesocket(server);
	WSACleanup();
	return ok_bool(true);
#else
	char host[256];
	char port[16];
	host[0] = '\0';
	port[0] = '\0';
	if (addr[0] == ':') {
		strcpy(host, "0.0.0.0");
		strncpy(port, addr + 1, sizeof(port) - 1);
		port[sizeof(port) - 1] = '\0';
	} else {
		const char *colon = strrchr(addr, ':');
		if (!colon) {
			return err_bool("http_serve_app: addr must be host:port or :port");
		}
		size_t hlen = (size_t)(colon - addr);
		if (hlen >= sizeof(host)) {
			return err_bool("http_serve_app: host too long");
		}
		memcpy(host, addr, hlen);
		host[hlen] = '\0';
		strncpy(port, colon + 1, sizeof(port) - 1);
		port[sizeof(port) - 1] = '\0';
		if (host[0] == '\0') {
			strcpy(host, "0.0.0.0");
		}
	}
	struct addrinfo hints;
	memset(&hints, 0, sizeof(hints));
	hints.ai_family = AF_INET;
	hints.ai_socktype = SOCK_STREAM;
	hints.ai_flags = AI_PASSIVE;
	struct addrinfo *res = NULL;
	if (getaddrinfo(host, port, &hints, &res) != 0) {
		return err_bool("http_serve_app: getaddrinfo failed");
	}
	int server = socket(res->ai_family, res->ai_socktype, res->ai_protocol);
	if (server < 0) {
		freeaddrinfo(res);
		return err_bool("http_serve_app: socket failed");
	}
	int opt = 1;
	setsockopt(server, SOL_SOCKET, SO_REUSEADDR, &opt, sizeof(opt));
	if (bind(server, res->ai_addr, res->ai_addrlen) != 0) {
		close(server);
		freeaddrinfo(res);
		return err_bool("http_serve_app: bind failed");
	}
	freeaddrinfo(res);
	if (listen(server, 64) != 0) {
		close(server);
		return err_bool("http_serve_app: listen failed");
	}
	for (;;) {
		struct sockaddr_storage peer;
		socklen_t peerlen = sizeof(peer);
		int client = accept(server, (struct sockaddr *)&peer, &peerlen);
		if (client < 0) {
			close(server);
			return err_bool("http_serve_app: accept failed");
		}
		if (read_timeout_ms > 0) {
			struct timeval tv;
			tv.tv_sec = (int)(read_timeout_ms / 1000);
			tv.tv_usec = (int)((read_timeout_ms % 1000) * 1000);
			setsockopt(client, SOL_SOCKET, SO_RCVTIMEO, &tv, sizeof(tv));
		}
		if (write_timeout_ms > 0) {
			struct timeval tv;
			tv.tv_sec = (int)(write_timeout_ms / 1000);
			tv.tv_usec = (int)((write_timeout_ms % 1000) * 1000);
			setsockopt(client, SOL_SOCKET, SO_SNDTIMEO, &tv, sizeof(tv));
		}

		char *buf = NULL;
		size_t len = 0;
		size_t cap = 0;
		const size_t max_header = 65536;
		int header_found = 0;
		while (!header_found) {
			char tmp[4096];
			int n = recv(client, tmp, sizeof(tmp), 0);
			if (n <= 0) {
				break;
			}
			if (cap < len + (size_t)n + 1) {
				size_t next = cap == 0 ? 8192 : cap * 2;
				while (next < len + (size_t)n + 1) next *= 2;
				char *nbuf = (char *)realloc(buf, next);
				if (!nbuf) {
					free(buf);
					buf = NULL;
					break;
				}
				buf = nbuf;
				cap = next;
			}
			memcpy(buf + len, tmp, (size_t)n);
			len += (size_t)n;
			buf[len] = '\0';
			if (len >= 4 && strstr(buf, "\r\n\r\n")) {
				header_found = 1;
				break;
			}
			if (len > max_header) {
				break;
			}
		}
		if (!buf || !header_found) {
			if (buf) free(buf);
			bazic_send_simple_response(client, 400, "bad request");
			close(client);
			continue;
		}
		char *header_end = strstr(buf, "\r\n\r\n");
		size_t header_len = (size_t)(header_end - buf);
		char *line_end = strstr(buf, "\r\n");
		if (!line_end) {
			free(buf);
			bazic_send_simple_response(client, 400, "bad request");
			close(client);
			continue;
		}
		size_t line_len = (size_t)(line_end - buf);
		char *sp1 = memchr(buf, ' ', line_len);
		char *sp2 = sp1 ? memchr(sp1 + 1, ' ', (size_t)(buf + line_len - (sp1 + 1))) : NULL;
		if (!sp1 || !sp2) {
			free(buf);
			bazic_send_simple_response(client, 400, "bad request");
			close(client);
			continue;
		}
		char *method = bazic_strndup(buf, (size_t)(sp1 - buf));
		char *target = bazic_strndup(sp1 + 1, (size_t)(sp2 - sp1 - 1));
		if (!method || !target) {
			free(buf);
			free(method);
			free(target);
			bazic_send_simple_response(client, 500, "server error");
			close(client);
			continue;
		}
		bazic_upper_inplace(method);
		char *query = NULL;
		char *qmark = strchr(target, '?');
		if (qmark) {
			query = bazic_strdup(qmark + 1);
			*qmark = '\0';
		} else {
			query = bazic_strdup("");
		}
		if (!query) query = bazic_strdup("");
		char *path = target;
		if (path[0] == '\0') {
			free(path);
			path = bazic_strdup("/");
		}
		if (path) {
			bazic_normalize_path(path);
		}

		char *headers = NULL;
		size_t headers_len = 0;
		size_t headers_cap = 0;
		char *cookies = NULL;
		size_t cookies_len = 0;
		size_t cookies_cap = 0;
		int64_t content_length = 0;
		char *hptr = line_end + 2;
		char *hend = buf + header_len;
		while (hptr < hend) {
			char *eol = strstr(hptr, "\r\n");
			if (!eol || eol > hend) {
				break;
			}
			if (eol == hptr) {
				break;
			}
			char *colon = memchr(hptr, ':', (size_t)(eol - hptr));
			if (colon) {
				size_t klen = (size_t)(colon - hptr);
				char *val = colon + 1;
				while (val < eol && (*val == ' ' || *val == '\t')) val++;
				size_t vlen = (size_t)(eol - val);
				bazic_append_str(&headers, &headers_len, &headers_cap, hptr, klen);
				bazic_append_str(&headers, &headers_len, &headers_cap, ": ", 2);
				bazic_append_str(&headers, &headers_len, &headers_cap, val, vlen);
				bazic_append_str(&headers, &headers_len, &headers_cap, "\n", 1);
				if (klen == strlen("Content-Length") && bazic_strnicmp(hptr, "Content-Length", klen) == 0) {
					char *endp = NULL;
					long long v = strtoll(val, &endp, 10);
					if (endp && endp != val && v > 0) {
						content_length = (int64_t)v;
					}
				}
				if (klen == strlen("Cookie") && bazic_strnicmp(hptr, "Cookie", klen) == 0) {
					const char *c = val;
					const char *cend = eol;
					while (c < cend) {
						while (c < cend && (*c == ' ' || *c == '\t' || *c == ';')) c++;
						const char *eq = memchr(c, '=', (size_t)(cend - c));
						if (!eq) break;
						const char *vstart = eq + 1;
						const char *vend = vstart;
						while (vend < cend && *vend != ';') vend++;
						bazic_append_str(&cookies, &cookies_len, &cookies_cap, c, (size_t)(eq - c));
						bazic_append_str(&cookies, &cookies_len, &cookies_cap, "=", 1);
						bazic_append_str(&cookies, &cookies_len, &cookies_cap, vstart, (size_t)(vend - vstart));
						bazic_append_str(&cookies, &cookies_len, &cookies_cap, "\n", 1);
						c = vend;
					}
				}
			}
			hptr = eol + 2;
		}
		if (!headers) headers = bazic_strdup("");
		if (!cookies) cookies = bazic_strdup("");
		if (content_length < 0) content_length = 0;
		if (max_body > 0 && content_length > max_body) {
			free(buf);
			free(method);
			free(query);
			free(headers);
			free(cookies);
			free(path);
			bazic_send_simple_response(client, 413, "payload too large");
			close(client);
			continue;
		}
		size_t body_in_buf = len - (header_len + 4);
		char *body = NULL;
		if (content_length > 0) {
			body = (char *)malloc((size_t)content_length + 1);
			if (!body) {
				free(buf);
				free(method);
				free(query);
				free(headers);
				free(cookies);
				free(path);
				bazic_send_simple_response(client, 500, "server error");
				close(client);
				continue;
			}
			size_t copied = 0;
			if (body_in_buf > 0) {
				size_t ncopy = body_in_buf < (size_t)content_length ? body_in_buf : (size_t)content_length;
				memcpy(body, header_end + 4, ncopy);
				copied = ncopy;
			}
			while (copied < (size_t)content_length) {
				int n = recv(client, body + copied, (int)((size_t)content_length - copied), 0);
				if (n <= 0) break;
				copied += (size_t)n;
			}
			body[copied] = '\0';
		} else {
			body = bazic_strdup("");
		}
		free(buf);

		char remote[128];
		remote[0] = '\0';
		if (peer.ss_family == AF_INET) {
			struct sockaddr_in *sa = (struct sockaddr_in *)&peer;
			char ip[64];
			inet_ntop(AF_INET, &sa->sin_addr, ip, sizeof(ip));
			snprintf(remote, sizeof(remote), "%s:%d", ip, ntohs(sa->sin_port));
		}
		char *remote_addr = bazic_strdup(remote[0] ? remote : "");

		ServerResponse resp;
		int handled = 0;
		char *params_out = NULL;
		for (int64_t i = 0; i < __bazic_routes_len; i++) {
			BazicRoute *route = &__bazic_routes[i];
			if (route->method && strcmp(route->method, method) == 0) {
				if (bazic_match_route(path, route->path ? route->path : "", &params_out)) {
					ServerRequest req;
					req.method = bazic_arc_strdup(method);
					req.path = bazic_arc_strdup(path);
					req.query = bazic_arc_strdup(query);
					req.headers = bazic_arc_strdup(headers);
					req.body = bazic_arc_strdup(body);
					req.remote_addr = bazic_arc_strdup(remote_addr ? remote_addr : "");
					req.cookies = bazic_arc_strdup(cookies);
					req.params = bazic_arc_strdup(params_out ? params_out : "");
					resp = route->handler(req);
					__bazic_rc_release(req.method);
					__bazic_rc_release(req.path);
					__bazic_rc_release(req.query);
					__bazic_rc_release(req.headers);
					__bazic_rc_release(req.body);
					__bazic_rc_release(req.remote_addr);
					__bazic_rc_release(req.cookies);
					__bazic_rc_release(req.params);
					handled = 1;
					break;
				}
			}
		}
		if (!handled) {
			resp.status = 404;
			resp.headers = bazic_strdup("Content-Type: text/plain; charset=utf-8");
			resp.body = bazic_strdup("not found");
		}
		if (resp.status <= 0) resp.status = 200;
		if (!resp.headers) resp.headers = bazic_strdup("");
		if (!resp.body) resp.body = bazic_strdup("");

		int has_len = bazic_headers_has(resp.headers, "Content-Length");
		int has_conn = bazic_headers_has(resp.headers, "Connection");
		char status_line[128];
		snprintf(status_line, sizeof(status_line), "HTTP/1.1 %lld %s\r\n", (long long)resp.status, bazic_status_text(resp.status));
		bazic_send_all_socket(client, status_line, (int)strlen(status_line));
		const char *hptr2 = resp.headers;
		while (*hptr2) {
			const char *line_end2 = strchr(hptr2, '\n');
			if (!line_end2) line_end2 = hptr2 + strlen(hptr2);
			size_t l2 = (size_t)(line_end2 - hptr2);
			if (l2 > 0) {
				char *line = bazic_strndup(hptr2, l2);
				if (line && line[l2 - 1] == '\r') line[l2 - 1] = '\0';
				if (line && line[0] != '\0') {
					bazic_send_all_socket(client, line, (int)strlen(line));
					bazic_send_all_socket(client, "\r\n", 2);
				}
				if (line) free(line);
			}
			if (*line_end2 == '\0') break;
			hptr2 = line_end2 + 1;
		}
		if (!has_len) {
			char lenbuf[64];
			snprintf(lenbuf, sizeof(lenbuf), "Content-Length: %u\r\n", (unsigned)strlen(resp.body));
			bazic_send_all_socket(client, lenbuf, (int)strlen(lenbuf));
		}
		if (!has_conn) {
			bazic_send_all_socket(client, "Connection: close\r\n", 19);
		}
		bazic_send_all_socket(client, "\r\n", 2);
		if (resp.body && resp.body[0] != '\0') {
			bazic_send_all_socket(client, resp.body, (int)strlen(resp.body));
		}
		if (params_out) {
			free(params_out);
		}
		close(client);
		free(method);
		free(query);
		free(headers);
		free(cookies);
		free(body);
		free(path);
		free(remote_addr);
	}
	close(server);
	return ok_bool(true);
#endif
}
Result_bool_Error __std_http_serve_text(char *addr, char *body) {
#ifdef _WIN32
	if (!addr) {
		return err_bool("http_serve_text: null addr");
	}
	if (!body) {
		body = "";
	}
	char host[256];
	char port[16];
	host[0] = '\0';
	port[0] = '\0';
	if (addr[0] == ':') {
		strcpy(host, "0.0.0.0");
		strncpy(port, addr + 1, sizeof(port) - 1);
		port[sizeof(port) - 1] = '\0';
	} else {
		const char *colon = strrchr(addr, ':');
		if (!colon) {
			return err_bool("http_serve_text: addr must be host:port or :port");
		}
		size_t hlen = (size_t)(colon - addr);
		if (hlen >= sizeof(host)) {
			return err_bool("http_serve_text: host too long");
		}
		memcpy(host, addr, hlen);
		host[hlen] = '\0';
		strncpy(port, colon + 1, sizeof(port) - 1);
		port[sizeof(port) - 1] = '\0';
		if (host[0] == '\0') {
			strcpy(host, "0.0.0.0");
		}
	}
	WSADATA wsa;
	if (WSAStartup(MAKEWORD(2, 2), &wsa) != 0) {
		return err_bool("http_serve_text: WSAStartup failed");
	}
	struct addrinfo hints;
	memset(&hints, 0, sizeof(hints));
	hints.ai_family = AF_INET;
	hints.ai_socktype = SOCK_STREAM;
	hints.ai_protocol = IPPROTO_TCP;
	hints.ai_flags = AI_PASSIVE;
	struct addrinfo *res = NULL;
	if (getaddrinfo(host, port, &hints, &res) != 0) {
		WSACleanup();
		return err_bool("http_serve_text: getaddrinfo failed");
	}
	SOCKET server = socket(res->ai_family, res->ai_socktype, res->ai_protocol);
	if (server == INVALID_SOCKET) {
		freeaddrinfo(res);
		WSACleanup();
		return err_bool("http_serve_text: socket failed");
	}
	int opt = 1;
	setsockopt(server, SOL_SOCKET, SO_REUSEADDR, (const char *)&opt, sizeof(opt));
	if (bind(server, res->ai_addr, (int)res->ai_addrlen) == SOCKET_ERROR) {
		closesocket(server);
		freeaddrinfo(res);
		WSACleanup();
		return err_bool("http_serve_text: bind failed");
	}
	freeaddrinfo(res);
	if (listen(server, 10) == SOCKET_ERROR) {
		closesocket(server);
		WSACleanup();
		return err_bool("http_serve_text: listen failed");
	}
	for (;;) {
		SOCKET client = accept(server, NULL, NULL);
		if (client == INVALID_SOCKET) {
			closesocket(server);
			WSACleanup();
			return err_bool("http_serve_text: accept failed");
		}
		char reqbuf[1024];
		recv(client, reqbuf, sizeof(reqbuf), 0);
		char header[256];
		size_t bodyLen = strlen(body);
		snprintf(header, sizeof(header),
			"HTTP/1.1 200 OK\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: %u\r\nConnection: close\r\n\r\n",
			(unsigned)bodyLen);
		send(client, header, (int)strlen(header), 0);
		if (bodyLen > 0) {
			send(client, body, (int)bodyLen, 0);
		}
		closesocket(client);
	}
	closesocket(server);
	WSACleanup();
	return ok_bool(true);
#else
	if (!addr) {
		return err_bool("http_serve_text: null addr");
	}
	if (!body) {
		body = "";
	}
	char host[256];
	char port[16];
	host[0] = '\0';
	port[0] = '\0';
	if (addr[0] == ':') {
		strcpy(host, "0.0.0.0");
		strncpy(port, addr + 1, sizeof(port) - 1);
		port[sizeof(port) - 1] = '\0';
	} else {
		const char *colon = strrchr(addr, ':');
		if (!colon) {
			return err_bool("http_serve_text: addr must be host:port or :port");
		}
		size_t hlen = (size_t)(colon - addr);
		if (hlen >= sizeof(host)) {
			return err_bool("http_serve_text: host too long");
		}
		memcpy(host, addr, hlen);
		host[hlen] = '\0';
		strncpy(port, colon + 1, sizeof(port) - 1);
		port[sizeof(port) - 1] = '\0';
		if (host[0] == '\0') {
			strcpy(host, "0.0.0.0");
		}
	}
	struct addrinfo hints;
	memset(&hints, 0, sizeof(hints));
	hints.ai_family = AF_INET;
	hints.ai_socktype = SOCK_STREAM;
	hints.ai_flags = AI_PASSIVE;
	struct addrinfo *res = NULL;
	if (getaddrinfo(host, port, &hints, &res) != 0) {
		return err_bool("http_serve_text: getaddrinfo failed");
	}
	int server = socket(res->ai_family, res->ai_socktype, res->ai_protocol);
	if (server < 0) {
		freeaddrinfo(res);
		return err_bool("http_serve_text: socket failed");
	}
	int opt = 1;
	setsockopt(server, SOL_SOCKET, SO_REUSEADDR, &opt, sizeof(opt));
	if (bind(server, res->ai_addr, res->ai_addrlen) != 0) {
		close(server);
		freeaddrinfo(res);
		return err_bool("http_serve_text: bind failed");
	}
	freeaddrinfo(res);
	if (listen(server, 10) != 0) {
		close(server);
		return err_bool("http_serve_text: listen failed");
	}
	for (;;) {
		int client = accept(server, NULL, NULL);
		if (client < 0) {
			close(server);
			return err_bool("http_serve_text: accept failed");
		}
		char reqbuf[1024];
		recv(client, reqbuf, sizeof(reqbuf), 0);
		char header[256];
		size_t bodyLen = strlen(body);
		snprintf(header, sizeof(header),
			"HTTP/1.1 200 OK\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: %u\r\nConnection: close\r\n\r\n",
			(unsigned)bodyLen);
		send(client, header, strlen(header), 0);
		if (bodyLen > 0) {
			send(client, body, bodyLen, 0);
		}
		close(client);
	}
	close(server);
	return ok_bool(true);
#endif
}

static void sha256_transform(uint32_t state[8], const uint8_t data[64]);

static const uint32_t k256[64] = {
	0x428a2f98U, 0x71374491U, 0xb5c0fbcfU, 0xe9b5dba5U,
	0x3956c25bU, 0x59f111f1U, 0x923f82a4U, 0xab1c5ed5U,
	0xd807aa98U, 0x12835b01U, 0x243185beU, 0x550c7dc3U,
	0x72be5d74U, 0x80deb1feU, 0x9bdc06a7U, 0xc19bf174U,
	0xe49b69c1U, 0xefbe4786U, 0x0fc19dc6U, 0x240ca1ccU,
	0x2de92c6fU, 0x4a7484aaU, 0x5cb0a9dcU, 0x76f988daU,
	0x983e5152U, 0xa831c66dU, 0xb00327c8U, 0xbf597fc7U,
	0xc6e00bf3U, 0xd5a79147U, 0x06ca6351U, 0x14292967U,
	0x27b70a85U, 0x2e1b2138U, 0x4d2c6dfcU, 0x53380d13U,
	0x650a7354U, 0x766a0abbU, 0x81c2c92eU, 0x92722c85U,
	0xa2bfe8a1U, 0xa81a664bU, 0xc24b8b70U, 0xc76c51a3U,
	0xd192e819U, 0xd6990624U, 0xf40e3585U, 0x106aa070U,
	0x19a4c116U, 0x1e376c08U, 0x2748774cU, 0x34b0bcb5U,
	0x391c0cb3U, 0x4ed8aa4aU, 0x5b9cca4fU, 0x682e6ff3U,
	0x748f82eeU, 0x78a5636fU, 0x84c87814U, 0x8cc70208U,
	0x90befffaU, 0xa4506cebU, 0xbef9a3f7U, 0xc67178f2U
};

static uint32_t rotr(uint32_t x, uint32_t n) {
	return (x >> n) | (x << (32 - n));
}

static void sha256_init_state(uint32_t state[8]) {
	state[0] = 0x6a09e667U;
	state[1] = 0xbb67ae85U;
	state[2] = 0x3c6ef372U;
	state[3] = 0xa54ff53aU;
	state[4] = 0x510e527fU;
	state[5] = 0x9b05688cU;
	state[6] = 0x1f83d9abU;
	state[7] = 0x5be0cd19U;
}

static void sha256_transform(uint32_t state[8], const uint8_t data[64]) {
	uint32_t m[64];
	for (int i = 0; i < 16; i++) {
		m[i] = (uint32_t)data[i * 4] << 24 |
		       (uint32_t)data[i * 4 + 1] << 16 |
		       (uint32_t)data[i * 4 + 2] << 8 |
		       (uint32_t)data[i * 4 + 3];
	}
	for (int i = 16; i < 64; i++) {
		uint32_t s0 = rotr(m[i - 15], 7) ^ rotr(m[i - 15], 18) ^ (m[i - 15] >> 3);
		uint32_t s1 = rotr(m[i - 2], 17) ^ rotr(m[i - 2], 19) ^ (m[i - 2] >> 10);
		m[i] = m[i - 16] + s0 + m[i - 7] + s1;
	}
	uint32_t a = state[0];
	uint32_t b = state[1];
	uint32_t c = state[2];
	uint32_t d = state[3];
	uint32_t e = state[4];
	uint32_t f = state[5];
	uint32_t g = state[6];
	uint32_t h = state[7];
	for (int i = 0; i < 64; i++) {
		uint32_t S1 = rotr(e, 6) ^ rotr(e, 11) ^ rotr(e, 25);
		uint32_t ch = (e & f) ^ ((~e) & g);
		uint32_t temp1 = h + S1 + ch + k256[i] + m[i];
		uint32_t S0 = rotr(a, 2) ^ rotr(a, 13) ^ rotr(a, 22);
		uint32_t maj = (a & b) ^ (a & c) ^ (b & c);
		uint32_t temp2 = S0 + maj;
		h = g;
		g = f;
		f = e;
		e = d + temp1;
		d = c;
		c = b;
		b = a;
		a = temp1 + temp2;
	}
	state[0] += a;
	state[1] += b;
	state[2] += c;
	state[3] += d;
	state[4] += e;
	state[5] += f;
	state[6] += g;
	state[7] += h;
}

static void sha256_write_digest(const uint32_t state[8], uint8_t out[32]) {
	for (int j = 0; j < 8; j++) {
		out[j * 4] = (uint8_t)(state[j] >> 24);
		out[j * 4 + 1] = (uint8_t)(state[j] >> 16);
		out[j * 4 + 2] = (uint8_t)(state[j] >> 8);
		out[j * 4 + 3] = (uint8_t)(state[j]);
	}
}

static void sha256_finalize_state(uint32_t state[8], const uint8_t *tail, size_t tail_len, uint64_t total_len, uint8_t out[32]) {
	uint8_t block[64];
	memset(block, 0, 64);
	if (tail_len > 0) {
		memcpy(block, tail, tail_len);
	}
	block[tail_len] = 0x80;
	if (tail_len >= 56) {
		sha256_transform(state, block);
		memset(block, 0, 64);
	}
	uint64_t bits = total_len * 8ULL;
	block[63] = (uint8_t)(bits);
	block[62] = (uint8_t)(bits >> 8);
	block[61] = (uint8_t)(bits >> 16);
	block[60] = (uint8_t)(bits >> 24);
	block[59] = (uint8_t)(bits >> 32);
	block[58] = (uint8_t)(bits >> 40);
	block[57] = (uint8_t)(bits >> 48);
	block[56] = (uint8_t)(bits >> 56);
	sha256_transform(state, block);
	sha256_write_digest(state, out);
}

static void sha256_from_state(const uint32_t initial_state[8], uint64_t prefix_len, const uint8_t *data, size_t len, uint8_t out[32]) {
	uint32_t state[8];
	memcpy(state, initial_state, sizeof(state));
	size_t i = 0;
	while (len - i >= 64) {
		sha256_transform(state, data + i);
		i += 64;
	}
	sha256_finalize_state(state, data + i, len - i, prefix_len + len, out);
}

static void sha256(const uint8_t *data, size_t len, uint8_t out[32]) {
	uint32_t state[8];
	sha256_init_state(state);
	size_t i = 0;
	while (len - i >= 64) {
		sha256_transform(state, data + i);
		i += 64;
	}
	sha256_finalize_state(state, data + i, len - i, len, out);
}

#if defined(_MSC_VER)
#define BAZIC_THREAD_LOCAL __declspec(thread)
#else
#define BAZIC_THREAD_LOCAL _Thread_local
#endif

static BAZIC_THREAD_LOCAL bool bazic_hmac_pad_cache_valid = false;
static BAZIC_THREAD_LOCAL size_t bazic_hmac_pad_cache_key_len = 0;
static BAZIC_THREAD_LOCAL uint8_t *bazic_hmac_pad_cache_key = NULL;
static BAZIC_THREAD_LOCAL uint32_t bazic_hmac_pad_cache_inner_state[8];
static BAZIC_THREAD_LOCAL uint32_t bazic_hmac_pad_cache_outer_state[8];

static void bazic_hmac_sha256_states(const uint8_t *key, size_t key_len, uint32_t inner_state[8], uint32_t outer_state[8]) {
	if (bazic_hmac_pad_cache_valid &&
		bazic_hmac_pad_cache_key_len == key_len &&
		(key_len == 0 || memcmp(bazic_hmac_pad_cache_key, key, key_len) == 0)) {
		memcpy(inner_state, bazic_hmac_pad_cache_inner_state, sizeof(bazic_hmac_pad_cache_inner_state));
		memcpy(outer_state, bazic_hmac_pad_cache_outer_state, sizeof(bazic_hmac_pad_cache_outer_state));
		return;
	}
	uint8_t key_block[64];
	memset(key_block, 0, sizeof(key_block));
	if (key_len > 64) {
		uint8_t hashed[32];
		sha256(key, key_len, hashed);
		memcpy(key_block, hashed, 32);
	} else if (key_len > 0) {
		memcpy(key_block, key, key_len);
	}
	uint8_t o_key_pad[64];
	uint8_t i_key_pad[64];
	for (int i = 0; i < 64; i++) {
		o_key_pad[i] = (uint8_t)(key_block[i] ^ 0x5c);
		i_key_pad[i] = (uint8_t)(key_block[i] ^ 0x36);
	}
	sha256_init_state(inner_state);
	sha256_transform(inner_state, i_key_pad);
	sha256_init_state(outer_state);
	sha256_transform(outer_state, o_key_pad);
	if (key_len == 0) {
		free(bazic_hmac_pad_cache_key);
		bazic_hmac_pad_cache_key = NULL;
		bazic_hmac_pad_cache_key_len = 0;
		memcpy(bazic_hmac_pad_cache_inner_state, inner_state, sizeof(bazic_hmac_pad_cache_inner_state));
		memcpy(bazic_hmac_pad_cache_outer_state, outer_state, sizeof(bazic_hmac_pad_cache_outer_state));
		bazic_hmac_pad_cache_valid = true;
		return;
	}
	uint8_t *cached_key = (uint8_t *)malloc(key_len);
	if (!cached_key) {
		return;
	}
	memcpy(cached_key, key, key_len);
	free(bazic_hmac_pad_cache_key);
	bazic_hmac_pad_cache_key = cached_key;
	bazic_hmac_pad_cache_key_len = key_len;
	memcpy(bazic_hmac_pad_cache_inner_state, inner_state, sizeof(bazic_hmac_pad_cache_inner_state));
	memcpy(bazic_hmac_pad_cache_outer_state, outer_state, sizeof(bazic_hmac_pad_cache_outer_state));
	bazic_hmac_pad_cache_valid = true;
}

static void hmac_sha256(const uint8_t *key, size_t key_len, const uint8_t *data, size_t data_len, uint8_t out[32]) {
	uint32_t inner_state[8];
	uint32_t outer_state[8];
	bazic_hmac_sha256_states(key, key_len, inner_state, outer_state);
	uint8_t inner_hash[32];
	sha256_from_state(inner_state, 64, data, data_len, inner_hash);
	sha256_from_state(outer_state, 64, inner_hash, sizeof(inner_hash), out);
}

char *__std_sha256_hex(char *s) {
	if (!s) {
		return bazic_arc_strdup("");
	}
	uint8_t hash[32];
	sha256((const uint8_t *)s, strlen(s), hash);
	static const char *hex = "0123456789abcdef";
	char *out = (char *)__bazic_rc_alloc_raw(65, BAZIC_ARC_STRING);
	for (int i = 0; i < 32; i++) {
		out[i * 2] = hex[(hash[i] >> 4) & 0xF];
		out[i * 2 + 1] = hex[hash[i] & 0xF];
	}
	out[64] = '\0';
	return out;
}

char *__std_hmac_sha256_hex(char *message, char *secret) {
	if (!message) {
		message = "";
	}
	if (!secret) {
		secret = "";
	}
	uint8_t digest[32];
	hmac_sha256((const uint8_t *)secret, strlen(secret), (const uint8_t *)message, strlen(message), digest);
	static const char *hex = "0123456789abcdef";
	char *out = (char *)__bazic_rc_alloc_raw(65, BAZIC_ARC_STRING);
	for (int i = 0; i < 32; i++) {
		out[i * 2] = hex[(digest[i] >> 4) & 0xF];
		out[i * 2 + 1] = hex[digest[i] & 0xF];
	}
	out[64] = '\0';
	return out;
}

static bool bazic_secure_random(uint8_t *buf, size_t bytes) {
	if (!buf || bytes == 0) {
		return true;
	}
#ifdef _WIN32
	return BCryptGenRandom(NULL, buf, (ULONG)bytes, BCRYPT_USE_SYSTEM_PREFERRED_RNG) == 0;
#else
	int fd = open("/dev/urandom", O_RDONLY);
	if (fd < 0) {
		return false;
	}
	size_t off = 0;
	while (off < bytes) {
		ssize_t n = read(fd, buf + off, bytes - off);
		if (n <= 0) {
			close(fd);
			return false;
		}
		off += (size_t)n;
	}
	close(fd);
	return true;
#endif
}

Result_string_Error __std_random_hex(int64_t n) {
	if (n <= 0) {
		return ok_string("");
	}
	size_t bytes = (size_t)n;
	uint8_t *buf = (uint8_t *)malloc(bytes);
	if (!buf) {
		return err_string("random_hex: out of memory");
	}
	if (!bazic_secure_random(buf, bytes)) {
		free(buf);
		return err_string("random_hex: secure rng unavailable");
	}
	char *out = (char *)malloc(bytes * 2 + 1);
	if (!out) {
		free(buf);
		return err_string("random_hex: out of memory");
	}
	static const char *hex = "0123456789abcdef";
	for (size_t i = 0; i < bytes; i++) {
		out[i * 2] = hex[(buf[i] >> 4) & 0xF];
		out[i * 2 + 1] = hex[buf[i] & 0xF];
	}
	out[bytes * 2] = '\0';
	free(buf);
	return ok_string_owned(out);
}

Result_string_Error __std_bcrypt_hash(char *password, int64_t cost) {
	(void)password;
	(void)cost;
	return err_string("bcrypt not supported in llvm backend");
}

Result_bool_Error __std_bcrypt_verify(char *password, char *hash) {
	(void)password;
	(void)hash;
	return err_bool("bcrypt not supported in llvm backend");
}

Result_string_Error __std_jwt_sign_hs256(char *header_json, char *payload_json, char *secret) {
	if (!header_json) {
		header_json = "";
	}
	char *header = bazic_base64url_encode_bytes((const uint8_t *)header_json, strlen(header_json));
	if (!header) {
		return err_string("jwt_sign_hs256: out of memory");
	}
	Result_string_Error out = __std_jwt_sign_hs256_prehdr(header, payload_json, secret);
	free(header);
	return out;
}

Result_string_Error __std_jwt_sign_hs256_prehdr(char *header_b64, char *payload_json, char *secret) {
	if (!header_b64) {
		header_b64 = "";
	}
	if (!payload_json) {
		payload_json = "";
	}
	if (!secret) {
		secret = "";
	}
	size_t header_len = strlen(header_b64);
	size_t raw_payload_len = strlen(payload_json);
	size_t payload_len = bazic_base64url_encoded_len(raw_payload_len);
	size_t signing_len = header_len + 1 + payload_len;
	size_t sig_len = bazic_base64url_encoded_len(32);
	size_t token_len = signing_len + 1 + sig_len;
	char *token = (char *)malloc(token_len + 1);
	if (!token) {
		return err_string("jwt_sign_hs256: out of memory");
	}
	memcpy(token, header_b64, header_len);
	token[header_len] = '.';
	bazic_base64url_encode_into((const uint8_t *)payload_json, raw_payload_len, token + header_len + 1);
	uint8_t digest[32];
	hmac_sha256((const uint8_t *)secret, strlen(secret), (const uint8_t *)token, signing_len, digest);
	token[signing_len] = '.';
	bazic_base64url_encode_into(digest, 32, token + signing_len + 1);
	token[token_len] = '\0';
	return ok_string_owned(token);
}

Result_bool_Error __std_jwt_verify_hs256(char *token, char *secret) {
	if (!token || token[0] == '\0') {
		return err_bool("invalid token");
	}
	if (!secret) {
		secret = "";
	}
	char *first = strchr(token, '.');
	if (!first) {
		return err_bool("invalid token");
	}
	char *second = strchr(first + 1, '.');
	if (!second) {
		return err_bool("invalid token");
	}
	if (strchr(second + 1, '.') != NULL) {
		return err_bool("invalid token");
	}
	size_t signing_len = (size_t)(second - token);
	char *sig = second + 1;
	uint8_t digest[32];
	char expected[44];
	hmac_sha256((const uint8_t *)secret, strlen(secret), (const uint8_t *)token, signing_len, digest);
	bazic_base64url_encode_into(digest, 32, expected);
	size_t sig_len = strlen(sig);
	size_t expected_len = bazic_base64url_encoded_len(32);
	bool match = false;
	if (sig_len == expected_len) {
		unsigned char diff = 0;
		for (size_t i = 0; i < sig_len; i++) {
			diff |= (unsigned char)(sig[i] ^ expected[i]);
		}
		match = (diff == 0);
	}
	return ok_bool(match);
}

Result_bool_Error __std_session_init(char *path) {
	if (!path || path[0] == '\0') {
		return err_bool("session_init: empty path");
	}
	if (strcmp(path, "memory") == 0 || strcmp(path, "memory:") == 0) {
		return ok_bool(true);
	}
	return err_bool("session_init: only memory store supported in llvm backend");
}

Result_bool_Error __std_session_put(char *path, char *token_hash, char *user_id, char *expires_at) {
	if (!path || path[0] == '\0') {
		return err_bool("session_put: empty path");
	}
	if (!token_hash || token_hash[0] == '\0') {
		return err_bool("session_put: empty token");
	}
	if (strcmp(path, "memory") != 0 && strcmp(path, "memory:") != 0) {
		return err_bool("session_put: only memory store supported in llvm backend");
	}
	time_t exp = 0;
	if (expires_at && expires_at[0] != '\0') {
		int year, month, day, hour, minute, second;
		if (sscanf(expires_at, "%4d-%2d-%2dT%2d:%2d:%2dZ", &year, &month, &day, &hour, &minute, &second) != 6) {
			return err_bool("session_put: invalid expires_at");
		}
		struct tm tmv;
		memset(&tmv, 0, sizeof(tmv));
		tmv.tm_year = year - 1900;
		tmv.tm_mon = month - 1;
		tmv.tm_mday = day;
		tmv.tm_hour = hour;
		tmv.tm_min = minute;
		tmv.tm_sec = second;
		tmv.tm_isdst = 0;
		exp = bazic_timegm(&tmv);
	}
	BazicSessionEntry *prev = NULL;
	BazicSessionEntry *cur = bazic_session_head;
	while (cur) {
		if (strcmp(cur->token, token_hash) == 0) {
			break;
		}
		prev = cur;
		cur = cur->next;
	}
	if (!cur) {
		cur = (BazicSessionEntry *)malloc(sizeof(BazicSessionEntry));
		if (!cur) {
			return err_bool("session_put: out of memory");
		}
		memset(cur, 0, sizeof(BazicSessionEntry));
		cur->token = bazic_strdup(token_hash);
		cur->next = bazic_session_head;
		bazic_session_head = cur;
	}
	if (cur->user) {
		free(cur->user);
	}
	cur->user = bazic_strdup(user_id ? user_id : "");
	cur->expires = exp;
	return ok_bool(true);
}

Result_string_Error __std_session_get_user(char *path, char *token_hash) {
	if (!path || path[0] == '\0') {
		return err_string("session_get_user: empty path");
	}
	if (!token_hash || token_hash[0] == '\0') {
		return err_string("session_get_user: empty token");
	}
	if (strcmp(path, "memory") != 0 && strcmp(path, "memory:") != 0) {
		return err_string("session_get_user: only memory store supported in llvm backend");
	}
	BazicSessionEntry *prev = NULL;
	BazicSessionEntry *cur = bazic_session_head;
	while (cur) {
		if (strcmp(cur->token, token_hash) == 0) {
			break;
		}
		prev = cur;
		cur = cur->next;
	}
	if (!cur) {
		return err_string("session_get_user: not found");
	}
	if (cur->expires != 0) {
		time_t now = time(NULL);
		if (now > cur->expires) {
			if (prev) {
				prev->next = cur->next;
			} else {
				bazic_session_head = cur->next;
			}
			free(cur->token);
			free(cur->user);
			free(cur);
			return err_string("session_get_user: expired");
		}
	}
	return ok_string(cur->user ? cur->user : "");
}

Result_bool_Error __std_session_delete(char *path, char *token_hash) {
	if (!path || path[0] == '\0') {
		return err_bool("session_delete: empty path");
	}
	if (!token_hash || token_hash[0] == '\0') {
		return err_bool("session_delete: empty token");
	}
	if (strcmp(path, "memory") != 0 && strcmp(path, "memory:") != 0) {
		return err_bool("session_delete: only memory store supported in llvm backend");
	}
	BazicSessionEntry *prev = NULL;
	BazicSessionEntry *cur = bazic_session_head;
	while (cur) {
		if (strcmp(cur->token, token_hash) == 0) {
			break;
		}
		prev = cur;
		cur = cur->next;
	}
	if (!cur) {
		return ok_bool(true);
	}
	if (prev) {
		prev->next = cur->next;
	} else {
		bazic_session_head = cur->next;
	}
	free(cur->token);
	free(cur->user);
	free(cur);
	return ok_bool(true);
}

#endif /* !BAZIC_RT_CORE_ONLY (HTTP/DB/Session/Crypto) */

static char *bazic_kv_get(const char *kv, const char *key, char sep) {
	if (!kv || !key || key[0] == '\0') {
		return bazic_strdup("");
	}
	size_t keylen = strlen(key);
	const char *p = kv;
	while (*p) {
		const char *line_end = strchr(p, '\n');
		if (!line_end) {
			line_end = p + strlen(p);
		}
		const char *eq = memchr(p, sep, (size_t)(line_end - p));
		if (eq && (size_t)(eq - p) == keylen && strncmp(p, key, keylen) == 0) {
			const char *val = eq + 1;
			size_t vlen = (size_t)(line_end - val);
			return bazic_strndup(val, vlen);
		}
		if (*line_end == '\0') {
			break;
		}
		p = line_end + 1;
	}
	return bazic_strdup("");
}

char *__std_kv_get(char *kv, char *key) {
	return bazic_arc_take_cstr(bazic_kv_get(kv, key, '='));
}

char *__std_header_get(char *headers, char *key) {
	if (!headers || !key || key[0] == '\0') {
		return bazic_arc_strdup("");
	}
	size_t keylen = strlen(key);
	const char *p = headers;
	while (*p) {
		const char *line_end = strchr(p, '\n');
		if (!line_end) {
			line_end = p + strlen(p);
		}
		const char *colon = memchr(p, ':', (size_t)(line_end - p));
		if (colon) {
			size_t klen = (size_t)(colon - p);
			while (klen > 0 && p[klen - 1] == ' ') {
				klen--;
			}
			if (klen == keylen && bazic_strnicmp(p, key, klen) == 0) {
				const char *val = colon + 1;
				while (val < line_end && *val == ' ') {
					val++;
				}
				size_t vlen = (size_t)(line_end - val);
				return bazic_arc_strndup(val, vlen);
			}
		}
		if (*line_end == '\0') {
			break;
		}
		p = line_end + 1;
	}
	return bazic_arc_strdup("");
}

char *__std_query_get(char *query, char *key) {
	if (!query || !key || key[0] == '\0') {
		return bazic_arc_strdup("");
	}
	size_t keylen = strlen(key);
	const char *p = query;
	while (*p) {
		const char *amp = strchr(p, '&');
		if (!amp) {
			amp = p + strlen(p);
		}
		const char *eq = memchr(p, '=', (size_t)(amp - p));
		if (eq && (size_t)(eq - p) == keylen && strncmp(p, key, keylen) == 0) {
			const char *val = eq + 1;
			size_t vlen = (size_t)(amp - val);
			return bazic_arc_strndup(val, vlen);
		}
		if (*amp == '\0') {
			break;
		}
		p = amp + 1;
	}
	return bazic_arc_strdup("");
}

static void bazic_arc_print_stats_atexit(void) {
	fprintf(stderr, "[bazic-arc] live=%lld freed=%lld\n",
		(long long)__bazic_arc_live_count(),
		(long long)__bazic_arc_freed_count());
}

void __bazic_set_args(int argc, char **argv) {
	bazic_argc = argc;
	bazic_argv = argv;
	const char *stats = getenv("BAZIC_ARC_STATS");
	if (stats && strcmp(stats, "1") == 0) {
		atexit(bazic_arc_print_stats_atexit);
	}
}

void __bazic_print_str(char *s, int64_t newline) {
	const char *safe = s ? s : "";
	fputs(safe, stdout);
	if (newline != 0) {
		fputc('\n', stdout);
	}
}

char *__std_args(void) {
	if (bazic_argc <= 1 || bazic_argv == NULL) {
		return bazic_arc_strdup("");
	}
	size_t count = (size_t)(bazic_argc - 1);
	size_t total = 0;
	for (size_t i = 0; i < count; i++) {
		char *arg = bazic_argv[i + 1];
		if (arg) {
			total += strlen(arg);
		}
		if (i + 1 < count) {
			total += 1;
		}
	}
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)(total + 1), BAZIC_ARC_STRING);
	size_t off = 0;
	for (size_t i = 0; i < count; i++) {
		char *arg = bazic_argv[i + 1];
		if (arg) {
			size_t n = strlen(arg);
			memcpy(out + off, arg, n);
			off += n;
		}
		if (i + 1 < count) {
			out[off++] = '\n';
		}
	}
	out[off] = '\0';
	return out;
}

Result_string_Error __std_getenv(char *key) {
	if (!key || key[0] == '\0') {
		return err_string("env: empty key");
	}
	const char *val = getenv(key);
	if (!val) {
		return err_string("env: not set");
	}
	return ok_string(val);
}

Result_string_Error __std_cwd(void) {
	char *buf = NULL;
#ifdef _WIN32
	buf = _getcwd(NULL, 0);
#else
	buf = getcwd(NULL, 0);
#endif
	if (!buf) {
		return err_string("cwd: failed");
	}
	Result_string_Error r = ok_string_owned(buf);
	return r;
}

Result_bool_Error __std_chdir(char *path) {
	if (!path || path[0] == '\0') {
		return err_bool("chdir: empty path");
	}
#ifdef _WIN32
	if (_chdir(path) != 0) {
		return err_bool("chdir: failed");
	}
#else
	if (chdir(path) != 0) {
		return err_bool("chdir: failed");
	}
#endif
	return ok_bool(true);
}

Result_string_Error __std_env_list(void) {
	char *out = NULL;
	size_t len = 0;
	size_t cap = 0;
#ifdef _WIN32
	LPCH block = GetEnvironmentStringsA();
	if (!block) {
		return err_string("env: failed");
	}
	for (LPCH p = block; *p != '\0'; p += strlen(p) + 1) {
		size_t n = strlen(p);
		append_str(&out, &cap, &len, p);
		if (n > 0) {
			append_str(&out, &cap, &len, "\n");
		}
	}
	FreeEnvironmentStringsA(block);
#else
	extern char **environ;
	if (!environ) {
		return ok_string("");
	}
	for (char **p = environ; *p != NULL; p++) {
		append_str(&out, &cap, &len, *p);
		append_str(&out, &cap, &len, "\n");
	}
#endif
	if (!out) {
		return ok_string("");
	}
	if (len > 0 && out[len - 1] == '\n') {
		out[len - 1] = '\0';
	}
	return ok_string_owned(out);
}

Result_string_Error __std_temp_dir(void) {
#ifdef _WIN32
	char buf[MAX_PATH];
	DWORD n = GetTempPathA(MAX_PATH, buf);
	if (n == 0 || n > MAX_PATH) {
		return err_string("temp: failed");
	}
	return ok_string(buf);
#else
	const char *val = getenv("TMPDIR");
	if (!val || val[0] == '\0') {
		val = "/tmp";
	}
	return ok_string(val);
#endif
}

Result_string_Error __std_exe_path(void) {
#ifdef _WIN32
	char buf[MAX_PATH];
	DWORD n = GetModuleFileNameA(NULL, buf, MAX_PATH);
	if (n == 0 || n >= MAX_PATH) {
		return err_string("exe_path: failed");
	}
	return ok_string(buf);
#elif __APPLE__
	uint32_t size = 0;
	_NSGetExecutablePath(NULL, &size);
	if (size == 0) {
		return err_string("exe_path: failed");
	}
	char *buf = (char *)malloc(size + 1);
	if (!buf) {
		return err_string("exe_path: out of memory");
	}
	if (_NSGetExecutablePath(buf, &size) != 0) {
		free(buf);
		return err_string("exe_path: failed");
	}
	buf[size] = '\0';
	return ok_string_owned(buf);
#else
	char buf[4096];
	ssize_t n = readlink("/proc/self/exe", buf, sizeof(buf) - 1);
	if (n <= 0) {
		if (bazic_argv && bazic_argv[0]) {
			return ok_string(bazic_argv[0]);
		}
		return err_string("exe_path: failed");
	}
	buf[n] = '\0';
	return ok_string(buf);
#endif
}

Result_string_Error __std_home_dir(void) {
#ifdef _WIN32
	const char *val = getenv("USERPROFILE");
#else
	const char *val = getenv("HOME");
#endif
	if (!val || val[0] == '\0') {
		return err_string("home: not set");
	}
	return ok_string(val);
}

Result_string_Error __std_web_get_json(char *key) {
	(void)key;
	return err_string("web_get_json: wasm only");
}

Result_bool_Error __std_web_set_json(char *key, char *jsonText) {
	(void)key;
	(void)jsonText;
	return err_bool("web_set_json: wasm only");
}

static const char bazic_b64_table[] = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
static const char bazic_b64url_table[] = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_";

static size_t bazic_base64url_encoded_len(size_t len) {
	size_t out_len = ((len + 2) / 3) * 4;
	size_t mod = len % 3;
	if (mod == 1) {
		return out_len - 2;
	}
	if (mod == 2) {
		return out_len - 1;
	}
	return out_len;
}

static char *bazic_base64_encode_bytes_table(const uint8_t *data, size_t len, const char *table, bool trim_padding) {
	if (!data || len == 0) {
		return bazic_strdup("");
	}
	size_t full_len = (len / 3) * 3;
	size_t out_len = trim_padding ? bazic_base64url_encoded_len(len) : ((len + 2) / 3) * 4;
	char *out = (char *)malloc(out_len + 1);
	if (!out) {
		return NULL;
	}
	size_t i = 0;
	size_t j = 0;
	while (i < full_len) {
		uint32_t triple = ((uint32_t)data[i] << 16) | ((uint32_t)data[i + 1] << 8) | (uint32_t)data[i + 2];
		out[j++] = table[(triple >> 18) & 0x3F];
		out[j++] = table[(triple >> 12) & 0x3F];
		out[j++] = table[(triple >> 6) & 0x3F];
		out[j++] = table[triple & 0x3F];
		i += 3;
	}
	size_t tail = len - full_len;
	if (tail == 1) {
		uint32_t triple = (uint32_t)data[i] << 16;
		out[j++] = table[(triple >> 18) & 0x3F];
		out[j++] = table[(triple >> 12) & 0x3F];
		if (!trim_padding) {
			out[j++] = '=';
			out[j++] = '=';
		}
	} else if (tail == 2) {
		uint32_t triple = ((uint32_t)data[i] << 16) | ((uint32_t)data[i + 1] << 8);
		out[j++] = table[(triple >> 18) & 0x3F];
		out[j++] = table[(triple >> 12) & 0x3F];
		out[j++] = table[(triple >> 6) & 0x3F];
		if (!trim_padding) {
			out[j++] = '=';
		}
	}
	out[j] = '\0';
	return out;
}

static void bazic_base64url_encode_into(const uint8_t *data, size_t len, char *out) {
	size_t full_len = (len / 3) * 3;
	size_t i = 0;
	size_t j = 0;
	while (i < full_len) {
		uint32_t triple = ((uint32_t)data[i] << 16) | ((uint32_t)data[i + 1] << 8) | (uint32_t)data[i + 2];
		out[j++] = bazic_b64url_table[(triple >> 18) & 0x3F];
		out[j++] = bazic_b64url_table[(triple >> 12) & 0x3F];
		out[j++] = bazic_b64url_table[(triple >> 6) & 0x3F];
		out[j++] = bazic_b64url_table[triple & 0x3F];
		i += 3;
	}
	size_t tail = len - full_len;
	if (tail == 1) {
		uint32_t triple = (uint32_t)data[i] << 16;
		out[j++] = bazic_b64url_table[(triple >> 18) & 0x3F];
		out[j++] = bazic_b64url_table[(triple >> 12) & 0x3F];
	} else if (tail == 2) {
		uint32_t triple = ((uint32_t)data[i] << 16) | ((uint32_t)data[i + 1] << 8);
		out[j++] = bazic_b64url_table[(triple >> 18) & 0x3F];
		out[j++] = bazic_b64url_table[(triple >> 12) & 0x3F];
		out[j++] = bazic_b64url_table[(triple >> 6) & 0x3F];
	}
	out[j] = '\0';
}

static char *bazic_base64url_encode_bytes(const uint8_t *data, size_t len) {
	return bazic_base64_encode_bytes_table(data, len, bazic_b64url_table, true);
}

char *__std_base64_encode(char *s) {
	return bazic_arc_take_cstr(bazic_base64_encode_bytes_table((const uint8_t *)s, s ? strlen(s) : 0, bazic_b64_table, false));
}

static const uint8_t bazic_b64_decode_table[256] = {
	['A'] = 1,  ['B'] = 2,  ['C'] = 3,  ['D'] = 4,  ['E'] = 5,  ['F'] = 6,  ['G'] = 7,  ['H'] = 8,
	['I'] = 9,  ['J'] = 10, ['K'] = 11, ['L'] = 12, ['M'] = 13, ['N'] = 14, ['O'] = 15, ['P'] = 16,
	['Q'] = 17, ['R'] = 18, ['S'] = 19, ['T'] = 20, ['U'] = 21, ['V'] = 22, ['W'] = 23, ['X'] = 24,
	['Y'] = 25, ['Z'] = 26,
	['a'] = 27, ['b'] = 28, ['c'] = 29, ['d'] = 30, ['e'] = 31, ['f'] = 32, ['g'] = 33, ['h'] = 34,
	['i'] = 35, ['j'] = 36, ['k'] = 37, ['l'] = 38, ['m'] = 39, ['n'] = 40, ['o'] = 41, ['p'] = 42,
	['q'] = 43, ['r'] = 44, ['s'] = 45, ['t'] = 46, ['u'] = 47, ['v'] = 48, ['w'] = 49, ['x'] = 50,
	['y'] = 51, ['z'] = 52,
	['0'] = 53, ['1'] = 54, ['2'] = 55, ['3'] = 56, ['4'] = 57, ['5'] = 58, ['6'] = 59, ['7'] = 60,
	['8'] = 61, ['9'] = 62,
	['+'] = 63, ['/'] = 64,
};

static int b64_index(char c) {
	uint8_t mapped = bazic_b64_decode_table[(unsigned char)c];
	return mapped == 0 ? -1 : (int)mapped - 1;
}

Result_string_Error __std_base64_decode(char *s) {
	if (!s) {
		return ok_string("");
	}
	size_t len = strlen(s);
	if (len == 0) {
		return ok_string("");
	}
	if (len % 4 != 0) {
		return err_string("base64: invalid length");
	}
	size_t pad = 0;
	if (len >= 2) {
		if (s[len - 1] == '=') pad++;
		if (s[len - 2] == '=') pad++;
	}
	size_t outLen = (len / 4) * 3 - pad;
	unsigned char *out = (unsigned char *)malloc(outLen + 1);
	if (!out) {
		return err_string("base64: out of memory");
	}
	size_t i = 0, o = 0;
	size_t quads = len / 4;
	for (size_t q = 0; q + 1 < quads; q++) {
		int v0 = b64_index(s[i++]);
		int v1 = b64_index(s[i++]);
		int v2 = b64_index(s[i++]);
		int v3 = b64_index(s[i++]);
		if (v0 < 0 || v1 < 0 || v2 < 0 || v3 < 0) {
			free(out);
			return err_string("base64: invalid character");
		}
		uint32_t triple = (uint32_t)(v0 << 18) | (uint32_t)(v1 << 12) | (uint32_t)(v2 << 6) | (uint32_t)v3;
		out[o++] = (triple >> 16) & 0xFF;
		out[o++] = (triple >> 8) & 0xFF;
		out[o++] = triple & 0xFF;
	}
	if (quads > 0) {
		int v0 = b64_index(s[i++]);
		int v1 = b64_index(s[i++]);
		int v2 = s[i] == '=' ? -1 : b64_index(s[i]);
		i++;
		int v3 = s[i] == '=' ? -1 : b64_index(s[i]);
		i++;
		if (v0 < 0 || v1 < 0 || v2 < -1 || v3 < -1) {
			free(out);
			return err_string("base64: invalid character");
		}
		uint32_t triple = (uint32_t)(v0 << 18) | (uint32_t)(v1 << 12) | (uint32_t)((v2 < 0 ? 0 : v2) << 6) | (uint32_t)(v3 < 0 ? 0 : v3);
		if (o < outLen) out[o++] = (triple >> 16) & 0xFF;
		if (o < outLen && v2 >= 0) out[o++] = (triple >> 8) & 0xFF;
		if (o < outLen && v3 >= 0) out[o++] = triple & 0xFF;
	}
	out[outLen] = '\0';
	return ok_string_owned((char *)out);
}

static char bazic_path_sep(void) {
#ifdef _WIN32
	return '\\';
#else
	return '/';
#endif
}

char *__std_path_basename(char *path) {
	if (!path) {
		return bazic_arc_strdup("");
	}
	size_t len = strlen(path);
	if (len == 0) {
		return bazic_arc_strdup("");
	}
	char sep = bazic_path_sep();
	while (len > 0 && (path[len - 1] == sep || path[len - 1] == '/' || path[len - 1] == '\\')) {
		len--;
	}
	if (len == 0) {
		return bazic_arc_strdup("");
	}
	size_t i = len;
	while (i > 0) {
		char c = path[i - 1];
		if (c == sep || c == '/' || c == '\\') {
			break;
		}
		i--;
	}
	return bazic_arc_strdup(path + i);
}

char *__std_path_dirname(char *path) {
	if (!path) {
		return bazic_arc_strdup(".");
	}
	size_t len = strlen(path);
	if (len == 0) {
		return bazic_arc_strdup(".");
	}
	char sep = bazic_path_sep();
	while (len > 0 && (path[len - 1] == sep || path[len - 1] == '/' || path[len - 1] == '\\')) {
		len--;
	}
	if (len == 0) {
		return bazic_arc_strdup(".");
	}
	size_t i = len;
	while (i > 0) {
		char c = path[i - 1];
		if (c == sep || c == '/' || c == '\\') {
			break;
		}
		i--;
	}
	if (i == 0) {
		return bazic_arc_strdup(".");
	}
	size_t outLen = i - 1;
	while (outLen > 0) {
		char c = path[outLen];
		if (c != sep && c != '/' && c != '\\') {
			break;
		}
		outLen--;
	}
	if (outLen == 0) {
		outLen = 1;
	}
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)(outLen + 1), BAZIC_ARC_STRING);
	memcpy(out, path, outLen);
	out[outLen] = '\0';
	return out;
}

char *__std_path_join(char *a, char *b) {
	if (!a || a[0] == '\0') {
		return bazic_arc_strdup(b ? b : "");
	}
	if (!b || b[0] == '\0') {
		return bazic_arc_strdup(a);
	}
	char sep = bazic_path_sep();
	size_t alen = strlen(a);
	size_t blen = strlen(b);
	bool aHasSep = a[alen - 1] == '/' || a[alen - 1] == '\\';
	bool bHasSep = b[0] == '/' || b[0] == '\\';
	size_t extra = (aHasSep || bHasSep) ? 0 : 1;
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)(alen + blen + extra + 1), BAZIC_ARC_STRING);
	memcpy(out, a, alen);
	size_t off = alen;
	if (extra == 1) {
		out[off++] = sep;
	}
	memcpy(out + off, b, blen);
	out[off + blen] = '\0';
	return out;
}

Result_bool_Error __std_open_url(char *url) {
	if (!url) {
		return err_bool("open_url: null url");
	}
#ifdef _WIN32
	char cmd[1024];
	snprintf(cmd, sizeof(cmd), "cmd /c start \"\" \"%s\"", url);
	int rc = system(cmd);
	if (rc != 0) {
		return err_bool("open_url: failed");
	}
	return ok_bool(true);
#else
#if defined(__APPLE__)
	const char *opener = "open";
#else
	const char *opener = "xdg-open";
#endif
	pid_t pid = fork();
	if (pid < 0) {
		return err_bool("open_url: fork failed");
	}
	if (pid == 0) {
		execlp(opener, opener, url, (char *)NULL);
		_exit(127);
	}
	int status = 0;
	if (waitpid(pid, &status, 0) < 0) {
		return err_bool("open_url: wait failed");
	}
	if (WIFEXITED(status) && WEXITSTATUS(status) == 0) {
		return ok_bool(true);
	}
	return err_bool("open_url: failed");
#endif
}

/* Native hash map runtime for Map[K, V] */
#define BAZIC_MAP_KEY_STRING 1
#define BAZIC_MAP_KEY_INT    2
#define BAZIC_MAP_KEY_FLOAT  3

typedef struct {
	void *data;
	int64_t len;
	int64_t cap;
	void *owner;
} BazicMapKeysArray;

typedef struct BazicMapStrChunk {
	struct BazicMapStrChunk *next;
	size_t used;
	size_t cap;
	char data[];
} BazicMapStrChunk;

typedef struct {
	int64_t key_kind;
	int64_t val_size;
	int32_t val_elem_kind;
	int64_t len;
	int64_t used;
	int64_t cap;
	uint8_t *states; /* 0 = empty, 1 = occupied, 2 = tombstone */
	uint64_t *hashes;
	uint64_t *keys;
	uint32_t *key_lens;
	uint8_t *vals;
	BazicMapStrChunk *key_chunks;
	int64_t last_idx;
} BazicMap;

static char *bazic_map_arena_dup(BazicMap *m, const char *s, size_t slen) {
	size_t need = slen + 1;
	BazicMapStrChunk *c = m->key_chunks;
	if (!c || c->used + need > c->cap) {
		size_t cap = 65536;
		if (need > cap) {
			cap = need + 1024;
		}
		BazicMapStrChunk *nc = (BazicMapStrChunk *)malloc(sizeof(BazicMapStrChunk) + cap);
		if (!nc) {
			fprintf(stderr, "bazic runtime error: map arena out of memory\n");
			exit(1);
		}
		nc->next = c;
		nc->used = 0;
		nc->cap = cap;
		m->key_chunks = nc;
		c = nc;
	}
	char *dst = c->data + c->used;
	c->used += need;
	if (slen > 0) {
		memcpy(dst, s, slen);
	}
	dst[slen] = '\0';
	return dst;
}

static uint64_t bazic_splitmix64(uint64_t x) {
	x += 0x9e3779b97f4a7c15ULL;
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9ULL;
	x = (x ^ (x >> 27)) * 0x94d049bb133111ebULL;
	return x ^ (x >> 31);
}

static uint64_t bazic_str_hash_len(const char *cs, size_t *out_len) {
	const char *s = cs ? cs : "";
	size_t n = strlen(s);
	if (out_len) {
		*out_len = n;
	}
	uint64_t h = 0x9e3779b97f4a7c15ULL ^ (uint64_t)n;
	const uint8_t *p = (const uint8_t *)s;
	size_t rem = n;
	while (rem >= 8) {
		uint64_t w;
		memcpy(&w, p, 8);
		h ^= w;
		h *= 0xbf58476d1ce4e5b9ULL;
		h ^= h >> 31;
		p += 8;
		rem -= 8;
	}
	if (rem > 0) {
		uint64_t tail = 0;
		memcpy(&tail, p, rem);
		h ^= tail;
		h *= 0x94d049bb133111ebULL;
		h ^= h >> 29;
	}
	return h;
}

static uint64_t bazic_map_hash_key(int64_t key_kind, uint64_t key_bits) {
	if (key_kind == BAZIC_MAP_KEY_STRING) {
		return bazic_str_hash_len((const char *)(uintptr_t)key_bits, NULL);
	}
	if (key_kind == BAZIC_MAP_KEY_FLOAT) {
		double d = 0.0;
		memcpy(&d, &key_bits, sizeof(double));
		if (d == 0.0) {
			key_bits = 0;
		}
		return bazic_splitmix64(key_bits);
	}
	return bazic_splitmix64(key_bits);
}

static bool bazic_map_keys_equal(int64_t key_kind, uint64_t a, uint64_t b) {
	if (key_kind == BAZIC_MAP_KEY_STRING) {
		const char *sa = (const char *)(uintptr_t)a;
		const char *sb = (const char *)(uintptr_t)b;
		if (!sa) sa = "";
		if (!sb) sb = "";
		return strcmp(sa, sb) == 0;
	}
	if (key_kind == BAZIC_MAP_KEY_FLOAT) {
		double da = 0.0, db = 0.0;
		memcpy(&da, &a, sizeof(double));
		memcpy(&db, &b, sizeof(double));
		return da == db;
	}
	return a == b;
}

static void bazic_map_rehash(BazicMap *m, int64_t new_cap) {
	if (new_cap < 16) {
		new_cap = 16;
	}
	size_t val_sz = (size_t)(m->val_size > 0 ? m->val_size : 1);
	uint8_t *new_states = (uint8_t *)calloc((size_t)new_cap, sizeof(uint8_t));
	uint64_t *new_hashes = (uint64_t *)malloc((size_t)new_cap * sizeof(uint64_t));
	uint64_t *new_keys = (uint64_t *)malloc((size_t)new_cap * sizeof(uint64_t));
	uint32_t *new_key_lens = (uint32_t *)malloc((size_t)new_cap * sizeof(uint32_t));
	uint8_t *new_vals = (uint8_t *)malloc((size_t)new_cap * val_sz);
	if (!new_states || !new_hashes || !new_keys || !new_key_lens || !new_vals) {
		fprintf(stderr, "bazic runtime error: map out of memory\n");
		exit(1);
	}
	uint64_t mask = (uint64_t)(new_cap - 1);
	for (int64_t i = 0; i < m->cap; i++) {
		if (m->states[i] != 1) {
			continue;
		}
		uint64_t h = m->hashes[i];
		uint64_t idx = h & mask;
		while (new_states[idx] == 1) {
			idx = (idx + 1) & mask;
		}
		new_states[idx] = 1;
		new_hashes[idx] = h;
		new_keys[idx] = m->keys[i];
		new_key_lens[idx] = m->key_lens[i];
		memcpy(new_vals + idx * val_sz, m->vals + (size_t)i * val_sz, val_sz);
	}
	free(m->states);
	free(m->hashes);
	free(m->keys);
	free(m->key_lens);
	free(m->vals);
	m->states = new_states;
	m->hashes = new_hashes;
	m->keys = new_keys;
	m->key_lens = new_key_lens;
	m->vals = new_vals;
	m->cap = new_cap;
	m->used = m->len;
	m->last_idx = -1;
}

static void bazic_map_drop(void *mp) {
	BazicMap *m = (BazicMap *)mp;
	if (!m) {
		return;
	}
	if (m->states && m->val_elem_kind != BAZIC_ELEM_NONE && m->vals) {
		for (int64_t i = 0; i < m->cap; i++) {
			if (m->states[i] == 1) {
				bazic_elem_release(m->val_elem_kind, m->vals + (size_t)i * (size_t)m->val_size);
			}
		}
	}
	BazicMapStrChunk *c = m->key_chunks;
	while (c) {
		BazicMapStrChunk *next = c->next;
		free(c);
		c = next;
	}
	m->key_chunks = NULL;
	free(m->states);
	free(m->hashes);
	free(m->keys);
	free(m->key_lens);
	free(m->vals);
	m->states = NULL;
	m->hashes = NULL;
	m->keys = NULL;
	m->key_lens = NULL;
	m->vals = NULL;
	m->cap = 0;
	m->len = 0;
}

void *__bazic_map_new_managed(int64_t key_kind, int64_t val_size, int32_t val_elem_kind) {
	BazicMap *m = (BazicMap *)__bazic_rc_alloc((int64_t)sizeof(BazicMap), BAZIC_ARC_MAP, bazic_map_drop);
	m->key_kind = key_kind;
	m->val_size = val_size > 0 ? val_size : 1;
	m->val_elem_kind = val_elem_kind;
	m->last_idx = -1;
	return (void *)m;
}

void *__bazic_map_new(int64_t key_kind, int64_t val_size) {
	return __bazic_map_new_managed(key_kind, val_size, BAZIC_ELEM_NONE);
}

int64_t __bazic_map_len(void *mp) {
	BazicMap *m = (BazicMap *)mp;
	if (!m) {
		return 0;
	}
	return m->len;
}

int8_t __bazic_map_has(void *mp, uint64_t key_bits) {
	BazicMap *m = (BazicMap *)mp;
	if (!m || m->cap == 0 || m->len == 0) {
		return 0;
	}
	uint64_t mask = (uint64_t)(m->cap - 1);
	if (m->key_kind == BAZIC_MAP_KEY_STRING) {
		const char *ks = (const char *)(uintptr_t)key_bits;
		if (!ks) ks = "";
		size_t klen = 0;
		uint64_t h = bazic_str_hash_len(ks, &klen);
		uint64_t idx = h & mask;
		for (int64_t step = 0; step < m->cap; step++) {
			uint8_t st = m->states[idx];
			if (st == 0) return 0;
			if (st == 1 && m->hashes[idx] == h && m->key_lens[idx] == (uint32_t)klen &&
				memcmp((const void *)(uintptr_t)m->keys[idx], ks, klen) == 0) {
				m->last_idx = (int64_t)idx;
				return 1;
			}
			idx = (idx + 1) & mask;
		}
		return 0;
	}
	uint64_t h = bazic_map_hash_key(m->key_kind, key_bits);
	uint64_t idx = h & mask;
	for (int64_t step = 0; step < m->cap; step++) {
		uint8_t st = m->states[idx];
		if (st == 0) {
			return 0;
		}
		if (st == 1 && m->hashes[idx] == h && bazic_map_keys_equal(m->key_kind, m->keys[idx], key_bits)) {
			m->last_idx = (int64_t)idx;
			return 1;
		}
		idx = (idx + 1) & mask;
	}
	return 0;
}

int8_t __bazic_map_get(void *mp, uint64_t key_bits, void *out_val) {
	BazicMap *m = (BazicMap *)mp;
	if (!m || m->cap == 0 || m->len == 0) {
		return 0;
	}
	if (m->last_idx >= 0 && m->last_idx < m->cap && m->states[m->last_idx] == 1 &&
		bazic_map_keys_equal(m->key_kind, m->keys[m->last_idx], key_bits)) {
		memcpy(out_val, m->vals + (size_t)m->last_idx * (size_t)m->val_size, (size_t)m->val_size);
		return 1;
	}
	uint64_t mask = (uint64_t)(m->cap - 1);
	if (m->key_kind == BAZIC_MAP_KEY_STRING) {
		const char *ks = (const char *)(uintptr_t)key_bits;
		if (!ks) ks = "";
		size_t klen = 0;
		uint64_t h = bazic_str_hash_len(ks, &klen);
		uint64_t idx = h & mask;
		for (int64_t step = 0; step < m->cap; step++) {
			uint8_t st = m->states[idx];
			if (st == 0) return 0;
			if (st == 1 && m->hashes[idx] == h && m->key_lens[idx] == (uint32_t)klen &&
				memcmp((const void *)(uintptr_t)m->keys[idx], ks, klen) == 0) {
				m->last_idx = (int64_t)idx;
				memcpy(out_val, m->vals + (size_t)idx * (size_t)m->val_size, (size_t)m->val_size);
				return 1;
			}
			idx = (idx + 1) & mask;
		}
		return 0;
	}
	uint64_t h = bazic_map_hash_key(m->key_kind, key_bits);
	uint64_t idx = h & mask;
	for (int64_t step = 0; step < m->cap; step++) {
		uint8_t st = m->states[idx];
		if (st == 0) {
			return 0;
		}
		if (st == 1 && m->hashes[idx] == h && bazic_map_keys_equal(m->key_kind, m->keys[idx], key_bits)) {
			m->last_idx = (int64_t)idx;
			memcpy(out_val, m->vals + (size_t)idx * (size_t)m->val_size, (size_t)m->val_size);
			return 1;
		}
		idx = (idx + 1) & mask;
	}
	return 0;
}

void __bazic_map_set(void *mp, uint64_t key_bits, const void *val_ptr) {
	BazicMap *m = (BazicMap *)mp;
	if (!m) {
		fprintf(stderr, "bazic runtime error: assignment to uninitialized map\n");
		exit(1);
	}
	if (m->cap == 0 || (m->used + 1) * 10 >= m->cap * 7) {
		int64_t next_cap = m->cap == 0 ? 16 : (m->len * 2 < m->cap ? m->cap : m->cap * 2);
		bazic_map_rehash(m, next_cap);
	}
	uint64_t mask = (uint64_t)(m->cap - 1);
	size_t key_len = 0;
	const char *ks_str = NULL;
	uint64_t h;
	if (m->key_kind == BAZIC_MAP_KEY_STRING) {
		ks_str = (const char *)(uintptr_t)key_bits;
		if (!ks_str) ks_str = "";
		h = bazic_str_hash_len(ks_str, &key_len);
	} else {
		h = bazic_map_hash_key(m->key_kind, key_bits);
	}
	uint64_t idx = h & mask;
	int64_t first_tomb = -1;
	for (int64_t step = 0; step < m->cap; step++) {
		uint8_t st = m->states[idx];
		if (st == 0) {
			int64_t dst = first_tomb >= 0 ? first_tomb : (int64_t)idx;
			if (first_tomb < 0) {
				m->used++;
			}
			m->states[dst] = 1;
			m->hashes[dst] = h;
			if (m->key_kind == BAZIC_MAP_KEY_STRING) {
				char *dup = bazic_map_arena_dup(m, ks_str, key_len);
				m->keys[dst] = (uint64_t)(uintptr_t)dup;
				m->key_lens[dst] = (uint32_t)key_len;
			} else {
				m->keys[dst] = key_bits;
				m->key_lens[dst] = 0;
			}
			memcpy(m->vals + (size_t)dst * (size_t)m->val_size, val_ptr, (size_t)m->val_size);
			m->len++;
			return;
		}
		if (st == 1 && m->hashes[idx] == h) {
			bool eq = (m->key_kind == BAZIC_MAP_KEY_STRING)
				? (m->key_lens[idx] == (uint32_t)key_len && memcmp((const void *)(uintptr_t)m->keys[idx], ks_str, key_len) == 0)
				: bazic_map_keys_equal(m->key_kind, m->keys[idx], key_bits);
			if (eq) {
				uint8_t *dst_val = m->vals + (size_t)idx * (size_t)m->val_size;
				if (m->val_elem_kind != BAZIC_ELEM_NONE) {
					bazic_elem_release(m->val_elem_kind, dst_val);
				}
				memcpy(dst_val, val_ptr, (size_t)m->val_size);
				return;
			}
		}
		if (st == 2 && first_tomb < 0) {
			first_tomb = (int64_t)idx;
		}
		idx = (idx + 1) & mask;
	}
}

void __bazic_map_delete(void *mp, uint64_t key_bits) {
	BazicMap *m = (BazicMap *)mp;
	if (!m || m->cap == 0 || m->len == 0) {
		return;
	}
	uint64_t mask = (uint64_t)(m->cap - 1);
	uint64_t h = bazic_map_hash_key(m->key_kind, key_bits);
	uint64_t idx = h & mask;
	for (int64_t step = 0; step < m->cap; step++) {
		uint8_t st = m->states[idx];
		if (st == 0) {
			return;
		}
		if (st == 1 && m->hashes[idx] == h && bazic_map_keys_equal(m->key_kind, m->keys[idx], key_bits)) {
			if (m->val_elem_kind != BAZIC_ELEM_NONE && m->vals) {
				bazic_elem_release(m->val_elem_kind, m->vals + (size_t)idx * (size_t)m->val_size);
				memset(m->vals + (size_t)idx * (size_t)m->val_size, 0, (size_t)m->val_size);
			}
			m->states[idx] = 2;
			m->hashes[idx] = 0;
			m->keys[idx] = 0;
			m->len--;
			if (m->last_idx == (int64_t)idx) {
				m->last_idx = -1;
			}
			return;
		}
		idx = (idx + 1) & mask;
	}
}

void __bazic_map_keys(void *mp, void *out_arr_ptr, int64_t key_elem_size) {
	BazicMapKeysArray *out = (BazicMapKeysArray *)out_arr_ptr;
	BazicMap *m = (BazicMap *)mp;
	if (!m || m->len == 0) {
		out->data = NULL;
		out->len = 0;
		out->cap = 0;
		out->owner = NULL;
		return;
	}
	size_t elem_sz = (size_t)(key_elem_size > 0 ? key_elem_size : 8);
	int32_t key_ekind = (m->key_kind == BAZIC_MAP_KEY_STRING) ? BAZIC_ELEM_PTR : BAZIC_ELEM_NONE;
	uint8_t *buf = (uint8_t *)__bazic_arr_alloc_managed((int64_t)elem_sz, m->len, key_ekind);
	int64_t pos = 0;
	for (int64_t i = 0; i < m->cap && pos < m->len; i++) {
		if (m->states[i] != 1) {
			continue;
		}
		if (m->key_kind == BAZIC_MAP_KEY_STRING) {
			const char *ks = (const char *)(uintptr_t)m->keys[i];
			char *dup = bazic_arc_strdup(ks ? ks : "");
			memcpy(buf + (size_t)pos * elem_sz, &dup, sizeof(char *));
		} else if (elem_sz == 1) {
			uint8_t b = (uint8_t)(m->keys[i] & 0xFF);
			buf[pos] = b;
		} else {
			uint64_t k = m->keys[i];
			memcpy(buf + (size_t)pos * elem_sz, &k, elem_sz <= sizeof(uint64_t) ? elem_sz : sizeof(uint64_t));
		}
		pos++;
	}
	out->data = buf;
	out->len = pos;
	out->cap = pos;
	out->owner = buf;
}

void __bazic_slice_bounds_check(int64_t start, int64_t end, int64_t len) {
	if (start < 0 || end < start || end > len) {
		fprintf(stderr, "bazic runtime error: slice bounds out of range [%lld:%lld] with length %lld\n",
			(long long)start, (long long)end, (long long)len);
		exit(1);
	}
}

char *__bazic_str_slice(const char *s, int64_t start, int64_t end) {
	if (!s) {
		s = "";
	}
	int64_t len = (int64_t)strlen(s);
	if (end < 0) {
		end = len;
	}
	__bazic_slice_bounds_check(start, end, len);
	int64_t n = end - start;
	char *out = (char *)__bazic_rc_alloc_raw(n + 1, BAZIC_ARC_STRING);
	if (n > 0) {
		memcpy(out, s + start, (size_t)n);
	}
	out[n] = '\0';
	return out;
}


/* =========================================================================
 * Phase 4 Standard Library Native Runtime:
 *   1. Concurrency (Mutex, Thread-safe Channel, OS Threads)
 *   2. Raw TCP & UDP Networking
 *   3. Subprocess Execution
 *   4. Linear-Time Thompson NFA Regular Expressions
 *   5. RFC 1952 / RFC 1951 GZIP Compress & Decompress
 * ========================================================================= */

/* ---- 1. Concurrency (Mutex, Channel, Thread) ---- */

#ifdef _WIN32
typedef CRITICAL_SECTION bazic_os_mutex_t;
typedef CONDITION_VARIABLE bazic_os_cond_t;
typedef HANDLE bazic_os_thread_t;
static void bazic_os_mutex_init(bazic_os_mutex_t *m) { InitializeCriticalSection(m); }
static void bazic_os_mutex_lock(bazic_os_mutex_t *m) { EnterCriticalSection(m); }
static void bazic_os_mutex_unlock(bazic_os_mutex_t *m) { LeaveCriticalSection(m); }
static void bazic_os_mutex_destroy(bazic_os_mutex_t *m) { DeleteCriticalSection(m); }
static void bazic_os_cond_init(bazic_os_cond_t *c) { InitializeConditionVariable(c); }
static void bazic_os_cond_wait(bazic_os_cond_t *c, bazic_os_mutex_t *m) { SleepConditionVariableCS(c, m, INFINITE); }
static void bazic_os_cond_signal(bazic_os_cond_t *c) { WakeConditionVariable(c); }
static void bazic_os_cond_broadcast(bazic_os_cond_t *c) { WakeAllConditionVariable(c); }
static void bazic_os_cond_destroy(bazic_os_cond_t *c) { (void)c; }
#else
typedef pthread_mutex_t bazic_os_mutex_t;
typedef pthread_cond_t bazic_os_cond_t;
typedef pthread_t bazic_os_thread_t;
static void bazic_os_mutex_init(bazic_os_mutex_t *m) { pthread_mutex_init(m, NULL); }
static void bazic_os_mutex_lock(bazic_os_mutex_t *m) { pthread_mutex_lock(m); }
static void bazic_os_mutex_unlock(bazic_os_mutex_t *m) { pthread_mutex_unlock(m); }
static void bazic_os_mutex_destroy(bazic_os_mutex_t *m) { pthread_mutex_destroy(m); }
static void bazic_os_cond_init(bazic_os_cond_t *c) { pthread_cond_init(c, NULL); }
static void bazic_os_cond_wait(bazic_os_cond_t *c, bazic_os_mutex_t *m) { pthread_cond_wait(c, m); }
static void bazic_os_cond_signal(bazic_os_cond_t *c) { pthread_cond_signal(c); }
static void bazic_os_cond_broadcast(bazic_os_cond_t *c) { pthread_cond_broadcast(c); }
static void bazic_os_cond_destroy(bazic_os_cond_t *c) { pthread_cond_destroy(c); }
#endif

static volatile long bazic_sync_inited = 0;
static bazic_os_mutex_t bazic_sync_table_mu;

static void bazic_sync_ensure_init(void) {
#ifdef _WIN32
	if (InterlockedCompareExchange(&bazic_sync_inited, 1, 0) == 0) {
		bazic_os_mutex_init(&bazic_sync_table_mu);
		InterlockedExchange(&bazic_sync_inited, 2);
	} else {
		while (bazic_sync_inited != 2) { Sleep(0); }
	}
#else
	if (__sync_bool_compare_and_swap(&bazic_sync_inited, 0, 1)) {
		bazic_os_mutex_init(&bazic_sync_table_mu);
		__sync_lock_test_and_set(&bazic_sync_inited, 2);
	} else {
		while (__sync_fetch_and_add(&bazic_sync_inited, 0) != 2) {}
	}
#endif
}

typedef struct {
	int64_t id;
	bazic_os_mutex_t mu;
	bool active;
} BazicMutexSlot;

static BazicMutexSlot **bazic_mutex_slots = NULL;
static size_t bazic_mutex_cap = 0;
static int64_t bazic_sync_next_id = 0;

int64_t __std_mutex_new(void) {
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	int64_t id = ++bazic_sync_next_id;
	size_t idx = (size_t)id;
	if (idx >= bazic_mutex_cap) {
		size_t new_cap = bazic_mutex_cap == 0 ? 64 : bazic_mutex_cap * 2;
		while (new_cap <= idx) new_cap *= 2;
		bazic_mutex_slots = (BazicMutexSlot **)realloc(bazic_mutex_slots, new_cap * sizeof(BazicMutexSlot *));
		memset(bazic_mutex_slots + bazic_mutex_cap, 0, (new_cap - bazic_mutex_cap) * sizeof(BazicMutexSlot *));
		bazic_mutex_cap = new_cap;
	}
	BazicMutexSlot *slot = (BazicMutexSlot *)calloc(1, sizeof(BazicMutexSlot));
	slot->id = id;
	slot->active = true;
	bazic_os_mutex_init(&slot->mu);
	bazic_mutex_slots[idx] = slot;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	return id;
}

static BazicMutexSlot *bazic_mutex_get(int64_t id) {
	if (id <= 0) return NULL;
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	BazicMutexSlot *slot = ((size_t)id < bazic_mutex_cap) ? bazic_mutex_slots[id] : NULL;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	return (slot && slot->active) ? slot : NULL;
}

void __std_mutex_lock(int64_t id) {
	BazicMutexSlot *slot = bazic_mutex_get(id);
	if (slot) bazic_os_mutex_lock(&slot->mu);
}

void __std_mutex_unlock(int64_t id) {
	BazicMutexSlot *slot = bazic_mutex_get(id);
	if (slot) bazic_os_mutex_unlock(&slot->mu);
}

void __std_mutex_free(int64_t id) {
	if (id <= 0) return;
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	if ((size_t)id < bazic_mutex_cap && bazic_mutex_slots[id]) {
		BazicMutexSlot *slot = bazic_mutex_slots[id];
		bazic_mutex_slots[id] = NULL;
		bazic_os_mutex_unlock(&bazic_sync_table_mu);
		bazic_os_mutex_destroy(&slot->mu);
		free(slot);
		return;
	}
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
}

/* Thread-safe bounded/unbounded channel */
typedef struct {
	bazic_os_mutex_t mu;
	bazic_os_cond_t not_empty;
	bazic_os_cond_t not_full;
	char **buf;
	size_t cap;
	size_t head;
	size_t tail;
	size_t count;
	bool closed;
	bool unbuffered;
	char *handoff;
	bool has_handoff;
	bool handoff_taken;
	bazic_os_cond_t handoff_done;
} BazicChanSlot;

static BazicChanSlot **bazic_chan_slots = NULL;
static size_t bazic_chan_cap = 0;

int64_t __std_chan_new(int64_t capacity) {
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	int64_t id = ++bazic_sync_next_id;
	size_t idx = (size_t)id;
	if (idx >= bazic_chan_cap) {
		size_t new_cap = bazic_chan_cap == 0 ? 64 : bazic_chan_cap * 2;
		while (new_cap <= idx) new_cap *= 2;
		bazic_chan_slots = (BazicChanSlot **)realloc(bazic_chan_slots, new_cap * sizeof(BazicChanSlot *));
		memset(bazic_chan_slots + bazic_chan_cap, 0, (new_cap - bazic_chan_cap) * sizeof(BazicChanSlot *));
		bazic_chan_cap = new_cap;
	}
	BazicChanSlot *ch = (BazicChanSlot *)calloc(1, sizeof(BazicChanSlot));
	bazic_os_mutex_init(&ch->mu);
	bazic_os_cond_init(&ch->not_empty);
	bazic_os_cond_init(&ch->not_full);
	bazic_os_cond_init(&ch->handoff_done);
	if (capacity <= 0) {
		ch->unbuffered = true;
		ch->cap = 1;
		ch->buf = (char **)calloc(1, sizeof(char *));
	} else {
		ch->cap = (size_t)capacity;
		ch->buf = (char **)calloc(ch->cap, sizeof(char *));
	}
	bazic_chan_slots[idx] = ch;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	return id;
}

static BazicChanSlot *bazic_chan_get(int64_t id) {
	if (id <= 0) return NULL;
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	BazicChanSlot *ch = ((size_t)id < bazic_chan_cap) ? bazic_chan_slots[id] : NULL;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	return ch;
}

bool __std_chan_send(int64_t id, char *msg) {
	BazicChanSlot *ch = bazic_chan_get(id);
	if (!ch) return false;
	char *copy = bazic_strdup(msg ? msg : "");
	bazic_os_mutex_lock(&ch->mu);
	while (ch->count == ch->cap && !ch->closed) {
		bazic_os_cond_wait(&ch->not_full, &ch->mu);
	}
	if (ch->closed) {
		bazic_os_mutex_unlock(&ch->mu);
		free(copy);
		return false;
	}
	ch->buf[ch->tail] = copy;
	ch->tail = (ch->tail + 1) % ch->cap;
	ch->count++;
	bazic_os_cond_signal(&ch->not_empty);
	if (ch->unbuffered) {
		while (ch->count > 0 && !ch->closed) {
			bazic_os_cond_wait(&ch->not_full, &ch->mu);
		}
	}
	bazic_os_mutex_unlock(&ch->mu);
	return true;
}

Result_string_Error __std_chan_recv(int64_t id) {
	BazicChanSlot *ch = bazic_chan_get(id);
	if (!ch) return err_string("invalid channel");
	bazic_os_mutex_lock(&ch->mu);
	while (ch->count == 0 && !ch->closed) {
		bazic_os_cond_wait(&ch->not_empty, &ch->mu);
	}
	if (ch->count == 0 && ch->closed) {
		bazic_os_mutex_unlock(&ch->mu);
		return err_string("channel closed");
	}
	char *item = ch->buf[ch->head];
	ch->buf[ch->head] = NULL;
	ch->head = (ch->head + 1) % ch->cap;
	ch->count--;
	bazic_os_cond_signal(&ch->not_full);
	bazic_os_mutex_unlock(&ch->mu);
	return ok_string_owned(item);
}

void __std_chan_close(int64_t id) {
	BazicChanSlot *ch = bazic_chan_get(id);
	if (!ch) return;
	bazic_os_mutex_lock(&ch->mu);
	ch->closed = true;
	bazic_os_cond_broadcast(&ch->not_empty);
	bazic_os_cond_broadcast(&ch->not_full);
	bazic_os_mutex_unlock(&ch->mu);
}

/* Bounded Multi-Core Work-Stealing Executor (deadlock-free nested async/await) */
typedef struct BazicPoolTask {
	void (*fn)(void *);
	void *env;
	bool done;
	int refcount; /* 2 initially: worker + slot/joiner */
	bazic_os_mutex_t mu;
	bazic_os_cond_t cv;
	struct BazicPoolTask *next;
} BazicPoolTask;

static BazicPoolTask **bazic_thread_slots = NULL;
static size_t bazic_thread_cap = 0;

static bazic_os_mutex_t g_pool_mu;
static bazic_os_cond_t g_pool_cv;
static BazicPoolTask *g_pool_head = NULL;
static BazicPoolTask *g_pool_tail = NULL;
static int g_pool_initialized = 0;
static int g_pool_workers = 0;
static int64_t g_pool_completed = 0;

static void bazic_pool_task_release(BazicPoolTask *t) {
	if (!t) return;
	bazic_os_mutex_lock(&t->mu);
	int rc = --t->refcount;
	bazic_os_mutex_unlock(&t->mu);
	if (rc <= 0) {
		bazic_os_mutex_destroy(&t->mu);
		free(t);
	}
}

static void bazic_pool_exec_task(BazicPoolTask *t) {
	if (!t) return;
	if (t->fn) {
		t->fn(t->env);
	}
	if (t->env) {
		__bazic_rc_release(t->env);
		t->env = NULL;
	}
	bazic_arc_flush_tls();
	__atomic_fetch_add(&g_pool_completed, 1, __ATOMIC_RELAXED);
	bazic_os_mutex_lock(&t->mu);
	t->done = true;
	bazic_os_cond_broadcast(&t->cv);
	bazic_os_mutex_unlock(&t->mu);
	bazic_pool_task_release(t);
}

static bool bazic_pool_try_steal_one(void) {
	bazic_os_mutex_lock(&g_pool_mu);
	BazicPoolTask *t = g_pool_head;
	if (t) {
		g_pool_head = t->next;
		if (!g_pool_head) g_pool_tail = NULL;
		t->next = NULL;
	}
	bazic_os_mutex_unlock(&g_pool_mu);
	if (!t) return false;
	bazic_pool_exec_task(t);
	return true;
}

#ifdef _WIN32
static DWORD WINAPI bazic_pool_worker(LPVOID arg) {
	(void)arg;
	for (;;) {
		bazic_os_mutex_lock(&g_pool_mu);
		while (!g_pool_head) {
			bazic_os_cond_wait(&g_pool_cv, &g_pool_mu);
		}
		BazicPoolTask *t = g_pool_head;
		g_pool_head = t->next;
		if (!g_pool_head) g_pool_tail = NULL;
		t->next = NULL;
		bazic_os_mutex_unlock(&g_pool_mu);
		bazic_pool_exec_task(t);
	}
	return 0;
}
#else
static void *bazic_pool_worker(void *arg) {
	(void)arg;
	for (;;) {
		bazic_os_mutex_lock(&g_pool_mu);
		while (!g_pool_head) {
			bazic_os_cond_wait(&g_pool_cv, &g_pool_mu);
		}
		BazicPoolTask *t = g_pool_head;
		g_pool_head = t->next;
		if (!g_pool_head) g_pool_tail = NULL;
		t->next = NULL;
		bazic_os_mutex_unlock(&g_pool_mu);
		bazic_pool_exec_task(t);
	}
	return NULL;
}
#endif

static void bazic_pool_ensure_init(void) {
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	if (g_pool_initialized) {
		bazic_os_mutex_unlock(&bazic_sync_table_mu);
		return;
	}
	g_pool_initialized = 1;
	bazic_os_mutex_init(&g_pool_mu);
	bazic_os_cond_init(&g_pool_cv);
	int cores = 4;
#ifdef _WIN32
	SYSTEM_INFO si;
	GetSystemInfo(&si);
	if (si.dwNumberOfProcessors > 0) cores = (int)si.dwNumberOfProcessors;
#else
	long sc = sysconf(_SC_NPROCESSORS_ONLN);
	if (sc > 0) cores = (int)sc;
#endif
	int n = cores * 2;
	if (n < 8) n = 8;
	if (n > 64) n = 64;
	g_pool_workers = n;
	for (int i = 0; i < n; i++) {
#ifdef _WIN32
		HANDLE h = CreateThread(NULL, 0, bazic_pool_worker, NULL, 0, NULL);
		if (h) CloseHandle(h);
#else
		pthread_t th;
		if (pthread_create(&th, NULL, bazic_pool_worker, NULL) == 0) {
			pthread_detach(th);
		}
#endif
	}
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
}

int64_t __std_thread_spawn(void (*fn)(void *), void *env) {
	bazic_pool_ensure_init();
	BazicPoolTask *task = (BazicPoolTask *)calloc(1, sizeof(BazicPoolTask));
	if (!task) return 0;
	task->fn = fn;
	task->env = env;
	task->done = false;
	task->refcount = 2; /* worker + join table */
	bazic_os_mutex_init(&task->mu);
	bazic_os_cond_init(&task->cv);
	if (env) {
		__bazic_rc_retain(env);
	}
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	int64_t id = ++bazic_sync_next_id;
	size_t idx = (size_t)id;
	if (idx >= bazic_thread_cap) {
		size_t new_cap = bazic_thread_cap == 0 ? 64 : bazic_thread_cap * 2;
		while (new_cap <= idx) new_cap *= 2;
		bazic_thread_slots = (BazicPoolTask **)realloc(bazic_thread_slots, new_cap * sizeof(BazicPoolTask *));
		memset(bazic_thread_slots + bazic_thread_cap, 0, (new_cap - bazic_thread_cap) * sizeof(BazicPoolTask *));
		bazic_thread_cap = new_cap;
	}
	bazic_thread_slots[idx] = task;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);

	bazic_os_mutex_lock(&g_pool_mu);
	if (g_pool_tail) {
		g_pool_tail->next = task;
		g_pool_tail = task;
	} else {
		g_pool_head = task;
		g_pool_tail = task;
	}
	bazic_os_cond_signal(&g_pool_cv);
	bazic_os_mutex_unlock(&g_pool_mu);
	return id;
}

bool __std_thread_join(int64_t id) {
	if (id <= 0) return false;
	bazic_pool_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	BazicPoolTask *task = ((size_t)id < bazic_thread_cap) ? bazic_thread_slots[id] : NULL;
	if (task) bazic_thread_slots[id] = NULL;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	if (!task) return false;

	for (;;) {
		bazic_os_mutex_lock(&task->mu);
		if (task->done) {
			bazic_os_mutex_unlock(&task->mu);
			break;
		}
		bazic_os_mutex_unlock(&task->mu);
		/* Cooperatively steal queued work while waiting so nested awaits never deadlock */
		if (!bazic_pool_try_steal_one()) {
			bazic_os_mutex_lock(&task->mu);
			if (!task->done) {
				bazic_os_cond_wait(&task->cv, &task->mu);
			}
			bazic_os_mutex_unlock(&task->mu);
		}
	}
	bazic_pool_task_release(task);
	return true;
}

char *__std_executor_stats(void) {
	bazic_pool_ensure_init();
	char buf[96];
	int64_t comp = __atomic_load_n(&g_pool_completed, __ATOMIC_RELAXED);
	snprintf(buf, sizeof(buf), "workers=%d,completed=%lld", g_pool_workers, (long long)comp);
	return bazic_arc_strdup(buf);
}

/* ---- 2. Raw TCP & UDP Networking ---- */
#ifndef BAZIC_RT_CORE_ONLY

#ifdef _WIN32
typedef SOCKET bazic_sock_t;
#define BAZIC_INVALID_SOCK INVALID_SOCKET
static void bazic_sock_close_raw(bazic_sock_t s) { closesocket(s); }
static void bazic_net_ensure_wsa(void) {
	static volatile long wsa_done = 0;
	if (InterlockedCompareExchange(&wsa_done, 1, 0) == 0) {
		WSADATA wsa;
		WSAStartup(MAKEWORD(2, 2), &wsa);
		InterlockedExchange(&wsa_done, 2);
	} else {
		while (wsa_done != 2) { Sleep(0); }
	}
}
#else
typedef int bazic_sock_t;
#define BAZIC_INVALID_SOCK (-1)
static void bazic_sock_close_raw(bazic_sock_t s) { close(s); }
static void bazic_net_ensure_wsa(void) {}
#endif

typedef struct {
	bazic_sock_t sock;
	int kind; /* 1=tcp_listener, 2=tcp_conn, 3=udp */
} BazicNetSlot;

static BazicNetSlot **bazic_net_slots = NULL;
static size_t bazic_net_cap = 0;

static int64_t bazic_net_store(bazic_sock_t s, int kind) {
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	int64_t id = ++bazic_sync_next_id;
	size_t idx = (size_t)id;
	if (idx >= bazic_net_cap) {
		size_t new_cap = bazic_net_cap == 0 ? 64 : bazic_net_cap * 2;
		while (new_cap <= idx) new_cap *= 2;
		bazic_net_slots = (BazicNetSlot **)realloc(bazic_net_slots, new_cap * sizeof(BazicNetSlot *));
		memset(bazic_net_slots + bazic_net_cap, 0, (new_cap - bazic_net_cap) * sizeof(BazicNetSlot *));
		bazic_net_cap = new_cap;
	}
	BazicNetSlot *slot = (BazicNetSlot *)calloc(1, sizeof(BazicNetSlot));
	slot->sock = s;
	slot->kind = kind;
	bazic_net_slots[idx] = slot;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	return id;
}

static bazic_sock_t bazic_net_lookup(int64_t id, int expected_kind) {
	if (id <= 0) return BAZIC_INVALID_SOCK;
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	BazicNetSlot *slot = ((size_t)id < bazic_net_cap) ? bazic_net_slots[id] : NULL;
	bazic_sock_t s = (slot && (expected_kind == 0 || slot->kind == expected_kind)) ? slot->sock : BAZIC_INVALID_SOCK;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	return s;
}

static void bazic_net_close_id(int64_t id) {
	if (id <= 0) return;
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	BazicNetSlot *slot = ((size_t)id < bazic_net_cap) ? bazic_net_slots[id] : NULL;
	if (slot) bazic_net_slots[id] = NULL;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	if (slot) {
		if (slot->sock != BAZIC_INVALID_SOCK) {
			bazic_sock_close_raw(slot->sock);
		}
		free(slot);
	}
}

static bazic_sock_t bazic_net_detach(int64_t id, int expected_kind) {
	if (id <= 0) return BAZIC_INVALID_SOCK;
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	BazicNetSlot *slot = ((size_t)id < bazic_net_cap) ? bazic_net_slots[id] : NULL;
	bazic_sock_t s = BAZIC_INVALID_SOCK;
	if (slot && (expected_kind == 0 || slot->kind == expected_kind)) {
		s = slot->sock;
		bazic_net_slots[id] = NULL;
		free(slot);
	}
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	return s;
}

static bool bazic_parse_host_port(const char *addr, char *host, size_t host_sz, char *port, size_t port_sz) {
	if (!addr || !*addr) return false;
	const char *colon = strrchr(addr, ':');
	if (!colon) return false;
	size_t hlen = (size_t)(colon - addr);
	const char *hstart = addr;
	if (hlen >= 2 && addr[0] == '[' && addr[hlen - 1] == ']') {
		hstart = addr + 1;
		hlen -= 2;
	}
	if (hlen == 0) {
		snprintf(host, host_sz, "0.0.0.0");
	} else {
		if (hlen >= host_sz) hlen = host_sz - 1;
		memcpy(host, hstart, hlen);
		host[hlen] = '\0';
	}
	snprintf(port, port_sz, "%s", colon + 1);
	return port[0] != '\0';
}

static void bazic_format_sockaddr(const struct sockaddr *sa, char *out, size_t out_sz) {
	if (sa->sa_family == AF_INET) {
		const struct sockaddr_in *sin = (const struct sockaddr_in *)sa;
		uint32_t ip = ntohl(sin->sin_addr.s_addr);
		unsigned p = (unsigned)ntohs(sin->sin_port);
		snprintf(out, out_sz, "%u.%u.%u.%u:%u",
			(ip >> 24) & 255, (ip >> 16) & 255, (ip >> 8) & 255, ip & 255, p);
	} else if (sa->sa_family == AF_INET6) {
		const struct sockaddr_in6 *sin6 = (const struct sockaddr_in6 *)sa;
		char ipbuf[INET6_ADDRSTRLEN] = "::";
		inet_ntop(AF_INET6, (void *)&sin6->sin6_addr, ipbuf, sizeof(ipbuf));
		snprintf(out, out_sz, "[%s]:%u", ipbuf, (unsigned)ntohs(sin6->sin6_port));
	} else {
		snprintf(out, out_sz, "0.0.0.0:0");
	}
}

Result_int_Error __std_tcp_listen(char *addr) {
	bazic_net_ensure_wsa();
	char host[256], port[32];
	if (!bazic_parse_host_port(addr, host, sizeof(host), port, sizeof(port))) {
		return err_int("tcp_listen: invalid address");
	}
	struct addrinfo hints, *res = NULL;
	memset(&hints, 0, sizeof(hints));
	hints.ai_family = AF_UNSPEC;
	hints.ai_socktype = SOCK_STREAM;
	hints.ai_flags = AI_PASSIVE;
	if (getaddrinfo(host, port, &hints, &res) != 0 || !res) {
		return err_int("tcp_listen: failed to resolve address");
	}
	bazic_sock_t s = BAZIC_INVALID_SOCK;
	for (struct addrinfo *p = res; p; p = p->ai_next) {
		s = socket(p->ai_family, p->ai_socktype, p->ai_protocol);
		if (s == BAZIC_INVALID_SOCK) continue;
		int yes = 1;
		setsockopt(s, SOL_SOCKET, SO_REUSEADDR, (const char *)&yes, sizeof(yes));
		if (bind(s, p->ai_addr, (int)p->ai_addrlen) == 0 && listen(s, 128) == 0) {
			break;
		}
		bazic_sock_close_raw(s);
		s = BAZIC_INVALID_SOCK;
	}
	freeaddrinfo(res);
	if (s == BAZIC_INVALID_SOCK) {
		return err_int("tcp_listen: bind/listen failed");
	}
	return ok_int(bazic_net_store(s, 1));
}

Result_string_Error __std_tcp_local_addr(int64_t id) {
	bazic_sock_t s = bazic_net_lookup(id, 1);
	if (s == BAZIC_INVALID_SOCK) return err_string("invalid listener");
	struct sockaddr_storage ss;
	socklen_t slen = (socklen_t)sizeof(ss);
	if (getsockname(s, (struct sockaddr *)&ss, &slen) != 0) {
		return err_string("getsockname failed");
	}
	char buf[128];
	bazic_format_sockaddr((struct sockaddr *)&ss, buf, sizeof(buf));
	return ok_string(buf);
}

Result_int_Error __std_tcp_accept(int64_t id) {
	bazic_sock_t s = bazic_net_lookup(id, 1);
	if (s == BAZIC_INVALID_SOCK) return err_int("invalid listener");
	struct sockaddr_storage ss;
	socklen_t slen = (socklen_t)sizeof(ss);
	bazic_sock_t c = accept(s, (struct sockaddr *)&ss, &slen);
	if (c == BAZIC_INVALID_SOCK) return err_int("accept failed");
	return ok_int(bazic_net_store(c, 2));
}

Result_int_Error __std_tcp_connect(char *addr) {
	bazic_net_ensure_wsa();
	char host[256], port[32];
	if (!bazic_parse_host_port(addr, host, sizeof(host), port, sizeof(port))) {
		return err_int("tcp_connect: invalid address");
	}
	struct addrinfo hints, *res = NULL;
	memset(&hints, 0, sizeof(hints));
	hints.ai_family = AF_UNSPEC;
	hints.ai_socktype = SOCK_STREAM;
	if (getaddrinfo(host, port, &hints, &res) != 0 || !res) {
		return err_int("tcp_connect: resolve failed");
	}
	bazic_sock_t s = BAZIC_INVALID_SOCK;
	for (struct addrinfo *p = res; p; p = p->ai_next) {
		s = socket(p->ai_family, p->ai_socktype, p->ai_protocol);
		if (s == BAZIC_INVALID_SOCK) continue;
		if (connect(s, p->ai_addr, (int)p->ai_addrlen) == 0) {
			break;
		}
		bazic_sock_close_raw(s);
		s = BAZIC_INVALID_SOCK;
	}
	freeaddrinfo(res);
	if (s == BAZIC_INVALID_SOCK) {
		return err_int("tcp_connect: connect failed");
	}
	return ok_int(bazic_net_store(s, 2));
}

Result_int_Error __std_tcp_write(int64_t id, char *data) {
	bazic_sock_t s = bazic_net_lookup(id, 2);
	if (s == BAZIC_INVALID_SOCK) return err_int("invalid connection");
	const char *p = data ? data : "";
	size_t total = strlen(p);
	size_t sent = 0;
	while (sent < total) {
		int n = (int)send(s, p + sent, (int)(total - sent), 0);
		if (n <= 0) return err_int("tcp_write failed");
		sent += (size_t)n;
	}
	return ok_int((int64_t)sent);
}

Result_string_Error __std_tcp_read(int64_t id, int64_t max_bytes) {
	bazic_sock_t s = bazic_net_lookup(id, 2);
	if (s == BAZIC_INVALID_SOCK) return err_string("invalid connection");
	if (max_bytes <= 0) max_bytes = 4096;
	char *buf = (char *)__bazic_rc_alloc_raw(max_bytes + 1, BAZIC_ARC_STRING);
	int n = (int)recv(s, buf, (int)max_bytes, 0);
	if (n < 0) {
		__bazic_rc_release(buf);
		return err_string("tcp_read failed");
	}
	buf[n] = '\0';
	Result_string_Error r;
	r.is_ok = true;
	r.value = buf;
	r.err = bazic_error("");
	return r;
}

Result_string_Error __std_tcp_read_b64(int64_t id, int64_t max_bytes) {
	bazic_sock_t s = bazic_net_lookup(id, 2);
	if (s == BAZIC_INVALID_SOCK) return err_string("invalid connection");
	if (max_bytes <= 0) max_bytes = 4096;
	uint8_t *buf = (uint8_t *)malloc((size_t)max_bytes);
	if (!buf) return err_string("tcp_read_b64: out of memory");
	int n = (int)recv(s, (char *)buf, (int)max_bytes, 0);
	if (n < 0) {
		free(buf);
		return err_string("tcp_read_b64 failed");
	}
	char *b64 = bazic_base64_encode_bytes_table(buf, (size_t)n, bazic_b64_table, false);
	free(buf);
	return ok_string_owned(b64);
}

int64_t __std_tcp_poll_readable(int64_t id, int64_t timeout_ms) {
	bazic_sock_t s = bazic_net_lookup(id, 2);
	if (s == BAZIC_INVALID_SOCK) return -1;
	if (timeout_ms < 0) timeout_ms = 0;
#ifdef _WIN32
	WSAPOLLFD pfd;
	pfd.fd = s;
	pfd.events = POLLRDNORM;
	pfd.revents = 0;
	int rc = WSAPoll(&pfd, 1, (INT)timeout_ms);
	if (rc < 0) return -1;
	if (rc == 0) return 0;
	if (pfd.revents & (POLLERR | POLLNVAL)) return -1;
	if (pfd.revents & (POLLRDNORM | POLLHUP)) return 1;
	return 0;
#else
	struct pollfd pfd;
	pfd.fd = s;
	pfd.events = POLLIN;
	pfd.revents = 0;
	int rc = poll(&pfd, 1, (int)timeout_ms);
	if (rc < 0) return -1;
	if (rc == 0) return 0;
	if (pfd.revents & (POLLERR | POLLNVAL)) return -1;
	if (pfd.revents & (POLLIN | POLLHUP)) return 1;
	return 0;
#endif
}

void __std_tcp_close(int64_t id) {
	bazic_net_close_id(id);
}

Result_int_Error __std_udp_bind(char *addr) {
	bazic_net_ensure_wsa();
	char host[256], port[32];
	if (!bazic_parse_host_port(addr, host, sizeof(host), port, sizeof(port))) {
		return err_int("udp_bind: invalid address");
	}
	struct addrinfo hints, *res = NULL;
	memset(&hints, 0, sizeof(hints));
	hints.ai_family = AF_UNSPEC;
	hints.ai_socktype = SOCK_DGRAM;
	hints.ai_flags = AI_PASSIVE;
	if (getaddrinfo(host, port, &hints, &res) != 0 || !res) {
		return err_int("udp_bind: resolve failed");
	}
	bazic_sock_t s = BAZIC_INVALID_SOCK;
	for (struct addrinfo *p = res; p; p = p->ai_next) {
		s = socket(p->ai_family, p->ai_socktype, p->ai_protocol);
		if (s == BAZIC_INVALID_SOCK) continue;
		if (bind(s, p->ai_addr, (int)p->ai_addrlen) == 0) {
			break;
		}
		bazic_sock_close_raw(s);
		s = BAZIC_INVALID_SOCK;
	}
	freeaddrinfo(res);
	if (s == BAZIC_INVALID_SOCK) return err_int("udp_bind: bind failed");
	return ok_int(bazic_net_store(s, 3));
}

Result_string_Error __std_udp_local_addr(int64_t id) {
	bazic_sock_t s = bazic_net_lookup(id, 3);
	if (s == BAZIC_INVALID_SOCK) return err_string("invalid udp socket");
	struct sockaddr_storage ss;
	socklen_t slen = (socklen_t)sizeof(ss);
	if (getsockname(s, (struct sockaddr *)&ss, &slen) != 0) {
		return err_string("getsockname failed");
	}
	char buf[128];
	bazic_format_sockaddr((struct sockaddr *)&ss, buf, sizeof(buf));
	return ok_string(buf);
}

Result_int_Error __std_udp_send_to(int64_t id, char *addr, char *data) {
	bazic_sock_t s = bazic_net_lookup(id, 3);
	if (s == BAZIC_INVALID_SOCK) return err_int("invalid udp socket");
	char host[256], port[32];
	if (!bazic_parse_host_port(addr, host, sizeof(host), port, sizeof(port))) {
		return err_int("udp_send_to: invalid address");
	}
	struct addrinfo hints, *res = NULL;
	memset(&hints, 0, sizeof(hints));
	hints.ai_family = AF_UNSPEC;
	hints.ai_socktype = SOCK_DGRAM;
	if (getaddrinfo(host, port, &hints, &res) != 0 || !res) {
		return err_int("udp_send_to: resolve failed");
	}
	const char *p = data ? data : "";
	int n = (int)sendto(s, p, (int)strlen(p), 0, res->ai_addr, (int)res->ai_addrlen);
	freeaddrinfo(res);
	if (n < 0) return err_int("udp_send_to failed");
	return ok_int((int64_t)n);
}

Result_string_Error __std_udp_recv_from(int64_t id, int64_t max_bytes) {
	bazic_sock_t s = bazic_net_lookup(id, 3);
	if (s == BAZIC_INVALID_SOCK) return err_string("invalid udp socket");
	if (max_bytes <= 0) max_bytes = 4096;
	char *buf = (char *)malloc((size_t)max_bytes + 1);
	if (!buf) return err_string("oom");
	struct sockaddr_storage ss;
	socklen_t slen = (socklen_t)sizeof(ss);
	int n = (int)recvfrom(s, buf, (int)max_bytes, 0, (struct sockaddr *)&ss, &slen);
	if (n < 0) {
		free(buf);
		return err_string("udp_recv_from failed");
	}
	buf[n] = '\0';
	char remote[128];
	bazic_format_sockaddr((struct sockaddr *)&ss, remote, sizeof(remote));
	size_t rlen = strlen(remote);
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)(rlen + 1 + (size_t)n + 1), BAZIC_ARC_STRING);
	memcpy(out, remote, rlen);
	out[rlen] = '\n';
	if (n > 0) memcpy(out + rlen + 1, buf, (size_t)n);
	out[rlen + 1 + (size_t)n] = '\0';
	free(buf);
	Result_string_Error r;
	r.is_ok = true;
	r.value = out;
	r.err = bazic_error("");
	return r;
}

void __std_udp_close(int64_t id) {
	bazic_net_close_id(id);
}

/* ---- 3. Subprocess Execution ---- */

#ifdef _WIN32
typedef struct {
	HANDLE hRead;
	char *buf;
	size_t len;
	size_t cap;
} BazicPipeReader;

static DWORD WINAPI bazic_win_pipe_reader_thread(LPVOID arg) {
	BazicPipeReader *r = (BazicPipeReader *)arg;
	char chunk[4096];
	DWORD n = 0;
	while (ReadFile(r->hRead, chunk, sizeof(chunk), &n, NULL) && n > 0) {
		if (r->len + n + 1 > r->cap) {
			size_t ncap = r->cap == 0 ? 4096 : r->cap * 2;
			while (ncap < r->len + n + 1) ncap *= 2;
			r->buf = (char *)realloc(r->buf, ncap);
			r->cap = ncap;
		}
		memcpy(r->buf + r->len, chunk, n);
		r->len += n;
	}
	if (!r->buf) {
		r->buf = bazic_strdup("");
		r->cap = 1;
	} else {
		r->buf[r->len] = '\0';
	}
	return 0;
}

static void bazic_win_append_arg(char **dst, size_t *cap, size_t *len, const char *arg) {
	bool need_quote = (*arg == '\0');
	for (const char *p = arg; *p; p++) {
		if (*p == ' ' || *p == '\t' || *p == '"') { need_quote = true; break; }
	}
	if (*len > 0) append_str(dst, cap, len, " ");
	if (!need_quote) {
		append_str(dst, cap, len, arg);
		return;
	}
	append_str(dst, cap, len, "\"");
	size_t bs = 0;
	for (const char *p = arg; *p; p++) {
		if (*p == '\\') {
			bs++;
		} else if (*p == '"') {
			for (size_t i = 0; i < bs * 2 + 1; i++) append_str(dst, cap, len, "\\");
			append_str(dst, cap, len, "\"");
			bs = 0;
		} else {
			for (size_t i = 0; i < bs; i++) append_str(dst, cap, len, "\\");
			bs = 0;
			char ch[2] = { *p, '\0' };
			append_str(dst, cap, len, ch);
		}
	}
	for (size_t i = 0; i < bs * 2; i++) append_str(dst, cap, len, "\\");
	append_str(dst, cap, len, "\"");
}

Result_string_Error __std_proc_exec(char *command, char *args_nl) {
	if (!command || !*command) return err_string("proc_exec: empty command");
	char *cmdline = NULL;
	size_t cmdcap = 0, cmdlen = 0;
	bazic_win_append_arg(&cmdline, &cmdcap, &cmdlen, command);
	if (args_nl && *args_nl) {
		const char *p = args_nl;
		while (true) {
			const char *nl = strchr(p, '\n');
			size_t alen = nl ? (size_t)(nl - p) : strlen(p);
			char *arg = (char *)malloc(alen + 1);
			memcpy(arg, p, alen);
			arg[alen] = '\0';
			bazic_win_append_arg(&cmdline, &cmdcap, &cmdlen, arg);
			free(arg);
			if (!nl) break;
			p = nl + 1;
		}
	}
	SECURITY_ATTRIBUTES sa;
	memset(&sa, 0, sizeof(sa));
	sa.nLength = sizeof(sa);
	sa.bInheritHandle = TRUE;
	HANDLE outRd = NULL, outWr = NULL, errRd = NULL, errWr = NULL;
	if (!CreatePipe(&outRd, &outWr, &sa, 0) || !CreatePipe(&errRd, &errWr, &sa, 0)) {
		free(cmdline);
		if (outRd) CloseHandle(outRd);
		if (outWr) CloseHandle(outWr);
		if (errRd) CloseHandle(errRd);
		if (errWr) CloseHandle(errWr);
		return err_string("proc_exec: CreatePipe failed");
	}
	SetHandleInformation(outRd, HANDLE_FLAG_INHERIT, 0);
	SetHandleInformation(errRd, HANDLE_FLAG_INHERIT, 0);

	STARTUPINFOA si;
	PROCESS_INFORMATION pi;
	memset(&si, 0, sizeof(si));
	memset(&pi, 0, sizeof(pi));
	si.cb = sizeof(si);
	si.dwFlags = STARTF_USESTDHANDLES;
	si.hStdOutput = outWr;
	si.hStdError = errWr;
	si.hStdInput = GetStdHandle(STD_INPUT_HANDLE);

	BOOL ok = CreateProcessA(NULL, cmdline, NULL, NULL, TRUE, 0, NULL, NULL, &si, &pi);
	CloseHandle(outWr);
	CloseHandle(errWr);
	free(cmdline);
	if (!ok) {
		CloseHandle(outRd);
		CloseHandle(errRd);
		return err_string("proc_exec: CreateProcess failed");
	}

	BazicPipeReader outReader = { outRd, NULL, 0, 0 };
	BazicPipeReader errReader = { errRd, NULL, 0, 0 };
	HANDLE errThread = CreateThread(NULL, 0, bazic_win_pipe_reader_thread, &errReader, 0, NULL);
	bazic_win_pipe_reader_thread(&outReader);
	if (errThread) {
		WaitForSingleObject(errThread, INFINITE);
		CloseHandle(errThread);
	}
	WaitForSingleObject(pi.hProcess, INFINITE);
	DWORD exitCode = 0;
	GetExitCodeProcess(pi.hProcess, &exitCode);
	CloseHandle(pi.hProcess);
	CloseHandle(pi.hThread);
	CloseHandle(outRd);
	CloseHandle(errRd);

	char hdr[64];
	snprintf(hdr, sizeof(hdr), "%d\n%zu\n", (int)exitCode, outReader.len);
	size_t hlen = strlen(hdr);
	size_t total = hlen + outReader.len + errReader.len;
	char *packed = (char *)__bazic_rc_alloc_raw((int64_t)(total + 1), BAZIC_ARC_STRING);
	memcpy(packed, hdr, hlen);
	if (outReader.len > 0) memcpy(packed + hlen, outReader.buf, outReader.len);
	if (errReader.len > 0) memcpy(packed + hlen + outReader.len, errReader.buf, errReader.len);
	packed[total] = '\0';
	free(outReader.buf);
	free(errReader.buf);
	Result_string_Error r;
	r.is_ok = true;
	r.value = packed;
	r.err = bazic_error("");
	return r;
}
#else
static char *bazic_posix_read_fd(int fd, size_t *out_len) {
	size_t cap = 4096, len = 0;
	char *buf = (char *)malloc(cap);
	char chunk[4096];
	ssize_t n;
	while ((n = read(fd, chunk, sizeof(chunk))) > 0) {
		if (len + (size_t)n + 1 > cap) {
			while (cap < len + (size_t)n + 1) cap *= 2;
			buf = (char *)realloc(buf, cap);
		}
		memcpy(buf + len, chunk, (size_t)n);
		len += (size_t)n;
	}
	buf[len] = '\0';
	*out_len = len;
	return buf;
}

Result_string_Error __std_proc_exec(char *command, char *args_nl) {
	if (!command || !*command) return err_string("proc_exec: empty command");
	size_t argc = 1;
	if (args_nl && *args_nl) {
		argc++;
		for (const char *p = args_nl; *p; p++) if (*p == '\n') argc++;
	}
	char **argv = (char **)calloc(argc + 1, sizeof(char *));
	argv[0] = bazic_strdup(command);
	size_t ai = 1;
	if (args_nl && *args_nl) {
		const char *p = args_nl;
		while (true) {
			const char *nl = strchr(p, '\n');
			size_t alen = nl ? (size_t)(nl - p) : strlen(p);
			argv[ai] = (char *)malloc(alen + 1);
			memcpy(argv[ai], p, alen);
			argv[ai][alen] = '\0';
			ai++;
			if (!nl) break;
			p = nl + 1;
		}
	}
	int outp[2], errp[2];
	if (pipe(outp) != 0 || pipe(errp) != 0) {
		for (size_t i = 0; i < ai; i++) free(argv[i]);
		free(argv);
		return err_string("proc_exec: pipe failed");
	}
	pid_t pid = fork();
	if (pid < 0) {
		close(outp[0]); close(outp[1]); close(errp[0]); close(errp[1]);
		for (size_t i = 0; i < ai; i++) free(argv[i]);
		free(argv);
		return err_string("proc_exec: fork failed");
	}
	if (pid == 0) {
		dup2(outp[1], STDOUT_FILENO);
		dup2(errp[1], STDERR_FILENO);
		close(outp[0]); close(outp[1]); close(errp[0]); close(errp[1]);
		execvp(argv[0], argv);
		_exit(127);
	}
	close(outp[1]);
	close(errp[1]);
	for (size_t i = 0; i < ai; i++) free(argv[i]);
	free(argv);
	size_t out_len = 0, err_len = 0;
	char *out_buf = bazic_posix_read_fd(outp[0], &out_len);
	char *err_buf = bazic_posix_read_fd(errp[0], &err_len);
	close(outp[0]);
	close(errp[0]);
	int status = 0;
	waitpid(pid, &status, 0);
	int exitCode = WIFEXITED(status) ? WEXITSTATUS(status) : 1;
	char hdr[64];
	snprintf(hdr, sizeof(hdr), "%d\n%zu\n", exitCode, out_len);
	size_t hlen = strlen(hdr);
	size_t total = hlen + out_len + err_len;
	char *packed = (char *)__bazic_rc_alloc_raw((int64_t)(total + 1), BAZIC_ARC_STRING);
	memcpy(packed, hdr, hlen);
	if (out_len > 0) memcpy(packed + hlen, out_buf, out_len);
	if (err_len > 0) memcpy(packed + hlen + out_len, err_buf, err_len);
	packed[total] = '\0';
	free(out_buf);
	free(err_buf);
	Result_string_Error r;
	r.is_ok = true;
	r.value = packed;
	r.err = bazic_error("");
	return r;
}
#endif

/* ---- 4. Linear-Time Thompson NFA Regex Engine ---- */

enum {
	BRE_MATCH = 256,
	BRE_SPLIT = 257,
	BRE_ANY   = 258,
	BRE_BOL   = 259,
	BRE_EOL   = 260,
	BRE_CLASS = 261
};

typedef struct {
	int op;
	uint8_t cls[32]; /* 256-bit char class bitmap */
	int out1;
	int out2;
} BazicReNode;

typedef struct {
	BazicReNode *nodes;
	int count;
	int cap;
	int start;
	const char *err;
} BazicReProg;

typedef struct {
	const char *src;
	size_t pos;
	BazicReProg *prog;
} BazicReParser;

typedef struct {
	int start;
	int *out_list;
	int out_count;
	int out_cap;
} BazicReFrag;

static int bre_add_node(BazicReProg *p, int op, int out1, int out2) {
	if (p->count >= p->cap) {
		p->cap = p->cap == 0 ? 64 : p->cap * 2;
		p->nodes = (BazicReNode *)realloc(p->nodes, (size_t)p->cap * sizeof(BazicReNode));
	}
	int idx = p->count++;
	memset(&p->nodes[idx], 0, sizeof(BazicReNode));
	p->nodes[idx].op = op;
	p->nodes[idx].out1 = out1;
	p->nodes[idx].out2 = out2;
	return idx;
}

static void bre_cls_set(uint8_t cls[32], unsigned char c) {
	cls[c >> 3] |= (uint8_t)(1u << (c & 7));
}

static bool bre_cls_test(const uint8_t cls[32], unsigned char c) {
	return (cls[c >> 3] & (uint8_t)(1u << (c & 7))) != 0;
}

static void bre_cls_fill_escape(uint8_t cls[32], char esc) {
	bool negate = (esc == 'D' || esc == 'W' || esc == 'S');
	char lower = (char)tolower((unsigned char)esc);
	for (int c = 0; c < 256; c++) {
		bool m = false;
		if (lower == 'd') m = (c >= '0' && c <= '9');
		else if (lower == 'w') m = ((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_');
		else if (lower == 's') m = (c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v');
		if (negate) m = !m;
		if (m) bre_cls_set(cls, (unsigned char)c);
	}
}

static BazicReFrag bre_frag_new(int start, int out_ref) {
	BazicReFrag f;
	f.start = start;
	f.out_cap = 4;
	f.out_list = (int *)malloc((size_t)f.out_cap * sizeof(int));
	f.out_count = 0;
	if (out_ref >= 0) f.out_list[f.out_count++] = out_ref;
	return f;
}

static void bre_frag_append(BazicReFrag *dst, BazicReFrag *src) {
	for (int i = 0; i < src->out_count; i++) {
		if (dst->out_count >= dst->out_cap) {
			dst->out_cap *= 2;
			dst->out_list = (int *)realloc(dst->out_list, (size_t)dst->out_cap * sizeof(int));
		}
		dst->out_list[dst->out_count++] = src->out_list[i];
	}
	free(src->out_list);
	src->out_list = NULL;
	src->out_count = 0;
}

/* Encode out_ref as (node_idx * 2 + field), where field 0=out1, 1=out2 */
static void bre_patch(BazicReProg *p, BazicReFrag *f, int target) {
	for (int i = 0; i < f->out_count; i++) {
		int ref = f->out_list[i];
		int idx = ref >> 1;
		if ((ref & 1) == 0) p->nodes[idx].out1 = target;
		else p->nodes[idx].out2 = target;
	}
	free(f->out_list);
	f->out_list = NULL;
	f->out_count = 0;
}

static BazicReFrag bre_parse_alt(BazicReParser *ps);

static BazicReFrag bre_parse_atom(BazicReParser *ps) {
	char c = ps->src[ps->pos];
	if (c == '(') {
		ps->pos++;
		BazicReFrag inner = bre_parse_alt(ps);
		if (ps->prog->err) return inner;
		if (ps->src[ps->pos] != ')') {
			free(inner.out_list);
			ps->prog->err = "unclosed '(' in regex";
			return bre_frag_new(-1, -1);
		}
		ps->pos++;
		return inner;
	}
	if (c == '[') {
		ps->pos++;
		bool neg = false;
		if (ps->src[ps->pos] == '^') { neg = true; ps->pos++; }
		int idx = bre_add_node(ps->prog, BRE_CLASS, -1, -1);
		uint8_t *cls = ps->prog->nodes[idx].cls;
		bool first = true;
		while (ps->src[ps->pos] && (first || ps->src[ps->pos] != ']')) {
			first = false;
			unsigned char ch = (unsigned char)ps->src[ps->pos++];
			if (ch == '\\') {
				if (!ps->src[ps->pos]) { ps->prog->err = "trailing backslash in class"; return bre_frag_new(-1, -1); }
				char e = ps->src[ps->pos++];
				if (e == 'd' || e == 'D' || e == 'w' || e == 'W' || e == 's' || e == 'S') {
					bre_cls_fill_escape(cls, e);
					continue;
				}
				if (e == 'n') ch = '\n';
				else if (e == 't') ch = '\t';
				else if (e == 'r') ch = '\r';
				else ch = (unsigned char)e;
			}
			if (ps->src[ps->pos] == '-' && ps->src[ps->pos + 1] && ps->src[ps->pos + 1] != ']') {
				ps->pos++;
				unsigned char hi = (unsigned char)ps->src[ps->pos++];
				if (hi == '\\' && ps->src[ps->pos]) hi = (unsigned char)ps->src[ps->pos++];
				for (int v = ch; v <= hi; v++) bre_cls_set(cls, (unsigned char)v);
			} else {
				bre_cls_set(cls, ch);
			}
		}
		if (ps->src[ps->pos] != ']') {
			ps->prog->err = "unclosed '[' in regex";
			return bre_frag_new(-1, -1);
		}
		ps->pos++;
		if (neg) {
			for (int i = 0; i < 32; i++) cls[i] = (uint8_t)~cls[i];
		}
		return bre_frag_new(idx, idx * 2);
	}
	if (c == '.') {
		ps->pos++;
		int idx = bre_add_node(ps->prog, BRE_ANY, -1, -1);
		return bre_frag_new(idx, idx * 2);
	}
	if (c == '^') {
		ps->pos++;
		int idx = bre_add_node(ps->prog, BRE_BOL, -1, -1);
		return bre_frag_new(idx, idx * 2);
	}
	if (c == '$') {
		ps->pos++;
		int idx = bre_add_node(ps->prog, BRE_EOL, -1, -1);
		return bre_frag_new(idx, idx * 2);
	}
	if (c == '\\') {
		ps->pos++;
		if (!ps->src[ps->pos]) {
			ps->prog->err = "trailing backslash in regex";
			return bre_frag_new(-1, -1);
		}
		char e = ps->src[ps->pos++];
		if (e == 'd' || e == 'D' || e == 'w' || e == 'W' || e == 's' || e == 'S') {
			int idx = bre_add_node(ps->prog, BRE_CLASS, -1, -1);
			bre_cls_fill_escape(ps->prog->nodes[idx].cls, e);
			return bre_frag_new(idx, idx * 2);
		}
		unsigned char lit = (unsigned char)e;
		if (e == 'n') lit = '\n';
		else if (e == 't') lit = '\t';
		else if (e == 'r') lit = '\r';
		int idx = bre_add_node(ps->prog, (int)lit, -1, -1);
		return bre_frag_new(idx, idx * 2);
	}
	if (c == '*' || c == '+' || c == '?') {
		ps->prog->err = "quantifier with no atom";
		return bre_frag_new(-1, -1);
	}
	ps->pos++;
	int idx = bre_add_node(ps->prog, (unsigned char)c, -1, -1);
	return bre_frag_new(idx, idx * 2);
}

static BazicReFrag bre_parse_quant(BazicReParser *ps) {
	BazicReFrag f = bre_parse_atom(ps);
	if (ps->prog->err) return f;
	while (ps->src[ps->pos] == '*' || ps->src[ps->pos] == '+' || ps->src[ps->pos] == '?') {
		char q = ps->src[ps->pos++];
		if (q == '*') {
			int s = bre_add_node(ps->prog, BRE_SPLIT, f.start, -1);
			bre_patch(ps->prog, &f, s);
			f = bre_frag_new(s, s * 2 + 1);
		} else if (q == '+') {
			int s = bre_add_node(ps->prog, BRE_SPLIT, f.start, -1);
			bre_patch(ps->prog, &f, s);
			f = bre_frag_new(f.start, s * 2 + 1);
		} else { /* '?' */
			int s = bre_add_node(ps->prog, BRE_SPLIT, f.start, -1);
			BazicReFrag skip = bre_frag_new(s, s * 2 + 1);
			bre_frag_append(&f, &skip);
			f.start = s;
		}
	}
	return f;
}

static BazicReFrag bre_parse_concat(BazicReParser *ps) {
	bool has_any = false;
	BazicReFrag acc = { -1, NULL, 0, 0 };
	while (ps->src[ps->pos] && ps->src[ps->pos] != '|' && ps->src[ps->pos] != ')') {
		BazicReFrag next = bre_parse_quant(ps);
		if (ps->prog->err) { free(acc.out_list); return next; }
		if (!has_any) {
			acc = next;
			has_any = true;
		} else {
			bre_patch(ps->prog, &acc, next.start);
			acc.out_list = next.out_list;
			acc.out_count = next.out_count;
			acc.out_cap = next.out_cap;
		}
	}
	if (!has_any) {
		int s = bre_add_node(ps->prog, BRE_SPLIT, -1, -1);
		/* Empty epsilon node: out1 points forward, out2 unused (-2) */
		ps->prog->nodes[s].out2 = -2;
		return bre_frag_new(s, s * 2);
	}
	return acc;
}

static BazicReFrag bre_parse_alt(BazicReParser *ps) {
	BazicReFrag left = bre_parse_concat(ps);
	if (ps->prog->err) return left;
	while (ps->src[ps->pos] == '|') {
		ps->pos++;
		BazicReFrag right = bre_parse_concat(ps);
		if (ps->prog->err) { free(left.out_list); return right; }
		int s = bre_add_node(ps->prog, BRE_SPLIT, left.start, right.start);
		bre_frag_append(&left, &right);
		left.start = s;
	}
	return left;
}

static bool bre_compile(const char *pattern, BazicReProg *out) {
	memset(out, 0, sizeof(*out));
	BazicReParser ps = { pattern ? pattern : "", 0, out };
	BazicReFrag f = bre_parse_alt(&ps);
	if (out->err) { free(f.out_list); free(out->nodes); out->nodes = NULL; return false; }
	if (ps.src[ps.pos] != '\0') {
		free(f.out_list);
		free(out->nodes);
		out->nodes = NULL;
		out->err = "unexpected ')' in regex";
		return false;
	}
	int m = bre_add_node(out, BRE_MATCH, -1, -1);
	bre_patch(out, &f, m);
	out->start = f.start;
	return true;
}

static void bre_add_state(const BazicReProg *p, int *list, int *cnt, int *seen, int gen, int s, size_t pos, size_t len) {
	if (s < 0 || seen[s] == gen) return;
	seen[s] = gen;
	const BazicReNode *n = &p->nodes[s];
	if (n->op == BRE_SPLIT) {
		bre_add_state(p, list, cnt, seen, gen, n->out1, pos, len);
		if (n->out2 >= 0) bre_add_state(p, list, cnt, seen, gen, n->out2, pos, len);
		return;
	}
	if (n->op == BRE_BOL) {
		if (pos == 0) bre_add_state(p, list, cnt, seen, gen, n->out1, pos, len);
		return;
	}
	if (n->op == BRE_EOL) {
		if (pos == len) bre_add_state(p, list, cnt, seen, gen, n->out1, pos, len);
		return;
	}
	list[(*cnt)++] = s;
}

static bool bre_exec_at(const BazicReProg *p, const char *text, size_t len, size_t start_pos, size_t *out_end) {
	int *cur = (int *)malloc((size_t)p->count * sizeof(int));
	int *nxt = (int *)malloc((size_t)p->count * sizeof(int));
	int *seen = (int *)calloc((size_t)p->count, sizeof(int));
	int cur_cnt = 0, gen = 1;
	bre_add_state(p, cur, &cur_cnt, seen, gen, p->start, start_pos, len);

	bool matched = false;
	size_t best_end = start_pos;
	for (int i = 0; i < cur_cnt; i++) {
		if (p->nodes[cur[i]].op == BRE_MATCH) { matched = true; best_end = start_pos; break; }
	}

	for (size_t pos = start_pos; pos < len && cur_cnt > 0; pos++) {
		unsigned char ch = (unsigned char)text[pos];
		int nxt_cnt = 0;
		gen++;
		for (int i = 0; i < cur_cnt; i++) {
			const BazicReNode *n = &p->nodes[cur[i]];
			bool ok = false;
			if (n->op >= 0 && n->op < 256) ok = (ch == (unsigned char)n->op);
			else if (n->op == BRE_ANY) ok = (ch != '\n');
			else if (n->op == BRE_CLASS) ok = bre_cls_test(n->cls, ch);
			if (ok) {
				bre_add_state(p, nxt, &nxt_cnt, seen, gen, n->out1, pos + 1, len);
			}
		}
		int *tmp = cur; cur = nxt; nxt = tmp;
		cur_cnt = nxt_cnt;
		for (int i = 0; i < cur_cnt; i++) {
			if (p->nodes[cur[i]].op == BRE_MATCH) {
				matched = true;
				best_end = pos + 1;
				break;
			}
		}
	}
	free(cur);
	free(nxt);
	free(seen);
	if (matched && out_end) *out_end = best_end;
	return matched;
}

static bool bre_search(const BazicReProg *p, const char *text, size_t len, size_t from, size_t *m_start, size_t *m_end) {
	for (size_t i = from; i <= len; i++) {
		size_t end = i;
		if (bre_exec_at(p, text, len, i, &end)) {
			*m_start = i;
			*m_end = end;
			return true;
		}
	}
	return false;
}

Result_bool_Error __std_regex_match(char *pattern, char *text) {
	BazicReProg prog;
	if (!bre_compile(pattern, &prog)) return err_bool(prog.err ? prog.err : "invalid regex");
	const char *t = text ? text : "";
	size_t ms = 0, me = 0;
	bool found = bre_search(&prog, t, strlen(t), 0, &ms, &me);
	free(prog.nodes);
	return ok_bool(found);
}

Result_string_Error __std_regex_find(char *pattern, char *text) {
	BazicReProg prog;
	if (!bre_compile(pattern, &prog)) return err_string(prog.err ? prog.err : "invalid regex");
	const char *t = text ? text : "";
	size_t ms = 0, me = 0;
	bool found = bre_search(&prog, t, strlen(t), 0, &ms, &me);
	free(prog.nodes);
	if (!found) return ok_string("");
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)(me - ms + 1), BAZIC_ARC_STRING);
	if (me > ms) memcpy(out, t + ms, me - ms);
	out[me - ms] = '\0';
	Result_string_Error r;
	r.is_ok = true;
	r.value = out;
	r.err = bazic_error("");
	return r;
}

Result_string_Error __std_regex_replace(char *pattern, char *text, char *repl) {
	BazicReProg prog;
	if (!bre_compile(pattern, &prog)) return err_string(prog.err ? prog.err : "invalid regex");
	const char *t = text ? text : "";
	const char *rep = repl ? repl : "";
	size_t tlen = strlen(t), rlen = strlen(rep);
	size_t cap = tlen + 64, len = 0;
	char *out = (char *)malloc(cap);
	size_t pos = 0;
	while (pos <= tlen) {
		size_t ms = 0, me = 0;
		if (!bre_search(&prog, t, tlen, pos, &ms, &me)) {
			size_t tail = tlen - pos;
			if (len + tail + 1 > cap) { cap = len + tail + 64; out = (char *)realloc(out, cap); }
			if (tail > 0) memcpy(out + len, t + pos, tail);
			len += tail;
			break;
		}
		size_t prefix = ms - pos;
		if (len + prefix + rlen + 2 > cap) {
			while (cap < len + prefix + rlen + 2) cap *= 2;
			out = (char *)realloc(out, cap);
		}
		if (prefix > 0) { memcpy(out + len, t + pos, prefix); len += prefix; }
		if (rlen > 0) { memcpy(out + len, rep, rlen); len += rlen; }
		if (me == ms) {
			if (me < tlen) {
				out[len++] = t[me];
				pos = me + 1;
			} else {
				break;
			}
		} else {
			pos = me;
		}
	}
	out[len] = '\0';
	free(prog.nodes);
	return ok_string_owned(out);
}

/* ---- 5. RFC 1952 / RFC 1951 GZIP Compress & Decompress ---- */

static uint32_t bazic_crc32(const uint8_t *data, size_t len) {
	uint32_t crc = 0xFFFFFFFFu;
	for (size_t i = 0; i < len; i++) {
		crc ^= data[i];
		for (int b = 0; b < 8; b++) {
			crc = (crc >> 1) ^ (0xEDB88320u & (uint32_t)(-(int32_t)(crc & 1u)));
		}
	}
	return ~crc;
}

typedef struct {
	uint8_t *buf;
	size_t len;
	size_t cap;
	uint32_t bitbuf;
	int bitcnt;
} BazicBitWriter;

static void bw_put_byte(BazicBitWriter *w, uint8_t b) {
	if (w->len + 1 > w->cap) {
		w->cap = w->cap == 0 ? 256 : w->cap * 2;
		w->buf = (uint8_t *)realloc(w->buf, w->cap);
	}
	w->buf[w->len++] = b;
}

static void bw_put_bits(BazicBitWriter *w, uint32_t val, int nbits) {
	w->bitbuf |= (val << w->bitcnt);
	w->bitcnt += nbits;
	while (w->bitcnt >= 8) {
		bw_put_byte(w, (uint8_t)(w->bitbuf & 0xFF));
		w->bitbuf >>= 8;
		w->bitcnt -= 8;
	}
}

static void bw_put_bits_rev(BazicBitWriter *w, uint32_t code, int nbits) {
	uint32_t rev = 0;
	for (int i = 0; i < nbits; i++) rev = (rev << 1) | ((code >> i) & 1u);
	bw_put_bits(w, rev, nbits);
}

static void bw_flush(BazicBitWriter *w) {
	if (w->bitcnt > 0) {
		bw_put_byte(w, (uint8_t)(w->bitbuf & 0xFF));
		w->bitbuf = 0;
		w->bitcnt = 0;
	}
}

static void bw_emit_fixed_lit(BazicBitWriter *w, int sym) {
	if (sym <= 143) bw_put_bits_rev(w, (uint32_t)(0x30 + sym), 8);
	else if (sym <= 255) bw_put_bits_rev(w, (uint32_t)(0x190 + (sym - 144)), 9);
	else if (sym <= 279) bw_put_bits_rev(w, (uint32_t)(sym - 256), 7);
	else bw_put_bits_rev(w, (uint32_t)(0xC0 + (sym - 280)), 8);
}

static const int bazic_len_base[29] = {
	3,4,5,6,7,8,9,10,11,13,15,17,19,23,27,31,35,43,51,59,67,83,99,115,131,163,195,227,258
};
static const int bazic_len_extra[29] = {
	0,0,0,0,0,0,0,0,1,1,1,1,2,2,2,2,3,3,3,3,4,4,4,4,5,5,5,5,0
};
static const int bazic_dist_base[30] = {
	1,2,3,4,5,7,9,13,17,25,33,49,65,97,129,193,257,385,513,769,
	1025,1537,2049,3073,4097,6145,8193,12289,16385,24577
};
static const int bazic_dist_extra[30] = {
	0,0,0,0,1,1,2,2,3,3,4,4,5,5,6,6,7,7,8,8,9,9,10,10,11,11,12,12,13,13
};

static uint8_t *bazic_gzip_compress_raw(const uint8_t *in, size_t in_len, size_t *out_len) {
	BazicBitWriter bw = { NULL, 0, 0, 0, 0 };
	/* RFC 1952 10-byte GZIP header */
	const uint8_t hdr[10] = { 0x1f, 0x8b, 0x08, 0x00, 0,0,0,0, 0x00, 0xff };
	for (int i = 0; i < 10; i++) bw_put_byte(&bw, hdr[i]);

	/* Single final Fixed-Huffman deflate block (BFINAL=1, BTYPE=01) with LZ77 matching */
	bw_put_bits(&bw, 1, 1);
	bw_put_bits(&bw, 1, 2);

	size_t pos = 0;
	while (pos < in_len) {
		size_t best_len = 0, best_dist = 0;
		size_t win_start = pos > 32768 ? pos - 32768 : 0;
		size_t max_len = in_len - pos;
		if (max_len > 258) max_len = 258;
		if (max_len >= 3) {
			size_t probes = 0;
			for (size_t j = pos; j > win_start && probes < 256; j--, probes++) {
				size_t cand = j - 1;
				if (in[cand] != in[pos] || in[cand + 1] != in[pos + 1] || in[cand + 2] != in[pos + 2]) continue;
				size_t m = 3;
				while (m < max_len && in[cand + m] == in[pos + m]) m++;
				if (m > best_len) {
					best_len = m;
					best_dist = pos - cand;
					if (best_len >= 64) break;
				}
			}
		}
		if (best_len >= 3) {
			int lcode = 0;
			for (int i = 28; i >= 0; i--) {
				if ((int)best_len >= bazic_len_base[i]) { lcode = i; break; }
			}
			bw_emit_fixed_lit(&bw, 257 + lcode);
			if (bazic_len_extra[lcode] > 0) {
				bw_put_bits(&bw, (uint32_t)((int)best_len - bazic_len_base[lcode]), bazic_len_extra[lcode]);
			}
			int dcode = 0;
			for (int i = 29; i >= 0; i--) {
				if ((int)best_dist >= bazic_dist_base[i]) { dcode = i; break; }
			}
			bw_put_bits_rev(&bw, (uint32_t)dcode, 5);
			if (bazic_dist_extra[dcode] > 0) {
				bw_put_bits(&bw, (uint32_t)((int)best_dist - bazic_dist_base[dcode]), bazic_dist_extra[dcode]);
			}
			pos += best_len;
		} else {
			bw_emit_fixed_lit(&bw, in[pos]);
			pos++;
		}
	}
	bw_emit_fixed_lit(&bw, 256); /* EOB */
	bw_flush(&bw);

	/* RFC 1952 8-byte trailer: CRC32 + ISIZE (LE) */
	uint32_t crc = bazic_crc32(in, in_len);
	uint32_t isize = (uint32_t)(in_len & 0xFFFFFFFFu);
	for (int i = 0; i < 4; i++) bw_put_byte(&bw, (uint8_t)((crc >> (i * 8)) & 0xFF));
	for (int i = 0; i < 4; i++) bw_put_byte(&bw, (uint8_t)((isize >> (i * 8)) & 0xFF));
	*out_len = bw.len;
	return bw.buf;
}

Result_string_Error __std_gzip_compress_b64(char *data) {
	const uint8_t *in = (const uint8_t *)(data ? data : "");
	size_t in_len = strlen((const char *)in);
	size_t gz_len = 0;
	uint8_t *gz = bazic_gzip_compress_raw(in, in_len, &gz_len);
	char *b64 = bazic_base64_encode_bytes_table(gz, gz_len, bazic_b64_table, false);
	free(gz);
	return ok_string_owned(b64);
}

typedef struct {
	const uint8_t *in;
	size_t len;
	size_t pos;
	uint32_t bitbuf;
	int bitcnt;
	bool err;
} BazicBitReader;

static uint32_t br_get_bits(BazicBitReader *r, int n) {
	while (r->bitcnt < n) {
		if (r->pos >= r->len) { r->err = true; return 0; }
		r->bitbuf |= ((uint32_t)r->in[r->pos++]) << r->bitcnt;
		r->bitcnt += 8;
	}
	uint32_t val = r->bitbuf & ((1u << n) - 1u);
	r->bitbuf >>= n;
	r->bitcnt -= n;
	return val;
}

typedef struct {
	int count[16];
	int symbol[320];
} BazicHuff;

static void bh_build(BazicHuff *h, const int *lengths, int n) {
	memset(h->count, 0, sizeof(h->count));
	for (int i = 0; i < n; i++) if (lengths[i] > 0 && lengths[i] < 16) h->count[lengths[i]]++;
	int offs[16];
	offs[1] = 0;
	for (int b = 1; b < 15; b++) offs[b + 1] = offs[b] + h->count[b];
	for (int i = 0; i < n; i++) {
		int l = lengths[i];
		if (l > 0 && l < 16) h->symbol[offs[l]++] = i;
	}
}

static int bh_decode(BazicBitReader *r, const BazicHuff *h) {
	int code = 0, first = 0, index = 0;
	for (int len = 1; len <= 15; len++) {
		code |= (int)br_get_bits(r, 1);
		if (r->err) return -1;
		int cnt = h->count[len];
		if (code - cnt < first) return h->symbol[index + (code - first)];
		index += cnt;
		first = (first + cnt) << 1;
		code <<= 1;
	}
	r->err = true;
	return -1;
}

static bool bazic_b64_decode_raw(const char *s, uint8_t **out_buf, size_t *out_len) {
	if (!s) return false;
	size_t len = strlen(s);
	if (len == 0 || (len % 4) != 0) return false;
	size_t pad = 0;
	if (s[len - 1] == '=') pad++;
	if (len >= 2 && s[len - 2] == '=') pad++;
	size_t olen = (len / 4) * 3 - pad;
	uint8_t *out = (uint8_t *)malloc(olen + 1);
	if (!out) return false;
	size_t o = 0;
	for (size_t i = 0; i < len; i += 4) {
		int v0 = b64_index(s[i]);
		int v1 = b64_index(s[i + 1]);
		int v2 = (s[i + 2] == '=') ? 0 : b64_index(s[i + 2]);
		int v3 = (s[i + 3] == '=') ? 0 : b64_index(s[i + 3]);
		if (v0 < 0 || v1 < 0 || v2 < 0 || v3 < 0) { free(out); return false; }
		uint32_t t = ((uint32_t)v0 << 18) | ((uint32_t)v1 << 12) | ((uint32_t)v2 << 6) | (uint32_t)v3;
		if (o < olen) out[o++] = (uint8_t)((t >> 16) & 0xFF);
		if (o < olen) out[o++] = (uint8_t)((t >> 8) & 0xFF);
		if (o < olen) out[o++] = (uint8_t)(t & 0xFF);
	}
	*out_buf = out;
	*out_len = olen;
	return true;
}

Result_string_Error __std_gzip_decompress_b64(char *b64) {
	uint8_t *raw = NULL;
	size_t raw_len = 0;
	if (!bazic_b64_decode_raw(b64, &raw, &raw_len) || raw_len < 18) {
		free(raw);
		return err_string("gzip_decompress: invalid base64 or truncated stream");
	}
	if (raw[0] != 0x1f || raw[1] != 0x8b || raw[2] != 0x08) {
		free(raw);
		return err_string("gzip_decompress: invalid gzip header");
	}
	uint8_t flg = raw[3];
	size_t pos = 10;
	if (flg & 4) {
		if (pos + 2 > raw_len) { free(raw); return err_string("gzip_decompress: bad FEXTRA"); }
		uint16_t xlen = (uint16_t)(raw[pos] | (raw[pos + 1] << 8));
		pos += 2 + xlen;
	}
	if (flg & 8) { while (pos < raw_len && raw[pos] != 0) pos++; pos++; }
	if (flg & 16) { while (pos < raw_len && raw[pos] != 0) pos++; pos++; }
	if (flg & 2) pos += 2;
	if (pos + 8 > raw_len) { free(raw); return err_string("gzip_decompress: truncated header"); }

	BazicBitReader br = { raw, raw_len - 8, pos, 0, 0, false };
	size_t cap = 256, len = 0;
	uint8_t *out = (uint8_t *)malloc(cap);

	int bfinal = 0;
	while (!bfinal && !br.err) {
		bfinal = (int)br_get_bits(&br, 1);
		int btype = (int)br_get_bits(&br, 2);
		if (btype == 0) {
			br.bitbuf = 0; br.bitcnt = 0;
			if (br.pos + 4 > br.len) { br.err = true; break; }
			uint16_t blen = (uint16_t)(br.in[br.pos] | (br.in[br.pos + 1] << 8));
			br.pos += 4;
			if (br.pos + blen > br.len) { br.err = true; break; }
			if (len + blen + 1 > cap) { while (cap < len + blen + 1) cap *= 2; out = (uint8_t *)realloc(out, cap); }
			memcpy(out + len, br.in + br.pos, blen);
			len += blen;
			br.pos += blen;
		} else if (btype == 1 || btype == 2) {
			BazicHuff litH, distH;
			if (btype == 1) {
				int ll[288], dl[32];
				for (int i = 0; i <= 143; i++) ll[i] = 8;
				for (int i = 144; i <= 255; i++) ll[i] = 9;
				for (int i = 256; i <= 279; i++) ll[i] = 7;
				for (int i = 280; i <= 287; i++) ll[i] = 8;
				for (int i = 0; i < 32; i++) dl[i] = 5;
				bh_build(&litH, ll, 288);
				bh_build(&distH, dl, 32);
			} else {
				static const int order[19] = {16,17,18,0,8,7,9,6,10,5,11,4,12,3,13,2,14,1,15};
				int hlit = (int)br_get_bits(&br, 5) + 257;
				int hdist = (int)br_get_bits(&br, 5) + 1;
				int hclen = (int)br_get_bits(&br, 4) + 4;
				int cl[19];
				memset(cl, 0, sizeof(cl));
				for (int i = 0; i < hclen; i++) cl[order[i]] = (int)br_get_bits(&br, 3);
				BazicHuff clH;
				bh_build(&clH, cl, 19);
				int lens[320];
				memset(lens, 0, sizeof(lens));
				int idx = 0, total = hlit + hdist;
				while (idx < total && !br.err) {
					int sym = bh_decode(&br, &clH);
					if (sym < 0) break;
					if (sym < 16) lens[idx++] = sym;
					else if (sym == 16) {
						int rep = (int)br_get_bits(&br, 2) + 3;
						int prev = idx > 0 ? lens[idx - 1] : 0;
						for (int k = 0; k < rep && idx < total; k++) lens[idx++] = prev;
					} else if (sym == 17) {
						int rep = (int)br_get_bits(&br, 3) + 3;
						for (int k = 0; k < rep && idx < total; k++) lens[idx++] = 0;
					} else {
						int rep = (int)br_get_bits(&br, 7) + 11;
						for (int k = 0; k < rep && idx < total; k++) lens[idx++] = 0;
					}
				}
				bh_build(&litH, lens, hlit);
				bh_build(&distH, lens + hlit, hdist);
			}
			while (!br.err) {
				int sym = bh_decode(&br, &litH);
				if (sym < 0) break;
				if (sym < 256) {
					if (len + 2 > cap) { cap *= 2; out = (uint8_t *)realloc(out, cap); }
					out[len++] = (uint8_t)sym;
				} else if (sym == 256) {
					break;
				} else if (sym <= 285) {
					int li = sym - 257;
					int mlen = bazic_len_base[li] + (int)br_get_bits(&br, bazic_len_extra[li]);
					int ds = bh_decode(&br, &distH);
					if (ds < 0 || ds >= 30) { br.err = true; break; }
					int dist = bazic_dist_base[ds] + (int)br_get_bits(&br, bazic_dist_extra[ds]);
					if (dist <= 0 || (size_t)dist > len) { br.err = true; break; }
					if (len + (size_t)mlen + 1 > cap) {
						while (cap < len + (size_t)mlen + 1) cap *= 2;
						out = (uint8_t *)realloc(out, cap);
					}
					for (int k = 0; k < mlen; k++) {
						out[len] = out[len - (size_t)dist];
						len++;
					}
				} else {
					br.err = true;
					break;
				}
			}
		} else {
			br.err = true;
			break;
		}
	}

	uint32_t expect_crc = (uint32_t)raw[raw_len - 8] | ((uint32_t)raw[raw_len - 7] << 8) |
		((uint32_t)raw[raw_len - 6] << 16) | ((uint32_t)raw[raw_len - 5] << 24);
	uint32_t expect_size = (uint32_t)raw[raw_len - 4] | ((uint32_t)raw[raw_len - 3] << 8) |
		((uint32_t)raw[raw_len - 2] << 16) | ((uint32_t)raw[raw_len - 1] << 24);
	free(raw);
	if (br.err) {
		free(out);
		return err_string("gzip_decompress: corrupt deflate stream");
	}
	if (bazic_crc32(out, len) != expect_crc || (uint32_t)(len & 0xFFFFFFFFu) != expect_size) {
		free(out);
		return err_string("gzip_decompress: CRC32 or length mismatch");
	}
	out[len] = '\0';
	return ok_string_owned((char *)out);
}


/* =========================================================================
 * Stage A2 Standard Library Native Runtime:
 *   - Math (std/math)
 *   - RFC 6455 WebSocket Client & Server (std/ws)
 * ========================================================================= */

double __std_math_sqrt(double x) { return sqrt(x); }
double __std_math_pow(double x, double y) { return pow(x, y); }
double __std_math_sin(double x) { return sin(x); }
double __std_math_cos(double x) { return cos(x); }
double __std_math_tan(double x) { return tan(x); }
double __std_math_log(double x) { return log(x); }
double __std_math_exp(double x) { return exp(x); }
double __std_math_floor(double x) { return floor(x); }
double __std_math_ceil(double x) { return ceil(x); }
double __std_math_round(double x) { return round(x); }
double __std_math_abs_float(double x) { return fabs(x); }

/* ---- RFC 6455 WebSockets (SHA-1 + Handshake + Framing) ---- */

static uint32_t bazic_sha1_rotl(uint32_t x, unsigned n) {
	return (x << n) | (x >> (32u - n));
}

static void bazic_sha1(const uint8_t *data, size_t len, uint8_t out[20]) {
	uint32_t h0 = 0x67452301u, h1 = 0xEFCDAB89u, h2 = 0x98BADCFEu, h3 = 0x10325476u, h4 = 0xC3D2E1F0u;
	size_t padded_len = ((len + 9 + 63) / 64) * 64;
	uint8_t *msg = (uint8_t *)calloc(1, padded_len);
	if (len > 0) memcpy(msg, data, len);
	msg[len] = 0x80;
	uint64_t bit_len = (uint64_t)len * 8ULL;
	for (int i = 0; i < 8; i++) {
		msg[padded_len - 1 - i] = (uint8_t)((bit_len >> (i * 8)) & 0xFFu);
	}
	for (size_t off = 0; off < padded_len; off += 64) {
		uint32_t w[80];
		for (int i = 0; i < 16; i++) {
			w[i] = ((uint32_t)msg[off + 4*i] << 24) | ((uint32_t)msg[off + 4*i + 1] << 16) |
			       ((uint32_t)msg[off + 4*i + 2] << 8) | (uint32_t)msg[off + 4*i + 3];
		}
		for (int i = 16; i < 80; i++) {
			w[i] = bazic_sha1_rotl(w[i-3] ^ w[i-8] ^ w[i-14] ^ w[i-16], 1);
		}
		uint32_t a = h0, b = h1, c = h2, d = h3, e = h4;
		for (int i = 0; i < 80; i++) {
			uint32_t f, k;
			if (i < 20) { f = (b & c) | ((~b) & d); k = 0x5A827999u; }
			else if (i < 40) { f = b ^ c ^ d; k = 0x6ED9EBA1u; }
			else if (i < 60) { f = (b & c) | (b & d) | (c & d); k = 0x8F1BBCDCu; }
			else { f = b ^ c ^ d; k = 0xCA62C1D6u; }
			uint32_t tmp = bazic_sha1_rotl(a, 5) + f + e + k + w[i];
			e = d; d = c; c = bazic_sha1_rotl(b, 30); b = a; a = tmp;
		}
		h0 += a; h1 += b; h2 += c; h3 += d; h4 += e;
	}
	free(msg);
	uint32_t hs[5] = { h0, h1, h2, h3, h4 };
	for (int i = 0; i < 5; i++) {
		out[4*i]     = (uint8_t)(hs[i] >> 24);
		out[4*i + 1] = (uint8_t)(hs[i] >> 16);
		out[4*i + 2] = (uint8_t)(hs[i] >> 8);
		out[4*i + 3] = (uint8_t)(hs[i]);
	}
}

char *__std_ws_accept_key(char *key) {
	const char *guid = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11";
	const char *k = key ? key : "";
	while (*k == ' ' || *k == '\t' || *k == '\r' || *k == '\n') k++;
	size_t klen = strlen(k);
	while (klen > 0 && (k[klen-1] == ' ' || k[klen-1] == '\t' || k[klen-1] == '\r' || k[klen-1] == '\n')) klen--;
	size_t glen = strlen(guid);
	uint8_t *buf = (uint8_t *)malloc(klen + glen);
	if (klen > 0) memcpy(buf, k, klen);
	memcpy(buf + klen, guid, glen);
	uint8_t digest[20];
	bazic_sha1(buf, klen + glen, digest);
	free(buf);
	return bazic_arc_take_cstr(bazic_base64_encode_bytes_table(digest, 20, bazic_b64_table, false));
}

typedef struct {
	bazic_sock_t sock;
	bool is_client;
} BazicWsSlot;

static BazicWsSlot **bazic_ws_slots = NULL;
static size_t bazic_ws_cap = 0;

static int64_t bazic_ws_store(bazic_sock_t s, bool is_client) {
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	int64_t id = ++bazic_sync_next_id;
	size_t idx = (size_t)id;
	if (idx >= bazic_ws_cap) {
		size_t new_cap = bazic_ws_cap == 0 ? 64 : bazic_ws_cap * 2;
		while (new_cap <= idx) new_cap *= 2;
		bazic_ws_slots = (BazicWsSlot **)realloc(bazic_ws_slots, new_cap * sizeof(BazicWsSlot *));
		memset(bazic_ws_slots + bazic_ws_cap, 0, (new_cap - bazic_ws_cap) * sizeof(BazicWsSlot *));
		bazic_ws_cap = new_cap;
	}
	BazicWsSlot *slot = (BazicWsSlot *)calloc(1, sizeof(BazicWsSlot));
	slot->sock = s;
	slot->is_client = is_client;
	bazic_ws_slots[idx] = slot;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	return id;
}

static BazicWsSlot *bazic_ws_lookup(int64_t id) {
	if (id <= 0) return NULL;
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	BazicWsSlot *slot = ((size_t)id < bazic_ws_cap) ? bazic_ws_slots[id] : NULL;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	return slot;
}

static bool bazic_sock_send_all(bazic_sock_t s, const uint8_t *buf, size_t len) {
	size_t sent = 0;
	while (sent < len) {
		int n = (int)send(s, (const char *)(buf + sent), (int)(len - sent), 0);
		if (n <= 0) return false;
		sent += (size_t)n;
	}
	return true;
}

static bool bazic_sock_recv_exact(bazic_sock_t s, uint8_t *buf, size_t len) {
	size_t got = 0;
	while (got < len) {
		int n = (int)recv(s, (char *)(buf + got), (int)(len - got), 0);
		if (n <= 0) return false;
		got += (size_t)n;
	}
	return true;
}

static bool bazic_sock_read_http_headers(bazic_sock_t s, char *out, size_t out_cap) {
	size_t len = 0;
	while (len + 1 < out_cap) {
		char ch = 0;
		int n = (int)recv(s, &ch, 1, 0);
		if (n <= 0) return false;
		out[len++] = ch;
		out[len] = '\0';
		if (len >= 4 && memcmp(out + len - 4, "\r\n\r\n", 4) == 0) {
			return true;
		}
	}
	return false;
}

static bool bazic_http_extract_header_ci(const char *hdrs, const char *name, char *val, size_t val_cap) {
	size_t nlen = strlen(name);
	const char *p = hdrs;
	while (*p) {
		const char *eol = strstr(p, "\r\n");
		if (!eol) eol = p + strlen(p);
		if ((size_t)(eol - p) > nlen + 1 && p[nlen] == ':') {
			bool eq = true;
			for (size_t i = 0; i < nlen; i++) {
				if (tolower((unsigned char)p[i]) != tolower((unsigned char)name[i])) { eq = false; break; }
			}
			if (eq) {
				const char *v = p + nlen + 1;
				while (v < eol && (*v == ' ' || *v == '\t')) v++;
				size_t vl = (size_t)(eol - v);
				while (vl > 0 && (v[vl - 1] == ' ' || v[vl - 1] == '\t')) vl--;
				if (vl >= val_cap) vl = val_cap - 1;
				memcpy(val, v, vl);
				val[vl] = '\0';
				return true;
			}
		}
		if (!*eol) break;
		p = eol + 2;
	}
	return false;
}

Result_int_Error __std_ws_connect(char *addr, char *path) {
	bazic_net_ensure_wsa();
	char host[256], port[32];
	if (!bazic_parse_host_port(addr, host, sizeof(host), port, sizeof(port))) {
		return err_int("ws_connect: invalid address");
	}
	struct addrinfo hints, *res = NULL;
	memset(&hints, 0, sizeof(hints));
	hints.ai_family = AF_UNSPEC;
	hints.ai_socktype = SOCK_STREAM;
	if (getaddrinfo(host, port, &hints, &res) != 0 || !res) {
		return err_int("ws_connect: resolve failed");
	}
	bazic_sock_t s = BAZIC_INVALID_SOCK;
	for (struct addrinfo *p = res; p; p = p->ai_next) {
		s = socket(p->ai_family, p->ai_socktype, p->ai_protocol);
		if (s == BAZIC_INVALID_SOCK) continue;
		if (connect(s, p->ai_addr, (int)p->ai_addrlen) == 0) break;
		bazic_sock_close_raw(s);
		s = BAZIC_INVALID_SOCK;
	}
	freeaddrinfo(res);
	if (s == BAZIC_INVALID_SOCK) return err_int("ws_connect: connect failed");

	const char *pstr = (path && *path) ? path : "/";
	const char *ws_key = "dGhlIHNhbXBsZSBub25jZQ==";
	char req[1024];
	int rlen = snprintf(req, sizeof(req),
		"GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		pstr, addr, ws_key);
	if (!bazic_sock_send_all(s, (const uint8_t *)req, (size_t)rlen)) {
		bazic_sock_close_raw(s);
		return err_int("ws_connect: send handshake failed");
	}
	char hdrs[4096];
	if (!bazic_sock_read_http_headers(s, hdrs, sizeof(hdrs)) || !strstr(hdrs, "101")) {
		bazic_sock_close_raw(s);
		return err_int("ws_connect: handshake rejected");
	}
	char got_accept[128];
	char *expect_accept = __std_ws_accept_key((char *)ws_key);
	bool valid = bazic_http_extract_header_ci(hdrs, "Sec-WebSocket-Accept", got_accept, sizeof(got_accept)) &&
	             strcmp(got_accept, expect_accept) == 0;
	__bazic_rc_release(expect_accept);
	if (!valid) {
		bazic_sock_close_raw(s);
		return err_int("ws_connect: invalid Sec-WebSocket-Accept");
	}
	return ok_int(bazic_ws_store(s, true));
}

Result_int_Error __std_ws_accept(int64_t listener_id) {
	bazic_sock_t ln = bazic_net_lookup(listener_id, 1);
	if (ln == BAZIC_INVALID_SOCK) return err_int("ws_accept: invalid listener");
	struct sockaddr_storage ss;
	socklen_t slen = (socklen_t)sizeof(ss);
	bazic_sock_t s = accept(ln, (struct sockaddr *)&ss, &slen);
	if (s == BAZIC_INVALID_SOCK) return err_int("ws_accept: accept failed");
	char hdrs[4096];
	if (!bazic_sock_read_http_headers(s, hdrs, sizeof(hdrs))) {
		bazic_sock_close_raw(s);
		return err_int("ws_accept: read handshake failed");
	}
	char ws_key[128];
	if (!bazic_http_extract_header_ci(hdrs, "Sec-WebSocket-Key", ws_key, sizeof(ws_key))) {
		bazic_sock_close_raw(s);
		return err_int("ws_accept: missing Sec-WebSocket-Key");
	}
	char *accept_key = __std_ws_accept_key(ws_key);
	char resp[512];
	int rlen = snprintf(resp, sizeof(resp),
		"HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n",
		accept_key);
	__bazic_rc_release(accept_key);
	if (!bazic_sock_send_all(s, (const uint8_t *)resp, (size_t)rlen)) {
		bazic_sock_close_raw(s);
		return err_int("ws_accept: send handshake failed");
	}
	return ok_int(bazic_ws_store(s, false));
}

Result_int_Error __std_ws_upgrade_conn(int64_t conn_id, char *ws_key) {
	if (!ws_key || !*ws_key) return err_int("ws_upgrade_conn: missing Sec-WebSocket-Key");
	bazic_sock_t s = bazic_net_detach(conn_id, 2);
	if (s == BAZIC_INVALID_SOCK) return err_int("ws_upgrade_conn: invalid connection");
	char *accept_key = __std_ws_accept_key(ws_key);
	char resp[512];
	int rlen = snprintf(resp, sizeof(resp),
		"HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n",
		accept_key);
	__bazic_rc_release(accept_key);
	if (!bazic_sock_send_all(s, (const uint8_t *)resp, (size_t)rlen)) {
		bazic_sock_close_raw(s);
		return err_int("ws_upgrade_conn: send handshake failed");
	}
	return ok_int(bazic_ws_store(s, false));
}

Result_int_Error __std_tcp_write_gzip_http(int64_t id, char *header_prefix, char *plain_body) {
	bazic_sock_t s = bazic_net_lookup(id, 2);
	if (s == BAZIC_INVALID_SOCK) return err_int("invalid connection");
	const char *pref = header_prefix ? header_prefix : "";
	size_t pref_len = strlen(pref);
	const uint8_t *in = (const uint8_t *)(plain_body ? plain_body : "");
	size_t in_len = strlen((const char *)in);
	size_t gz_len = 0;
	uint8_t *gz = bazic_gzip_compress_raw(in, in_len, &gz_len);
	if (!gz) return err_int("tcp_write_gzip_http: compression failed");
	char tail[128];
	int tail_len = snprintf(tail, sizeof(tail), "Content-Encoding: gzip\r\nContent-Length: %zu\r\n\r\n", gz_len);
	size_t total = pref_len + (size_t)tail_len + gz_len;
	uint8_t *wire = (uint8_t *)malloc(total);
	if (!wire) {
		free(gz);
		return err_int("tcp_write_gzip_http: out of memory");
	}
	memcpy(wire, pref, pref_len);
	memcpy(wire + pref_len, tail, (size_t)tail_len);
	memcpy(wire + pref_len + tail_len, gz, gz_len);
	free(gz);
	bool ok = bazic_sock_send_all(s, wire, total);
	free(wire);
	if (!ok) return err_int("tcp_write_gzip_http: write failed");
	return ok_int((int64_t)total);
}

Result_bool_Error __std_ws_send(int64_t id, char *text) {
	BazicWsSlot *ws = bazic_ws_lookup(id);
	if (!ws) return err_bool("ws_send: invalid ws handle");
	const uint8_t *payload = (const uint8_t *)(text ? text : "");
	size_t n = strlen((const char *)payload);
	uint8_t hdr[14];
	size_t hlen = 0;
	hdr[hlen++] = 0x81; /* FIN + text */
	uint8_t mask_bit = ws->is_client ? 0x80u : 0x00u;
	if (n < 126) {
		hdr[hlen++] = (uint8_t)(mask_bit | (uint8_t)n);
	} else if (n < 65536) {
		hdr[hlen++] = (uint8_t)(mask_bit | 126);
		hdr[hlen++] = (uint8_t)((n >> 8) & 0xFF);
		hdr[hlen++] = (uint8_t)(n & 0xFF);
	} else {
		hdr[hlen++] = (uint8_t)(mask_bit | 127);
		uint64_t u = (uint64_t)n;
		for (int i = 7; i >= 0; i--) hdr[hlen++] = (uint8_t)((u >> (i * 8)) & 0xFF);
	}
	uint8_t mask[4] = { 0x37, 0xFA, 0x21, 0x3D };
	if (ws->is_client) {
		memcpy(hdr + hlen, mask, 4);
		hlen += 4;
	}
	if (!bazic_sock_send_all(ws->sock, hdr, hlen)) return err_bool("ws_send: header write failed");
	if (n > 0) {
		if (ws->is_client) {
			uint8_t *masked = (uint8_t *)malloc(n);
			for (size_t i = 0; i < n; i++) masked[i] = payload[i] ^ mask[i & 3];
			bool ok = bazic_sock_send_all(ws->sock, masked, n);
			free(masked);
			if (!ok) return err_bool("ws_send: payload write failed");
		} else {
			if (!bazic_sock_send_all(ws->sock, payload, n)) return err_bool("ws_send: payload write failed");
		}
	}
	return ok_bool(true);
}

Result_string_Error __std_ws_recv(int64_t id) {
	BazicWsSlot *ws = bazic_ws_lookup(id);
	if (!ws) return err_string("ws_recv: invalid ws handle");
	uint8_t hdr[2];
	if (!bazic_sock_recv_exact(ws->sock, hdr, 2)) return err_string("ws_recv: connection closed");
	uint8_t opcode = hdr[0] & 0x0Fu;
	if (opcode == 0x8u) return err_string("ws closed");
	bool masked = (hdr[1] & 0x80u) != 0;
	uint64_t plen = hdr[1] & 0x7Fu;
	if (plen == 126) {
		uint8_t ext[2];
		if (!bazic_sock_recv_exact(ws->sock, ext, 2)) return err_string("ws_recv: truncated length");
		plen = ((uint64_t)ext[0] << 8) | (uint64_t)ext[1];
	} else if (plen == 127) {
		uint8_t ext[8];
		if (!bazic_sock_recv_exact(ws->sock, ext, 8)) return err_string("ws_recv: truncated length");
		plen = 0;
		for (int i = 0; i < 8; i++) plen = (plen << 8) | (uint64_t)ext[i];
	}
	uint8_t mask[4] = {0, 0, 0, 0};
	if (masked && !bazic_sock_recv_exact(ws->sock, mask, 4)) return err_string("ws_recv: truncated mask");
	char *buf = (char *)__bazic_rc_alloc_raw((int64_t)(plen + 1), BAZIC_ARC_STRING);
	if (plen > 0 && !bazic_sock_recv_exact(ws->sock, (uint8_t *)buf, (size_t)plen)) {
		__bazic_rc_release(buf);
		return err_string("ws_recv: truncated payload");
	}
	if (masked) {
		for (size_t i = 0; i < (size_t)plen; i++) buf[i] ^= (char)mask[i & 3];
	}
	buf[plen] = '\0';
	Result_string_Error r;
	r.is_ok = true;
	r.value = buf;
	r.err = bazic_error("");
	return r;
}

void __std_ws_close(int64_t id) {
	if (id <= 0) return;
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	BazicWsSlot *slot = ((size_t)id < bazic_ws_cap) ? bazic_ws_slots[id] : NULL;
	if (slot) bazic_ws_slots[id] = NULL;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	if (slot) {
		if (slot->sock != BAZIC_INVALID_SOCK) bazic_sock_close_raw(slot->sock);
		free(slot);
	}
}

/* ===== Native OS Desktop GUI Runtime (Win32 user32/gdi32/comctl32 + POSIX fallback) ===== */

typedef void (*BazicGuiClickFn)(void *env);
typedef void (*BazicGuiResizeFn)(void *env, int64_t width, int64_t height);

#ifdef _WIN32

#define BAZIC_GUI_MAX_WIDGETS 1024

typedef struct {
	int64_t id;
	int64_t parent_win_id;
	int kind; /* 1=window, 2=label, 3=button, 4=input, 5=textarea, 6=checkbox, 7=listbox, 8=progress, 9=canvas, 10=timer */
	HWND hwnd;
	BazicGuiClickFn cb_fn;
	void *cb_env;
	BazicGuiResizeFn resize_fn;
	void *resize_env;
	bool dark_mode;
	/* Double-buffered GDI canvas state */
	HDC mem_dc;
	HBITMAP mem_bmp;
	int cw;
	int ch;
} BazicGuiSlot;

static BazicGuiSlot *g_gui_slots[BAZIC_GUI_MAX_WIDGETS];
static int64_t g_gui_next_id = 1;
static int g_gui_initialized = 0;
static int g_gui_open_windows = 0;
static HFONT g_gui_font = NULL;
static HBRUSH g_gui_dark_bg_brush = NULL;
static HBRUSH g_gui_dark_ctrl_brush = NULL;

static wchar_t *bazic_utf8_to_wide(const char *s) {
	if (!s) s = "";
	int n = MultiByteToWideChar(CP_UTF8, 0, s, -1, NULL, 0);
	if (n <= 0) n = 1;
	wchar_t *w = (wchar_t *)calloc((size_t)n, sizeof(wchar_t));
	if (!w) return NULL;
	MultiByteToWideChar(CP_UTF8, 0, s, -1, w, n);
	return w;
}

static char *bazic_wide_to_arc_utf8(const wchar_t *w) {
	if (!w) return bazic_arc_strdup("");
	int n = WideCharToMultiByte(CP_UTF8, 0, w, -1, NULL, 0, NULL, NULL);
	if (n <= 0) return bazic_arc_strdup("");
	char *out = (char *)__bazic_rc_alloc_raw((int64_t)n, BAZIC_ARC_STRING);
	WideCharToMultiByte(CP_UTF8, 0, w, -1, out, n, NULL, NULL);
	out[n - 1] = '\0';
	return out;
}

static COLORREF bazic_rgb_to_colorref(int64_t rgb) {
	int r = (int)((rgb >> 16) & 0xFF);
	int g = (int)((rgb >> 8) & 0xFF);
	int b = (int)(rgb & 0xFF);
	return RGB(r, g, b);
}

static BazicGuiSlot *bazic_gui_find(int64_t id) {
	if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS) return NULL;
	return g_gui_slots[id];
}

static BazicGuiSlot *bazic_gui_alloc_slot(int kind, int64_t parent_win_id) {
	if (g_gui_next_id >= BAZIC_GUI_MAX_WIDGETS) return NULL;
	int64_t id = g_gui_next_id++;
	BazicGuiSlot *s = (BazicGuiSlot *)calloc(1, sizeof(BazicGuiSlot));
	if (!s) return NULL;
	s->id = id;
	s->kind = kind;
	s->parent_win_id = parent_win_id;
	g_gui_slots[id] = s;
	return s;
}

static LRESULT CALLBACK bazic_gui_wndproc(HWND hwnd, UINT msg, WPARAM wParam, LPARAM lParam) {
	int64_t win_id = (int64_t)GetWindowLongPtrW(hwnd, GWLP_USERDATA);
	BazicGuiSlot *win = bazic_gui_find(win_id);
	switch (msg) {
	case WM_COMMAND: {
		int ctrl_id = (int)LOWORD(wParam);
		int code = (int)HIWORD(wParam);
		if (code == BN_CLICKED && ctrl_id > 0 && ctrl_id < BAZIC_GUI_MAX_WIDGETS) {
			BazicGuiSlot *btn = g_gui_slots[ctrl_id];
			if (btn && btn->kind == 3 && btn->cb_fn) {
				btn->cb_fn(btn->cb_env);
			}
		}
		return 0;
	}
	case WM_SIZE: {
		if (win && win->resize_fn && wParam != SIZE_MINIMIZED) {
			int64_t cw = (int64_t)(LOWORD(lParam));
			int64_t ch = (int64_t)(HIWORD(lParam));
			if (cw > 0 && ch > 0) {
				win->resize_fn(win->resize_env, cw, ch);
			}
		}
		return 0;
	}
	case WM_TIMER: {
		BazicGuiSlot *t = bazic_gui_find((int64_t)wParam);
		if (t && t->kind == 10 && t->cb_fn) {
			t->cb_fn(t->cb_env);
		}
		return 0;
	}
	case WM_ERASEBKGND: {
		if (win && win->dark_mode && g_gui_dark_bg_brush) {
			RECT rc;
			GetClientRect(hwnd, &rc);
			FillRect((HDC)wParam, &rc, g_gui_dark_bg_brush);
			return 1;
		}
		return DefWindowProcW(hwnd, msg, wParam, lParam);
	}
	case WM_CTLCOLORSTATIC:
	case WM_CTLCOLORBTN: {
		if (win && win->dark_mode && g_gui_dark_bg_brush) {
			HDC hdc = (HDC)wParam;
			SetTextColor(hdc, RGB(241, 245, 249));
			SetBkColor(hdc, RGB(15, 23, 42));
			return (LRESULT)g_gui_dark_bg_brush;
		}
		return DefWindowProcW(hwnd, msg, wParam, lParam);
	}
	case WM_CTLCOLOREDIT:
	case WM_CTLCOLORLISTBOX: {
		if (win && win->dark_mode && g_gui_dark_ctrl_brush) {
			HDC hdc = (HDC)wParam;
			SetTextColor(hdc, RGB(241, 245, 249));
			SetBkColor(hdc, RGB(30, 41, 59));
			return (LRESULT)g_gui_dark_ctrl_brush;
		}
		return DefWindowProcW(hwnd, msg, wParam, lParam);
	}
	case WM_DESTROY: {
		if (g_gui_open_windows > 0) g_gui_open_windows--;
		if (g_gui_open_windows <= 0) {
			PostQuitMessage(0);
		}
		return 0;
	}
	default:
		return DefWindowProcW(hwnd, msg, wParam, lParam);
	}
}

static LRESULT CALLBACK bazic_gui_canvas_proc(HWND hwnd, UINT msg, WPARAM wParam, LPARAM lParam) {
	if (msg == WM_PAINT) {
		PAINTSTRUCT ps;
		HDC hdc = BeginPaint(hwnd, &ps);
		int64_t id = (int64_t)GetWindowLongPtrW(hwnd, GWLP_USERDATA);
		BazicGuiSlot *s = bazic_gui_find(id);
		if (s && s->mem_dc) {
			BitBlt(hdc, 0, 0, s->cw, s->ch, s->mem_dc, 0, 0, SRCCOPY);
		}
		EndPaint(hwnd, &ps);
		return 0;
	}
	return DefWindowProcW(hwnd, msg, wParam, lParam);
}

static void bazic_gui_ensure_init(void) {
	if (g_gui_initialized) return;
	g_gui_initialized = 1;
	SetProcessDPIAware();
	INITCOMMONCONTROLSEX icc;
	icc.dwSize = sizeof(icc);
	icc.dwICC = ICC_PROGRESS_CLASS | ICC_STANDARD_CLASSES;
	InitCommonControlsEx(&icc);

	HINSTANCE hinst = GetModuleHandleW(NULL);
	WNDCLASSEXW wc;
	memset(&wc, 0, sizeof(wc));
	wc.cbSize = sizeof(wc);
	wc.style = CS_HREDRAW | CS_VREDRAW;
	wc.lpfnWndProc = bazic_gui_wndproc;
	wc.hInstance = hinst;
	wc.hCursor = LoadCursorW(NULL, (LPCWSTR)IDC_ARROW);
	wc.hbrBackground = (HBRUSH)(COLOR_WINDOW + 1);
	wc.lpszClassName = L"BazicNativeWindow";
	RegisterClassExW(&wc);

	WNDCLASSEXW cc;
	memset(&cc, 0, sizeof(cc));
	cc.cbSize = sizeof(cc);
	cc.style = CS_HREDRAW | CS_VREDRAW;
	cc.lpfnWndProc = bazic_gui_canvas_proc;
	cc.hInstance = hinst;
	cc.hCursor = LoadCursorW(NULL, (LPCWSTR)IDC_ARROW);
	cc.lpszClassName = L"BazicNativeCanvas";
	RegisterClassExW(&cc);

	g_gui_font = CreateFontW(
		-15, 0, 0, 0, FW_NORMAL, FALSE, FALSE, FALSE,
		DEFAULT_CHARSET, OUT_DEFAULT_PRECIS, CLIP_DEFAULT_PRECIS,
		CLEARTYPE_QUALITY, DEFAULT_PITCH | FF_SWISS, L"Segoe UI");
	g_gui_dark_bg_brush = CreateSolidBrush(RGB(15, 23, 42));
	g_gui_dark_ctrl_brush = CreateSolidBrush(RGB(30, 41, 59));
}

static void bazic_gui_apply_font(HWND hwnd) {
	if (hwnd && g_gui_font) {
		SendMessageW(hwnd, WM_SETFONT, (WPARAM)g_gui_font, TRUE);
	}
}

int64_t __std_gui_window(char *title, int64_t width, int64_t height) {
	bazic_gui_ensure_init();
	BazicGuiSlot *s = bazic_gui_alloc_slot(1, 0);
	if (!s) return 0;
	wchar_t *wt = bazic_utf8_to_wide(title ? title : "Bazic App");
	HWND hwnd = CreateWindowExW(
		0, L"BazicNativeWindow", wt ? wt : L"Bazic App",
		WS_OVERLAPPEDWINDOW,
		CW_USEDEFAULT, CW_USEDEFAULT, (int)width, (int)height,
		NULL, NULL, GetModuleHandleW(NULL), NULL);
	free(wt);
	if (!hwnd) {
		g_gui_slots[s->id] = NULL;
		free(s);
		return 0;
	}
	s->hwnd = hwnd;
	SetWindowLongPtrW(hwnd, GWLP_USERDATA, (LONG_PTR)s->id);
	g_gui_open_windows++;
	return s->id;
}

bool __std_gui_show(int64_t win_id) {
	BazicGuiSlot *s = bazic_gui_find(win_id);
	if (!s || !s->hwnd) return false;
	ShowWindow(s->hwnd, SW_SHOW);
	UpdateWindow(s->hwnd);
	return true;
}

bool __std_gui_close(int64_t win_id) {
	BazicGuiSlot *s = bazic_gui_find(win_id);
	if (!s) return false;
	for (int64_t i = 1; i < g_gui_next_id; i++) {
		BazicGuiSlot *ch = g_gui_slots[i];
		if (ch && ch->parent_win_id == win_id) {
			if (ch->kind == 10 && s->hwnd) {
				KillTimer(s->hwnd, (UINT_PTR)ch->id);
			}
			if (ch->cb_env) {
				__bazic_rc_release(ch->cb_env);
				ch->cb_env = NULL;
			}
			if (ch->mem_bmp) DeleteObject(ch->mem_bmp);
			if (ch->mem_dc) DeleteDC(ch->mem_dc);
			g_gui_slots[i] = NULL;
			free(ch);
		}
	}
	if (s->resize_env) {
		__bazic_rc_release(s->resize_env);
		s->resize_env = NULL;
	}
	HWND hwnd = s->hwnd;
	if (hwnd) {
		SetWindowLongPtrW(hwnd, GWLP_USERDATA, 0);
	}
	g_gui_slots[win_id] = NULL;
	free(s);
	if (hwnd) {
		DestroyWindow(hwnd);
	}
	return true;
}

bool __std_gui_set_title(int64_t win_id, char *title) {
	BazicGuiSlot *s = bazic_gui_find(win_id);
	if (!s || !s->hwnd) return false;
	wchar_t *wt = bazic_utf8_to_wide(title ? title : "");
	BOOL ok = SetWindowTextW(s->hwnd, wt ? wt : L"");
	free(wt);
	return ok != 0;
}

int64_t __std_gui_label(int64_t win_id, char *text, int64_t x, int64_t y, int64_t w, int64_t h) {
	BazicGuiSlot *win = bazic_gui_find(win_id);
	if (!win || !win->hwnd) return 0;
	BazicGuiSlot *s = bazic_gui_alloc_slot(2, win_id);
	if (!s) return 0;
	wchar_t *wt = bazic_utf8_to_wide(text ? text : "");
	s->hwnd = CreateWindowExW(0, L"STATIC", wt ? wt : L"", WS_CHILD | WS_VISIBLE | SS_LEFT,
		(int)x, (int)y, (int)w, (int)h, win->hwnd, (HMENU)(intptr_t)s->id, GetModuleHandleW(NULL), NULL);
	free(wt);
	bazic_gui_apply_font(s->hwnd);
	return s->id;
}

int64_t __std_gui_button(int64_t win_id, char *label, int64_t x, int64_t y, int64_t w, int64_t h, BazicGuiClickFn fn, void *env) {
	BazicGuiSlot *win = bazic_gui_find(win_id);
	if (!win || !win->hwnd) return 0;
	BazicGuiSlot *s = bazic_gui_alloc_slot(3, win_id);
	if (!s) return 0;
	s->cb_fn = fn;
	s->cb_env = env;
	if (env) __bazic_rc_retain(env);
	wchar_t *wt = bazic_utf8_to_wide(label ? label : "Button");
	s->hwnd = CreateWindowExW(0, L"BUTTON", wt ? wt : L"Button", WS_CHILD | WS_VISIBLE | BS_PUSHBUTTON | WS_TABSTOP,
		(int)x, (int)y, (int)w, (int)h, win->hwnd, (HMENU)(intptr_t)s->id, GetModuleHandleW(NULL), NULL);
	free(wt);
	bazic_gui_apply_font(s->hwnd);
	return s->id;
}

int64_t __std_gui_input(int64_t win_id, char *placeholder, int64_t x, int64_t y, int64_t w, int64_t h) {
	BazicGuiSlot *win = bazic_gui_find(win_id);
	if (!win || !win->hwnd) return 0;
	BazicGuiSlot *s = bazic_gui_alloc_slot(4, win_id);
	if (!s) return 0;
	s->hwnd = CreateWindowExW(WS_EX_CLIENTEDGE, L"EDIT", L"", WS_CHILD | WS_VISIBLE | WS_TABSTOP | ES_AUTOHSCROLL,
		(int)x, (int)y, (int)w, (int)h, win->hwnd, (HMENU)(intptr_t)s->id, GetModuleHandleW(NULL), NULL);
	bazic_gui_apply_font(s->hwnd);
	if (placeholder && placeholder[0] != '\0') {
		wchar_t *wp = bazic_utf8_to_wide(placeholder);
		if (wp) {
			SendMessageW(s->hwnd, 0x1501 /* EM_SETCUEBANNER */, FALSE, (LPARAM)wp);
			free(wp);
		}
	}
	return s->id;
}

int64_t __std_gui_textarea(int64_t win_id, int64_t x, int64_t y, int64_t w, int64_t h) {
	BazicGuiSlot *win = bazic_gui_find(win_id);
	if (!win || !win->hwnd) return 0;
	BazicGuiSlot *s = bazic_gui_alloc_slot(5, win_id);
	if (!s) return 0;
	s->hwnd = CreateWindowExW(WS_EX_CLIENTEDGE, L"EDIT", L"",
		WS_CHILD | WS_VISIBLE | WS_TABSTOP | WS_VSCROLL | ES_MULTILINE | ES_AUTOVSCROLL | ES_WANTRETURN,
		(int)x, (int)y, (int)w, (int)h, win->hwnd, (HMENU)(intptr_t)s->id, GetModuleHandleW(NULL), NULL);
	bazic_gui_apply_font(s->hwnd);
	return s->id;
}

int64_t __std_gui_checkbox(int64_t win_id, char *label, int64_t x, int64_t y, int64_t w, int64_t h, bool checked) {
	BazicGuiSlot *win = bazic_gui_find(win_id);
	if (!win || !win->hwnd) return 0;
	BazicGuiSlot *s = bazic_gui_alloc_slot(6, win_id);
	if (!s) return 0;
	wchar_t *wt = bazic_utf8_to_wide(label ? label : "");
	s->hwnd = CreateWindowExW(0, L"BUTTON", wt ? wt : L"", WS_CHILD | WS_VISIBLE | WS_TABSTOP | BS_AUTOCHECKBOX,
		(int)x, (int)y, (int)w, (int)h, win->hwnd, (HMENU)(intptr_t)s->id, GetModuleHandleW(NULL), NULL);
	free(wt);
	bazic_gui_apply_font(s->hwnd);
	if (checked) {
		SendMessageW(s->hwnd, BM_SETCHECK, BST_CHECKED, 0);
	}
	return s->id;
}

int64_t __std_gui_listbox(int64_t win_id, int64_t x, int64_t y, int64_t w, int64_t h) {
	BazicGuiSlot *win = bazic_gui_find(win_id);
	if (!win || !win->hwnd) return 0;
	BazicGuiSlot *s = bazic_gui_alloc_slot(7, win_id);
	if (!s) return 0;
	s->hwnd = CreateWindowExW(WS_EX_CLIENTEDGE, L"LISTBOX", L"",
		WS_CHILD | WS_VISIBLE | WS_TABSTOP | WS_VSCROLL | LBS_NOTIFY,
		(int)x, (int)y, (int)w, (int)h, win->hwnd, (HMENU)(intptr_t)s->id, GetModuleHandleW(NULL), NULL);
	bazic_gui_apply_font(s->hwnd);
	return s->id;
}

bool __std_gui_listbox_add(int64_t widget_id, char *item) {
	BazicGuiSlot *s = bazic_gui_find(widget_id);
	if (!s || !s->hwnd) return false;
	wchar_t *wi = bazic_utf8_to_wide(item ? item : "");
	LRESULT idx = SendMessageW(s->hwnd, LB_ADDSTRING, 0, (LPARAM)(wi ? wi : L""));
	free(wi);
	if (idx == 0) {
		SendMessageW(s->hwnd, LB_SETCURSEL, 0, 0);
	}
	return idx != LB_ERR;
}

char *__std_gui_listbox_selected(int64_t widget_id) {
	BazicGuiSlot *s = bazic_gui_find(widget_id);
	if (!s || !s->hwnd) return bazic_arc_strdup("");
	LRESULT sel = SendMessageW(s->hwnd, LB_GETCURSEL, 0, 0);
	if (sel == LB_ERR) return bazic_arc_strdup("");
	LRESULT len = SendMessageW(s->hwnd, LB_GETTEXTLEN, (WPARAM)sel, 0);
	if (len <= 0) return bazic_arc_strdup("");
	wchar_t *buf = (wchar_t *)calloc((size_t)(len + 2), sizeof(wchar_t));
	if (!buf) return bazic_arc_strdup("");
	SendMessageW(s->hwnd, LB_GETTEXT, (WPARAM)sel, (LPARAM)buf);
	char *out = bazic_wide_to_arc_utf8(buf);
	free(buf);
	return out;
}

int64_t __std_gui_progress(int64_t win_id, int64_t x, int64_t y, int64_t w, int64_t h) {
	BazicGuiSlot *win = bazic_gui_find(win_id);
	if (!win || !win->hwnd) return 0;
	BazicGuiSlot *s = bazic_gui_alloc_slot(8, win_id);
	if (!s) return 0;
	s->hwnd = CreateWindowExW(0, PROGRESS_CLASSW, L"", WS_CHILD | WS_VISIBLE,
		(int)x, (int)y, (int)w, (int)h, win->hwnd, (HMENU)(intptr_t)s->id, GetModuleHandleW(NULL), NULL);
	SendMessageW(s->hwnd, PBM_SETRANGE, 0, MAKELPARAM(0, 100));
	return s->id;
}

bool __std_gui_progress_set(int64_t widget_id, int64_t pct) {
	BazicGuiSlot *s = bazic_gui_find(widget_id);
	if (!s || !s->hwnd) return false;
	if (pct < 0) pct = 0;
	if (pct > 100) pct = 100;
	SendMessageW(s->hwnd, PBM_SETPOS, (WPARAM)pct, 0);
	return true;
}

char *__std_gui_get_text(int64_t widget_id) {
	BazicGuiSlot *s = bazic_gui_find(widget_id);
	if (!s || !s->hwnd) return bazic_arc_strdup("");
	int len = GetWindowTextLengthW(s->hwnd);
	if (len <= 0) return bazic_arc_strdup("");
	wchar_t *buf = (wchar_t *)calloc((size_t)(len + 2), sizeof(wchar_t));
	if (!buf) return bazic_arc_strdup("");
	GetWindowTextW(s->hwnd, buf, len + 1);
	char *out = bazic_wide_to_arc_utf8(buf);
	free(buf);
	return out;
}

bool __std_gui_set_text(int64_t widget_id, char *text) {
	BazicGuiSlot *s = bazic_gui_find(widget_id);
	if (!s || !s->hwnd) return false;
	wchar_t *wt = bazic_utf8_to_wide(text ? text : "");
	BOOL ok = SetWindowTextW(s->hwnd, wt ? wt : L"");
	free(wt);
	return ok != 0;
}

bool __std_gui_get_checked(int64_t widget_id) {
	BazicGuiSlot *s = bazic_gui_find(widget_id);
	if (!s || !s->hwnd) return false;
	return SendMessageW(s->hwnd, BM_GETCHECK, 0, 0) == BST_CHECKED;
}

bool __std_gui_set_checked(int64_t widget_id, bool checked) {
	BazicGuiSlot *s = bazic_gui_find(widget_id);
	if (!s || !s->hwnd) return false;
	SendMessageW(s->hwnd, BM_SETCHECK, checked ? BST_CHECKED : BST_UNCHECKED, 0);
	return true;
}

int64_t __std_gui_canvas(int64_t win_id, int64_t x, int64_t y, int64_t w, int64_t h) {
	BazicGuiSlot *win = bazic_gui_find(win_id);
	if (!win || !win->hwnd) return 0;
	BazicGuiSlot *s = bazic_gui_alloc_slot(9, win_id);
	if (!s) return 0;
	s->cw = (w > 0) ? (int)w : 1;
	s->ch = (h > 0) ? (int)h : 1;
	s->hwnd = CreateWindowExW(WS_EX_CLIENTEDGE, L"BazicNativeCanvas", L"", WS_CHILD | WS_VISIBLE,
		(int)x, (int)y, s->cw, s->ch, win->hwnd, (HMENU)(intptr_t)s->id, GetModuleHandleW(NULL), NULL);
	SetWindowLongPtrW(s->hwnd, GWLP_USERDATA, (LONG_PTR)s->id);
	HDC screen = GetDC(s->hwnd);
	s->mem_dc = CreateCompatibleDC(screen);
	s->mem_bmp = CreateCompatibleBitmap(screen, s->cw, s->ch);
	SelectObject(s->mem_dc, s->mem_bmp);
	ReleaseDC(s->hwnd, screen);
	if (g_gui_font) SelectObject(s->mem_dc, g_gui_font);
	RECT rc = { 0, 0, s->cw, s->ch };
	HBRUSH br = CreateSolidBrush(RGB(15, 23, 42));
	FillRect(s->mem_dc, &rc, br);
	DeleteObject(br);
	return s->id;
}

bool __std_gui_canvas_clear(int64_t id, int64_t rgb) {
	BazicGuiSlot *s = bazic_gui_find(id);
	if (!s || !s->mem_dc) return false;
	RECT rc = { 0, 0, s->cw, s->ch };
	HBRUSH br = CreateSolidBrush(bazic_rgb_to_colorref(rgb));
	FillRect(s->mem_dc, &rc, br);
	DeleteObject(br);
	InvalidateRect(s->hwnd, NULL, FALSE);
	return true;
}

bool __std_gui_canvas_rect(int64_t id, int64_t x, int64_t y, int64_t w, int64_t h, int64_t rgb) {
	BazicGuiSlot *s = bazic_gui_find(id);
	if (!s || !s->mem_dc) return false;
	RECT rc = { (LONG)x, (LONG)y, (LONG)(x + w), (LONG)(y + h) };
	HBRUSH br = CreateSolidBrush(bazic_rgb_to_colorref(rgb));
	FillRect(s->mem_dc, &rc, br);
	DeleteObject(br);
	InvalidateRect(s->hwnd, NULL, FALSE);
	return true;
}

bool __std_gui_canvas_circle(int64_t id, int64_t cx, int64_t cy, int64_t r, int64_t rgb) {
	BazicGuiSlot *s = bazic_gui_find(id);
	if (!s || !s->mem_dc) return false;
	COLORREF cr = bazic_rgb_to_colorref(rgb);
	HBRUSH br = CreateSolidBrush(cr);
	HPEN pen = CreatePen(PS_SOLID, 1, cr);
	HGDIOBJ old_br = SelectObject(s->mem_dc, br);
	HGDIOBJ old_pen = SelectObject(s->mem_dc, pen);
	Ellipse(s->mem_dc, (int)(cx - r), (int)(cy - r), (int)(cx + r), (int)(cy + r));
	SelectObject(s->mem_dc, old_br);
	SelectObject(s->mem_dc, old_pen);
	DeleteObject(br);
	DeleteObject(pen);
	InvalidateRect(s->hwnd, NULL, FALSE);
	return true;
}

bool __std_gui_canvas_line(int64_t id, int64_t x1, int64_t y1, int64_t x2, int64_t y2, int64_t rgb) {
	BazicGuiSlot *s = bazic_gui_find(id);
	if (!s || !s->mem_dc) return false;
	HPEN pen = CreatePen(PS_SOLID, 2, bazic_rgb_to_colorref(rgb));
	HGDIOBJ old_pen = SelectObject(s->mem_dc, pen);
	MoveToEx(s->mem_dc, (int)x1, (int)y1, NULL);
	LineTo(s->mem_dc, (int)x2, (int)y2);
	SelectObject(s->mem_dc, old_pen);
	DeleteObject(pen);
	InvalidateRect(s->hwnd, NULL, FALSE);
	return true;
}

bool __std_gui_canvas_text(int64_t id, int64_t x, int64_t y, char *text, int64_t rgb) {
	BazicGuiSlot *s = bazic_gui_find(id);
	if (!s || !s->mem_dc) return false;
	wchar_t *wt = bazic_utf8_to_wide(text ? text : "");
	if (!wt) return false;
	SetBkMode(s->mem_dc, TRANSPARENT);
	SetTextColor(s->mem_dc, bazic_rgb_to_colorref(rgb));
	TextOutW(s->mem_dc, (int)x, (int)y, wt, (int)wcslen(wt));
	free(wt);
	InvalidateRect(s->hwnd, NULL, FALSE);
	return true;
}

bool __std_gui_message_box(int64_t win_id, char *title, char *message) {
	BazicGuiSlot *win = bazic_gui_find(win_id);
	HWND owner = (win && win->hwnd) ? win->hwnd : NULL;
	wchar_t *wt = bazic_utf8_to_wide(title ? title : "Bazic");
	wchar_t *wm = bazic_utf8_to_wide(message ? message : "");
	MessageBoxW(owner, wm ? wm : L"", wt ? wt : L"Bazic", MB_OK | MB_ICONINFORMATION);
	free(wt);
	free(wm);
	return true;
}

bool __std_gui_trigger_click(int64_t widget_id) {
	BazicGuiSlot *s = bazic_gui_find(widget_id);
	if (!s || s->kind != 3) return false;
	BazicGuiSlot *win = bazic_gui_find(s->parent_win_id);
	if (win && win->hwnd) {
		SendMessageW(win->hwnd, WM_COMMAND, MAKEWPARAM((WORD)s->id, BN_CLICKED), (LPARAM)s->hwnd);
		return true;
	}
	if (s->cb_fn) {
		s->cb_fn(s->cb_env);
		return true;
	}
	return false;
}

bool __std_gui_poll_events(void) {
	MSG msg;
	while (PeekMessageW(&msg, NULL, 0, 0, PM_REMOVE)) {
		if (msg.message == WM_QUIT) return false;
		TranslateMessage(&msg);
		DispatchMessageW(&msg);
	}
	return true;
}

bool __std_gui_run(void) {
	MSG msg;
	while (GetMessageW(&msg, NULL, 0, 0) > 0) {
		TranslateMessage(&msg);
		DispatchMessageW(&msg);
	}
	return true;
}

bool __std_gui_set_bounds(int64_t id, int64_t x, int64_t y, int64_t w, int64_t h) {
	BazicGuiSlot *s = bazic_gui_find(id);
	if (!s || !s->hwnd) return false;
	if (w < 1) w = 1;
	if (h < 1) h = 1;
	MoveWindow(s->hwnd, (int)x, (int)y, (int)w, (int)h, TRUE);
	if (s->kind == 9 && (s->cw != (int)w || s->ch != (int)h)) {
		s->cw = (int)w;
		s->ch = (int)h;
		if (s->mem_bmp) DeleteObject(s->mem_bmp);
		if (s->mem_dc) DeleteDC(s->mem_dc);
		HDC screen = GetDC(s->hwnd);
		s->mem_dc = CreateCompatibleDC(screen);
		s->mem_bmp = CreateCompatibleBitmap(screen, s->cw, s->ch);
		SelectObject(s->mem_dc, s->mem_bmp);
		ReleaseDC(s->hwnd, screen);
		if (g_gui_font) SelectObject(s->mem_dc, g_gui_font);
		RECT rc = { 0, 0, s->cw, s->ch };
		HBRUSH br = CreateSolidBrush(RGB(15, 23, 42));
		FillRect(s->mem_dc, &rc, br);
		DeleteObject(br);
	}
	return true;
}

typedef HRESULT (WINAPI *BazicDwmSetAttrFn)(HWND, DWORD, LPCVOID, DWORD);
typedef BOOL (WINAPI *BazicFileDialogFn)(LPOPENFILENAMEW);

bool __std_gui_set_dark_mode(int64_t win_id, bool dark) {
	BazicGuiSlot *s = bazic_gui_find(win_id);
	if (!s || !s->hwnd) return false;
	s->dark_mode = dark;
	HMODULE dwm = LoadLibraryA("dwmapi.dll");
	if (dwm) {
		BazicDwmSetAttrFn fn = (BazicDwmSetAttrFn)GetProcAddress(dwm, "DwmSetWindowAttribute");
		BOOL val = dark ? TRUE : FALSE;
		if (fn) {
			fn(s->hwnd, 20 /* DWMWA_USE_IMMERSIVE_DARK_MODE */, &val, sizeof(val));
		}
		FreeLibrary(dwm);
	}
	InvalidateRect(s->hwnd, NULL, TRUE);
	return true;
}

bool __std_gui_on_resize(int64_t win_id, BazicGuiResizeFn fn, void *env) {
	BazicGuiSlot *s = bazic_gui_find(win_id);
	if (!s) return false;
	if (s->resize_env) {
		__bazic_rc_release(s->resize_env);
		s->resize_env = NULL;
	}
	s->resize_fn = fn;
	s->resize_env = env;
	if (env) __bazic_rc_retain(env);
	return true;
}

bool __std_gui_trigger_resize(int64_t win_id, int64_t w, int64_t h) {
	BazicGuiSlot *s = bazic_gui_find(win_id);
	if (!s) return false;
	if (s->resize_fn) {
		s->resize_fn(s->resize_env, w, h);
	}
	return true;
}

int64_t __std_gui_timer(int64_t win_id, int64_t interval_ms, BazicGuiClickFn fn, void *env) {
	BazicGuiSlot *win = bazic_gui_find(win_id);
	if (!win || !win->hwnd) return 0;
	BazicGuiSlot *s = bazic_gui_alloc_slot(10, win_id);
	if (!s) return 0;
	s->cb_fn = fn;
	s->cb_env = env;
	if (env) __bazic_rc_retain(env);
	if (interval_ms < 10) interval_ms = 10;
	SetTimer(win->hwnd, (UINT_PTR)s->id, (UINT)interval_ms, NULL);
	return s->id;
}

bool __std_gui_trigger_timer(int64_t timer_id) {
	BazicGuiSlot *s = bazic_gui_find(timer_id);
	if (!s || s->kind != 10) return false;
	if (s->cb_fn) {
		s->cb_fn(s->cb_env);
	}
	return true;
}

static char *bazic_gui_file_dialog_impl(int64_t win_id, char *title, char *filter, bool is_save) {
	HMODULE dlg = LoadLibraryA("comdlg32.dll");
	if (!dlg) return bazic_arc_strdup("");
	BazicFileDialogFn fn = (BazicFileDialogFn)GetProcAddress(dlg, is_save ? "GetSaveFileNameW" : "GetOpenFileNameW");
	if (!fn) {
		FreeLibrary(dlg);
		return bazic_arc_strdup("");
	}
	BazicGuiSlot *win = bazic_gui_find(win_id);
	wchar_t file_buf[4096];
	file_buf[0] = L'\0';
	wchar_t *wtitle = bazic_utf8_to_wide(title ? title : (is_save ? "Save File" : "Open File"));
	const char *flt = (filter && filter[0] != '\0') ? filter : "All Files (*.*)|*.*";
	wchar_t *wflt_raw = bazic_utf8_to_wide(flt);
	size_t flen = wflt_raw ? wcslen(wflt_raw) : 0;
	wchar_t *wflt = (wchar_t *)calloc(flen + 3, sizeof(wchar_t));
	if (wflt && wflt_raw) {
		for (size_t i = 0; i < flen; i++) {
			wflt[i] = (wflt_raw[i] == L'|') ? L'\0' : wflt_raw[i];
		}
		wflt[flen] = L'\0';
		wflt[flen + 1] = L'\0';
	}
	OPENFILENAMEW ofn;
	memset(&ofn, 0, sizeof(ofn));
	ofn.lStructSize = sizeof(ofn);
	ofn.hwndOwner = (win && win->hwnd) ? win->hwnd : NULL;
	ofn.lpstrFile = file_buf;
	ofn.nMaxFile = (DWORD)(sizeof(file_buf) / sizeof(file_buf[0]));
	ofn.lpstrFilter = wflt ? wflt : L"All Files (*.*)\0*.*\0";
	ofn.nFilterIndex = 1;
	ofn.lpstrTitle = wtitle ? wtitle : L"Select File";
	ofn.Flags = OFN_PATHMUSTEXIST | (is_save ? OFN_OVERWRITEPROMPT : OFN_FILEMUSTEXIST) | OFN_NOCHANGEDIR;
	BOOL ok = fn(&ofn);
	free(wtitle);
	free(wflt_raw);
	free(wflt);
	FreeLibrary(dlg);
	if (!ok) return bazic_arc_strdup("");
	return bazic_wide_to_arc_utf8(file_buf);
}

char *__std_gui_open_file_dialog(int64_t win_id, char *title, char *filter) {
	return bazic_gui_file_dialog_impl(win_id, title, filter, false);
}

char *__std_gui_save_file_dialog(int64_t win_id, char *title, char *filter) {
	return bazic_gui_file_dialog_impl(win_id, title, filter, true);
}

#else

/* POSIX / headless widget-tree fallback (extensible to GTK3/Cocoa) */
#define BAZIC_GUI_MAX_WIDGETS 1024
typedef struct {
	int64_t id;
	int64_t parent_win_id;
	int kind;
	char *text;
	bool checked;
	int64_t progress;
	char *selected_item;
	BazicGuiClickFn cb_fn;
	void *cb_env;
	BazicGuiResizeFn resize_fn;
	void *resize_env;
	bool dark_mode;
} BazicGuiSlot;

static BazicGuiSlot *g_gui_slots[BAZIC_GUI_MAX_WIDGETS];
static int64_t g_gui_next_id = 1;

static BazicGuiSlot *bazic_gui_alloc_posix(int kind, int64_t parent, const char *text) {
	if (g_gui_next_id >= BAZIC_GUI_MAX_WIDGETS) return NULL;
	int64_t id = g_gui_next_id++;
	BazicGuiSlot *s = (BazicGuiSlot *)calloc(1, sizeof(BazicGuiSlot));
	if (!s) return NULL;
	s->id = id;
	s->kind = kind;
	s->parent_win_id = parent;
	s->text = bazic_strdup(text ? text : "");
	g_gui_slots[id] = s;
	return s;
}

int64_t __std_gui_window(char *title, int64_t w, int64_t h) { (void)w; (void)h; BazicGuiSlot *s = bazic_gui_alloc_posix(1, 0, title); return s ? s->id : 0; }
bool __std_gui_show(int64_t id) { return id > 0 && id < BAZIC_GUI_MAX_WIDGETS && g_gui_slots[id] != NULL; }
bool __std_gui_close(int64_t id) {
	if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id]) return false;
	for (int64_t i = 1; i < g_gui_next_id; i++) {
		BazicGuiSlot *c = g_gui_slots[i];
		if (c && (c->id == id || c->parent_win_id == id)) {
			if (c->cb_env) __bazic_rc_release(c->cb_env);
			if (c->resize_env) __bazic_rc_release(c->resize_env);
			free(c->text);
			free(c->selected_item);
			g_gui_slots[i] = NULL;
			free(c);
		}
	}
	return true;
}
bool __std_gui_set_text(int64_t id, char *text);
bool __std_gui_set_title(int64_t id, char *title) { return __std_gui_set_text(id, title); }
int64_t __std_gui_label(int64_t win, char *t, int64_t x, int64_t y, int64_t w, int64_t h) { (void)x;(void)y;(void)w;(void)h; BazicGuiSlot *s = bazic_gui_alloc_posix(2, win, t); return s ? s->id : 0; }
int64_t __std_gui_button(int64_t win, char *l, int64_t x, int64_t y, int64_t w, int64_t h, BazicGuiClickFn fn, void *env) {
	(void)x;(void)y;(void)w;(void)h;
	BazicGuiSlot *s = bazic_gui_alloc_posix(3, win, l);
	if (!s) return 0;
	s->cb_fn = fn;
	s->cb_env = env;
	if (env) __bazic_rc_retain(env);
	return s->id;
}
int64_t __std_gui_input(int64_t win, char *p, int64_t x, int64_t y, int64_t w, int64_t h) { (void)p;(void)x;(void)y;(void)w;(void)h; BazicGuiSlot *s = bazic_gui_alloc_posix(4, win, ""); return s ? s->id : 0; }
int64_t __std_gui_textarea(int64_t win, int64_t x, int64_t y, int64_t w, int64_t h) { (void)x;(void)y;(void)w;(void)h; BazicGuiSlot *s = bazic_gui_alloc_posix(5, win, ""); return s ? s->id : 0; }
int64_t __std_gui_checkbox(int64_t win, char *l, int64_t x, int64_t y, int64_t w, int64_t h, bool checked) { (void)x;(void)y;(void)w;(void)h; BazicGuiSlot *s = bazic_gui_alloc_posix(6, win, l); if (!s) return 0; s->checked = checked; return s->id; }
int64_t __std_gui_listbox(int64_t win, int64_t x, int64_t y, int64_t w, int64_t h) { (void)x;(void)y;(void)w;(void)h; BazicGuiSlot *s = bazic_gui_alloc_posix(7, win, ""); return s ? s->id : 0; }
bool __std_gui_listbox_add(int64_t id, char *item) {
	if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id]) return false;
	if (!g_gui_slots[id]->selected_item) g_gui_slots[id]->selected_item = bazic_strdup(item ? item : "");
	return true;
}
char *__std_gui_listbox_selected(int64_t id) {
	if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id] || !g_gui_slots[id]->selected_item) return bazic_arc_strdup("");
	return bazic_arc_strdup(g_gui_slots[id]->selected_item);
}
int64_t __std_gui_progress(int64_t win, int64_t x, int64_t y, int64_t w, int64_t h) { (void)x;(void)y;(void)w;(void)h; BazicGuiSlot *s = bazic_gui_alloc_posix(8, win, ""); return s ? s->id : 0; }
bool __std_gui_progress_set(int64_t id, int64_t pct) { if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id]) return false; g_gui_slots[id]->progress = pct; return true; }
char *__std_gui_get_text(int64_t id) { if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id]) return bazic_arc_strdup(""); return bazic_arc_strdup(g_gui_slots[id]->text); }
bool __std_gui_set_text(int64_t id, char *text) { if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id]) return false; free(g_gui_slots[id]->text); g_gui_slots[id]->text = bazic_strdup(text ? text : ""); return true; }
bool __std_gui_get_checked(int64_t id) { return (id > 0 && id < BAZIC_GUI_MAX_WIDGETS && g_gui_slots[id]) ? g_gui_slots[id]->checked : false; }
bool __std_gui_set_checked(int64_t id, bool checked) { if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id]) return false; g_gui_slots[id]->checked = checked; return true; }
int64_t __std_gui_canvas(int64_t win, int64_t x, int64_t y, int64_t w, int64_t h) { (void)x;(void)y;(void)w;(void)h; BazicGuiSlot *s = bazic_gui_alloc_posix(9, win, ""); return s ? s->id : 0; }
bool __std_gui_canvas_clear(int64_t id, int64_t rgb) { (void)rgb; return id > 0 && id < BAZIC_GUI_MAX_WIDGETS && g_gui_slots[id] != NULL; }
bool __std_gui_canvas_rect(int64_t id, int64_t x, int64_t y, int64_t w, int64_t h, int64_t rgb) { (void)x;(void)y;(void)w;(void)h;(void)rgb; return __std_gui_canvas_clear(id, 0); }
bool __std_gui_canvas_circle(int64_t id, int64_t cx, int64_t cy, int64_t r, int64_t rgb) { (void)cx;(void)cy;(void)r;(void)rgb; return __std_gui_canvas_clear(id, 0); }
bool __std_gui_canvas_line(int64_t id, int64_t x1, int64_t y1, int64_t x2, int64_t y2, int64_t rgb) { (void)x1;(void)y1;(void)x2;(void)y2;(void)rgb; return __std_gui_canvas_clear(id, 0); }
bool __std_gui_canvas_text(int64_t id, int64_t x, int64_t y, char *t, int64_t rgb) { (void)x;(void)y;(void)t;(void)rgb; return __std_gui_canvas_clear(id, 0); }
bool __std_gui_message_box(int64_t win, char *t, char *m) { (void)win;(void)t;(void)m; return true; }
bool __std_gui_trigger_click(int64_t id) {
	if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id]) return false;
	if (g_gui_slots[id]->cb_fn) g_gui_slots[id]->cb_fn(g_gui_slots[id]->cb_env);
	return true;
}
bool __std_gui_poll_events(void) { return true; }
bool __std_gui_run(void) { return true; }
bool __std_gui_set_bounds(int64_t id, int64_t x, int64_t y, int64_t w, int64_t h) { (void)x;(void)y;(void)w;(void)h; return id > 0 && id < BAZIC_GUI_MAX_WIDGETS && g_gui_slots[id] != NULL; }
bool __std_gui_set_dark_mode(int64_t id, bool dark) {
	if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id]) return false;
	g_gui_slots[id]->dark_mode = dark;
	return true;
}
bool __std_gui_on_resize(int64_t id, BazicGuiResizeFn fn, void *env) {
	if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id]) return false;
	if (g_gui_slots[id]->resize_env) __bazic_rc_release(g_gui_slots[id]->resize_env);
	g_gui_slots[id]->resize_fn = fn;
	g_gui_slots[id]->resize_env = env;
	if (env) __bazic_rc_retain(env);
	return true;
}
bool __std_gui_trigger_resize(int64_t id, int64_t w, int64_t h) {
	if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id]) return false;
	if (g_gui_slots[id]->resize_fn) g_gui_slots[id]->resize_fn(g_gui_slots[id]->resize_env, w, h);
	return true;
}
int64_t __std_gui_timer(int64_t win, int64_t interval_ms, BazicGuiClickFn fn, void *env) {
	(void)interval_ms;
	if (win <= 0 || win >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[win]) return 0;
	BazicGuiSlot *s = bazic_gui_alloc_posix(10, win, "");
	if (!s) return 0;
	s->cb_fn = fn;
	s->cb_env = env;
	if (env) __bazic_rc_retain(env);
	return s->id;
}
bool __std_gui_trigger_timer(int64_t id) {
	if (id <= 0 || id >= BAZIC_GUI_MAX_WIDGETS || !g_gui_slots[id]) return false;
	if (g_gui_slots[id]->cb_fn) g_gui_slots[id]->cb_fn(g_gui_slots[id]->cb_env);
	return true;
}
char *__std_gui_open_file_dialog(int64_t win, char *title, char *filter) { (void)win;(void)title;(void)filter; return bazic_arc_strdup(""); }
char *__std_gui_save_file_dialog(int64_t win, char *title, char *filter) { (void)win;(void)title;(void)filter; return bazic_arc_strdup(""); }

#endif
#endif /* !BAZIC_RT_CORE_ONLY (Net/Proc/Regex/Gzip/WS/GUI) */

int64_t __std_str_index_of(char *s, char *needle) {
	if (!s || !needle) return -1;
	if (needle[0] == '\0') return 0;
	char *p = strstr(s, needle);
	if (!p) return -1;
	return (int64_t)(p - s);
}

char *__std_str_slice(char *s, int64_t start, int64_t length) {
	if (!s || length <= 0) return bazic_arc_strdup("");
	int64_t n = (int64_t)strlen(s);
	if (start < 0) start = 0;
	if (start >= n) return bazic_arc_strdup("");
	int64_t take = length;
	if (start + take > n) take = n - start;
	return bazic_arc_strndup(s + start, (size_t)take);
}

/* ===== Native PostgreSQL Wire-Protocol v3.0 Client (zero external drivers) ===== */
#ifndef BAZIC_RT_CORE_ONLY

#define BAZIC_PG_MAX_CONNS 256
static bazic_socket_t g_pg_conns[BAZIC_PG_MAX_CONNS];
static bool g_pg_used[BAZIC_PG_MAX_CONNS];

static void bazic_pg_put_u32(uint8_t *p, uint32_t v) {
	p[0] = (uint8_t)((v >> 24) & 0xFF);
	p[1] = (uint8_t)((v >> 16) & 0xFF);
	p[2] = (uint8_t)((v >> 8) & 0xFF);
	p[3] = (uint8_t)(v & 0xFF);
}

static int32_t bazic_pg_get_i32(const uint8_t *p) {
	uint32_t u = ((uint32_t)p[0] << 24) | ((uint32_t)p[1] << 16) | ((uint32_t)p[2] << 8) | (uint32_t)p[3];
	return (int32_t)u;
}

static int16_t bazic_pg_get_i16(const uint8_t *p) {
	uint16_t u = (uint16_t)(((uint16_t)p[0] << 8) | (uint16_t)p[1]);
	return (int16_t)u;
}

static bool bazic_pg_read_msg(bazic_socket_t sock, uint8_t *out_type, uint8_t **out_buf, int32_t *out_len) {
	uint8_t hdr[5];
	if (!bazic_sock_recv_exact(sock, hdr, 5)) return false;
	*out_type = hdr[0];
	int32_t mlen = bazic_pg_get_i32(hdr + 1) - 4;
	if (mlen < 0 || mlen > 64 * 1024 * 1024) return false;
	uint8_t *buf = (uint8_t *)malloc((size_t)(mlen > 0 ? mlen : 1));
	if (!buf) return false;
	if (mlen > 0 && !bazic_sock_recv_exact(sock, buf, (size_t)mlen)) {
		free(buf);
		return false;
	}
	*out_buf = buf;
	*out_len = mlen;
	return true;
}

static void bazic_pg_buf_append(char **buf, size_t *len, size_t *cap, const char *s, size_t n) {
	if (*len + n + 1 > *cap) {
		size_t ncap = (*cap == 0) ? 256 : (*cap * 2);
		while (ncap < *len + n + 1) ncap *= 2;
		char *nb = (char *)realloc(*buf, ncap);
		if (!nb) return;
		*buf = nb;
		*cap = ncap;
	}
	memcpy(*buf + *len, s, n);
	*len += n;
	(*buf)[*len] = '\0';
}

static void bazic_pg_buf_append_json_str(char **buf, size_t *len, size_t *cap, const char *s, size_t n) {
	bazic_pg_buf_append(buf, len, cap, "\"", 1);
	for (size_t i = 0; i < n; i++) {
		unsigned char c = (unsigned char)s[i];
		if (c == '"') bazic_pg_buf_append(buf, len, cap, "\\\"", 2);
		else if (c == '\\') bazic_pg_buf_append(buf, len, cap, "\\\\", 2);
		else if (c == '\n') bazic_pg_buf_append(buf, len, cap, "\\n", 2);
		else if (c == '\r') bazic_pg_buf_append(buf, len, cap, "\\r", 2);
		else if (c == '\t') bazic_pg_buf_append(buf, len, cap, "\\t", 2);
		else bazic_pg_buf_append(buf, len, cap, (const char *)&c, 1);
	}
	bazic_pg_buf_append(buf, len, cap, "\"", 1);
}

static char *bazic_pg_parse_error(const uint8_t *pl, int32_t plen) {
	int32_t i = 0;
	while (i < plen) {
		uint8_t code = pl[i++];
		if (code == 0) break;
		int32_t start = i;
		while (i < plen && pl[i] != 0) i++;
		if (code == 'M') {
			return bazic_strndup((const char *)(pl + start), (size_t)(i - start));
		}
		i++;
	}
	return bazic_strdup("postgres error");
}

Result_int_Error __std_pg_connect(char *addr, char *user, char *password, char *database) {
	bazic_net_ensure_wsa();
	const char *u = user ? user : "postgres";
	const char *pw = password ? password : "";
	const char *db = database ? database : "";
	char host[256], port[32];
	if (!bazic_parse_host_port(addr ? addr : "127.0.0.1:5432", host, sizeof(host), port, sizeof(port))) {
		return err_int("pg_connect: invalid address");
	}
	struct addrinfo hints, *res = NULL;
	memset(&hints, 0, sizeof(hints));
	hints.ai_family = AF_UNSPEC;
	hints.ai_socktype = SOCK_STREAM;
	if (getaddrinfo(host, port, &hints, &res) != 0 || !res) {
		return err_int("pg_connect: resolve failed");
	}
	bazic_socket_t sock = BAZIC_INVALID_SOCK;
	for (struct addrinfo *p = res; p; p = p->ai_next) {
		sock = socket(p->ai_family, p->ai_socktype, p->ai_protocol);
		if (sock == BAZIC_INVALID_SOCK) continue;
		if (connect(sock, p->ai_addr, (int)p->ai_addrlen) == 0) break;
		bazic_sock_close_raw(sock);
		sock = BAZIC_INVALID_SOCK;
	}
	freeaddrinfo(res);
	if (sock == BAZIC_INVALID_SOCK) return err_int("pg_connect: connect failed");
	bazic_sync_ensure_init();

	size_t ulen = strlen(u);
	size_t dblen = strlen(db);
	size_t body_len = 4 + 5 + ulen + 1 + (dblen > 0 ? (9 + dblen + 1) : 0) + 1;
	uint8_t *pkt = (uint8_t *)malloc(4 + body_len);
	if (!pkt) { bazic_sock_close_raw(sock); return err_int("pg_connect: oom"); }
	bazic_pg_put_u32(pkt, (uint32_t)(4 + body_len));
	bazic_pg_put_u32(pkt + 4, 196608u);
	size_t off = 8;
	memcpy(pkt + off, "user", 5); off += 5;
	memcpy(pkt + off, u, ulen + 1); off += ulen + 1;
	if (dblen > 0) {
		memcpy(pkt + off, "database", 9); off += 9;
		memcpy(pkt + off, db, dblen + 1); off += dblen + 1;
	}
	pkt[off++] = 0;
	bool sent = bazic_sock_send_all(sock, pkt, off);
	free(pkt);
	if (!sent) { bazic_sock_close_raw(sock); return err_int("pg_connect: startup write failed"); }

	for (;;) {
		uint8_t mt = 0;
		uint8_t *pl = NULL;
		int32_t plen = 0;
		if (!bazic_pg_read_msg(sock, &mt, &pl, &plen)) {
			bazic_sock_close_raw(sock);
			return err_int("pg_connect: connection closed during handshake");
		}
		if (mt == 'R' && plen >= 4) {
			int32_t at = bazic_pg_get_i32(pl);
			free(pl);
			if (at == 3) {
				size_t pwlen = strlen(pw);
				uint8_t *pm = (uint8_t *)malloc(5 + pwlen + 1);
				pm[0] = 'p';
				bazic_pg_put_u32(pm + 1, (uint32_t)(4 + pwlen + 1));
				memcpy(pm + 5, pw, pwlen + 1);
				bool ok = bazic_sock_send_all(sock, pm, 5 + pwlen + 1);
				free(pm);
				if (!ok) { bazic_sock_close_raw(sock); return err_int("pg_connect: password write failed"); }
			} else if (at != 0) {
				bazic_sock_close_raw(sock);
				return err_int("pg_connect: unsupported auth method");
			}
		} else if (mt == 'E') {
			char *emsg = bazic_pg_parse_error(pl, plen);
			free(pl);
			bazic_sock_close_raw(sock);
			Result_int_Error r = err_int(emsg);
			free(emsg);
			return r;
		} else if (mt == 'Z') {
			free(pl);
			bazic_os_mutex_lock(&bazic_sync_table_mu);
			int64_t handle = 0;
			for (int64_t i = 1; i < BAZIC_PG_MAX_CONNS; i++) {
				if (!g_pg_used[i]) {
					g_pg_used[i] = true;
					g_pg_conns[i] = sock;
					handle = i;
					break;
				}
			}
			bazic_os_mutex_unlock(&bazic_sync_table_mu);
			if (handle == 0) { bazic_sock_close_raw(sock); return err_int("pg_connect: connection pool full"); }
			return ok_int(handle);
		} else {
			free(pl);
		}
	}
}

Result_string_Error __std_pg_query_json(int64_t id, char *sql) {
	if (id <= 0 || id >= BAZIC_PG_MAX_CONNS || !g_pg_used[id]) return err_string("pg_query: invalid handle");
	bazic_socket_t sock = g_pg_conns[id];
	const char *q = sql ? sql : "";
	size_t qlen = strlen(q);
	uint8_t *msg = (uint8_t *)malloc(5 + qlen + 1);
	if (!msg) return err_string("pg_query: oom");
	msg[0] = 'Q';
	bazic_pg_put_u32(msg + 1, (uint32_t)(4 + qlen + 1));
	memcpy(msg + 5, q, qlen + 1);
	bool sent = bazic_sock_send_all(sock, msg, 5 + qlen + 1);
	free(msg);
	if (!sent) return err_string("pg_query: write failed");

	char *cols_j = NULL; size_t cols_l = 0, cols_c = 0; int col_cnt = 0;
	char *rows_j = NULL; size_t rows_l = 0, rows_c = 0; int row_cnt = 0;
	char *cmd_tag = bazic_strdup("");
	char *qerr = NULL;

	for (;;) {
		uint8_t mt = 0;
		uint8_t *pl = NULL;
		int32_t plen = 0;
		if (!bazic_pg_read_msg(sock, &mt, &pl, &plen)) {
			free(cols_j); free(rows_j); free(cmd_tag); free(qerr);
			return err_string("pg_query: read failed");
		}
		if (mt == 'T' && plen >= 2) {
			int n = (int)bazic_pg_get_i16(pl);
			int32_t pos = 2;
			for (int i = 0; i < n && pos < plen; i++) {
				int32_t start = pos;
				while (pos < plen && pl[pos] != 0) pos++;
				if (col_cnt > 0) bazic_pg_buf_append(&cols_j, &cols_l, &cols_c, ",", 1);
				bazic_pg_buf_append_json_str(&cols_j, &cols_l, &cols_c, (const char *)(pl + start), (size_t)(pos - start));
				col_cnt++;
				pos += 1 + 18;
			}
		} else if (mt == 'D' && plen >= 2) {
			int n = (int)bazic_pg_get_i16(pl);
			int32_t pos = 2;
			if (row_cnt > 0) bazic_pg_buf_append(&rows_j, &rows_l, &rows_c, ",", 1);
			bazic_pg_buf_append(&rows_j, &rows_l, &rows_c, "[", 1);
			for (int i = 0; i < n && pos + 4 <= plen; i++) {
				int32_t flen = bazic_pg_get_i32(pl + pos);
				pos += 4;
				if (i > 0) bazic_pg_buf_append(&rows_j, &rows_l, &rows_c, ",", 1);
				if (flen < 0) {
					bazic_pg_buf_append(&rows_j, &rows_l, &rows_c, "\"\"", 2);
				} else if (pos + flen <= plen) {
					bazic_pg_buf_append_json_str(&rows_j, &rows_l, &rows_c, (const char *)(pl + pos), (size_t)flen);
					pos += flen;
				}
			}
			bazic_pg_buf_append(&rows_j, &rows_l, &rows_c, "]", 1);
			row_cnt++;
		} else if (mt == 'C') {
			free(cmd_tag);
			cmd_tag = bazic_strndup((const char *)pl, (size_t)(plen > 0 ? plen - 1 : 0));
		} else if (mt == 'E') {
			free(qerr);
			qerr = bazic_pg_parse_error(pl, plen);
		} else if (mt == 'Z') {
			free(pl);
			if (qerr) {
				Result_string_Error er = err_string(qerr);
				free(cols_j); free(rows_j); free(cmd_tag); free(qerr);
				return er;
			}
			char *out = NULL; size_t ol = 0, oc = 0;
			bazic_pg_buf_append(&out, &ol, &oc, "{\"command\":", 11);
			bazic_pg_buf_append_json_str(&out, &ol, &oc, cmd_tag, strlen(cmd_tag));
			bazic_pg_buf_append(&out, &ol, &oc, ",\"columns\":[", 12);
			if (cols_j) bazic_pg_buf_append(&out, &ol, &oc, cols_j, cols_l);
			bazic_pg_buf_append(&out, &ol, &oc, "],\"rows\":[", 10);
			if (rows_j) bazic_pg_buf_append(&out, &ol, &oc, rows_j, rows_l);
			bazic_pg_buf_append(&out, &ol, &oc, "]}", 2);
			Result_string_Error res;
			res.is_ok = true;
			res.value = bazic_arc_take_cstr(out);
			res.err = bazic_error("");
			free(cols_j); free(rows_j); free(cmd_tag);
			return res;
		}
		free(pl);
	}
}

void __std_pg_close(int64_t id) {
	if (id <= 0 || id >= BAZIC_PG_MAX_CONNS) return;
	bazic_sync_ensure_init();
	bazic_os_mutex_lock(&bazic_sync_table_mu);
	bool used = g_pg_used[id];
	bazic_socket_t sock = g_pg_conns[id];
	g_pg_used[id] = false;
	g_pg_conns[id] = BAZIC_INVALID_SOCK;
	bazic_os_mutex_unlock(&bazic_sync_table_mu);
	if (used && sock != BAZIC_INVALID_SOCK) {
		uint8_t term[5] = { 'X', 0, 0, 0, 4 };
		bazic_sock_send_all(sock, term, 5);
		bazic_sock_close_raw(sock);
	}
}
#endif /* !BAZIC_RT_CORE_ONLY (PostgreSQL) */

/* ============================================================================
 * Bazic-Lang v1.1 Systems Memory, C-ABI Packing & Volatile MMIO (std/mem.bz)
 * ============================================================================ */
int64_t __std_mem_alloc(int64_t size) {
	if (size <= 0) return 0;
	void *p = calloc(1, (size_t)size);
	return (int64_t)(uintptr_t)p;
}

int64_t __std_mem_realloc(int64_t ptr, int64_t new_size) {
	if (new_size <= 0) {
		if (ptr != 0) free((void *)(uintptr_t)ptr);
		return 0;
	}
	void *p = realloc((void *)(uintptr_t)ptr, (size_t)new_size);
	return (int64_t)(uintptr_t)p;
}

void __std_mem_free(int64_t ptr) {
	if (ptr != 0) free((void *)(uintptr_t)ptr);
}

void __std_mem_copy(int64_t dst, int64_t src, int64_t size) {
	if (dst == 0 || src == 0 || size <= 0) return;
	memmove((void *)(uintptr_t)dst, (const void *)(uintptr_t)src, (size_t)size);
}

void __std_mem_zero(int64_t ptr, int64_t size) {
	if (ptr == 0 || size <= 0) return;
	memset((void *)(uintptr_t)ptr, 0, (size_t)size);
}

int64_t __std_mem_read_u8(int64_t ptr, int64_t offset) {
	if (ptr == 0) return 0;
	uint8_t v = 0;
	memcpy(&v, (const uint8_t *)(uintptr_t)ptr + offset, 1);
	return (int64_t)v;
}

void __std_mem_write_u8(int64_t ptr, int64_t offset, int64_t val) {
	if (ptr == 0) return;
	uint8_t v = (uint8_t)(val & 0xFF);
	memcpy((uint8_t *)(uintptr_t)ptr + offset, &v, 1);
}

int64_t __std_mem_read_u16(int64_t ptr, int64_t offset) {
	if (ptr == 0) return 0;
	uint16_t v = 0;
	memcpy(&v, (const uint8_t *)(uintptr_t)ptr + offset, 2);
	return (int64_t)v;
}

void __std_mem_write_u16(int64_t ptr, int64_t offset, int64_t val) {
	if (ptr == 0) return;
	uint16_t v = (uint16_t)(val & 0xFFFF);
	memcpy((uint8_t *)(uintptr_t)ptr + offset, &v, 2);
}

int64_t __std_mem_read_u32(int64_t ptr, int64_t offset) {
	if (ptr == 0) return 0;
	uint32_t v = 0;
	memcpy(&v, (const uint8_t *)(uintptr_t)ptr + offset, 4);
	return (int64_t)v;
}

void __std_mem_write_u32(int64_t ptr, int64_t offset, int64_t val) {
	if (ptr == 0) return;
	uint32_t v = (uint32_t)val;
	memcpy((uint8_t *)(uintptr_t)ptr + offset, &v, 4);
}

int64_t __std_mem_read_i32(int64_t ptr, int64_t offset) {
	if (ptr == 0) return 0;
	int32_t v = 0;
	memcpy(&v, (const uint8_t *)(uintptr_t)ptr + offset, 4);
	return (int64_t)v;
}

void __std_mem_write_i32(int64_t ptr, int64_t offset, int64_t val) {
	if (ptr == 0) return;
	int32_t v = (int32_t)val;
	memcpy((uint8_t *)(uintptr_t)ptr + offset, &v, 4);
}

int64_t __std_mem_read_i64(int64_t ptr, int64_t offset) {
	if (ptr == 0) return 0;
	int64_t v = 0;
	memcpy(&v, (const uint8_t *)(uintptr_t)ptr + offset, 8);
	return v;
}

void __std_mem_write_i64(int64_t ptr, int64_t offset, int64_t val) {
	if (ptr == 0) return;
	memcpy((uint8_t *)(uintptr_t)ptr + offset, &val, 8);
}

double __std_mem_read_f32(int64_t ptr, int64_t offset) {
	if (ptr == 0) return 0.0;
	float v = 0.0f;
	memcpy(&v, (const uint8_t *)(uintptr_t)ptr + offset, 4);
	return (double)v;
}

void __std_mem_write_f32(int64_t ptr, int64_t offset, double val) {
	if (ptr == 0) return;
	float v = (float)val;
	memcpy((uint8_t *)(uintptr_t)ptr + offset, &v, 4);
}

double __std_mem_read_f64(int64_t ptr, int64_t offset) {
	if (ptr == 0) return 0.0;
	double v = 0.0;
	memcpy(&v, (const uint8_t *)(uintptr_t)ptr + offset, 8);
	return v;
}

void __std_mem_write_f64(int64_t ptr, int64_t offset, double val) {
	if (ptr == 0) return;
	memcpy((uint8_t *)(uintptr_t)ptr + offset, &val, 8);
}

int64_t __std_mem_read_volatile_u32(int64_t addr) {
	if (addr == 0) return 0;
	volatile uint32_t *p = (volatile uint32_t *)(uintptr_t)addr;
	return (int64_t)(*p);
}

void __std_mem_write_volatile_u32(int64_t addr, int64_t val) {
	if (addr == 0) return;
	volatile uint32_t *p = (volatile uint32_t *)(uintptr_t)addr;
	*p = (uint32_t)val;
}

int64_t __std_mem_cstr_from_string(char *s) {
	if (!s) return 0;
	size_t n = strlen(s);
	char *buf = (char *)malloc(n + 1);
	if (!buf) return 0;
	memcpy(buf, s, n + 1);
	return (int64_t)(uintptr_t)buf;
}

char *__std_mem_string_from_cstr(int64_t ptr) {
	if (ptr == 0) return bazic_strdup("");
	return bazic_strdup((const char *)(uintptr_t)ptr);
}

/* ============================================================================
 * Bazic-Lang v1.1 Dynamic Plugin & Shared Library Loader (std/plugin.bz)
 * ============================================================================ */
#ifndef BAZIC_RT_CORE_ONLY
static char g_bazic_plugin_err[512] = "";

static void bazic_set_plugin_err(const char *msg) {
	if (!msg) { g_bazic_plugin_err[0] = '\0'; return; }
	strncpy(g_bazic_plugin_err, msg, sizeof(g_bazic_plugin_err) - 1);
	g_bazic_plugin_err[sizeof(g_bazic_plugin_err) - 1] = '\0';
}

int64_t __std_plugin_open(char *path) {
	if (!path || path[0] == '\0') {
		bazic_set_plugin_err("plugin_open: empty path");
		return 0;
	}
#ifdef _WIN32
	HMODULE h = LoadLibraryA(path);
	if (!h) {
		DWORD e = GetLastError();
		snprintf(g_bazic_plugin_err, sizeof(g_bazic_plugin_err), "LoadLibraryA failed (err=%lu)", (unsigned long)e);
		return 0;
	}
	bazic_set_plugin_err("");
	return (int64_t)(uintptr_t)h;
#else
	void *h = dlopen(path, RTLD_NOW);
	if (!h) {
		bazic_set_plugin_err(dlerror());
		return 0;
	}
	bazic_set_plugin_err("");
	return (int64_t)(uintptr_t)h;
#endif
}

int64_t __std_plugin_sym(int64_t handle, char *symbol) {
	if (handle == 0 || !symbol || symbol[0] == '\0') {
		bazic_set_plugin_err("plugin_sym: invalid handle or symbol");
		return 0;
	}
#ifdef _WIN32
	FARPROC p = GetProcAddress((HMODULE)(uintptr_t)handle, symbol);
	if (!p) {
		DWORD e = GetLastError();
		snprintf(g_bazic_plugin_err, sizeof(g_bazic_plugin_err), "GetProcAddress('%s') failed (err=%lu)", symbol, (unsigned long)e);
		return 0;
	}
	bazic_set_plugin_err("");
	return (int64_t)(uintptr_t)p;
#else
	void *p = dlsym((void *)(uintptr_t)handle, symbol);
	if (!p) {
		bazic_set_plugin_err(dlerror());
		return 0;
	}
	bazic_set_plugin_err("");
	return (int64_t)(uintptr_t)p;
#endif
}

bool __std_plugin_close(int64_t handle) {
	if (handle == 0) return false;
#ifdef _WIN32
	return FreeLibrary((HMODULE)(uintptr_t)handle) != 0;
#else
	return dlclose((void *)(uintptr_t)handle) == 0;
#endif
}

int64_t __std_plugin_call_i64_0(int64_t fn_ptr) {
	if (fn_ptr == 0) return 0;
	typedef int64_t (*fn0_t)(void);
	return ((fn0_t)(uintptr_t)fn_ptr)();
}

int64_t __std_plugin_call_i64_1(int64_t fn_ptr, int64_t a) {
	if (fn_ptr == 0) return 0;
	typedef int64_t (*fn1_t)(int64_t);
	return ((fn1_t)(uintptr_t)fn_ptr)(a);
}

int64_t __std_plugin_call_i64_2(int64_t fn_ptr, int64_t a, int64_t b) {
	if (fn_ptr == 0) return 0;
	typedef int64_t (*fn2_t)(int64_t, int64_t);
	return ((fn2_t)(uintptr_t)fn_ptr)(a, b);
}

int64_t __std_plugin_call_i64_3(int64_t fn_ptr, int64_t a, int64_t b, int64_t c) {
	if (fn_ptr == 0) return 0;
	typedef int64_t (*fn3_t)(int64_t, int64_t, int64_t);
	return ((fn3_t)(uintptr_t)fn_ptr)(a, b, c);
}

double __std_plugin_call_f64_1(int64_t fn_ptr, double a) {
	if (fn_ptr == 0) return 0.0;
	typedef double (*fnf1_t)(double);
	return ((fnf1_t)(uintptr_t)fn_ptr)(a);
}

int64_t __std_plugin_call_str_1(int64_t fn_ptr, char *s) {
	if (fn_ptr == 0) return 0;
	typedef int64_t (*fns1_t)(const char *);
	return ((fns1_t)(uintptr_t)fn_ptr)(s ? s : "");
}

char *__std_plugin_last_error(void) {
	return bazic_strdup(g_bazic_plugin_err);
}
#endif /* !BAZIC_RT_CORE_ONLY (Plugin) */

/* ============================================================================
 * Bazic-Lang v1.1 Hardware-Accelerated OpenGL 2D/3D Graphics Engine (std/gfx)
 * ============================================================================ */
#if !defined(BAZIC_RT_CORE_ONLY) && defined(BAZIC_GFX_AUDIO)
#ifndef M_PI
#define M_PI 3.14159265358979323846
#endif

static bool g_gfx_initialized = false;
static bool g_gfx_headless = false;
static bool g_gfx_should_close = false;
static int64_t g_gfx_w = 800;
static int64_t g_gfx_h = 600;
static int64_t g_gfx_target_fps = 60;
static double g_gfx_dt = 1.0 / 60.0;
static double g_gfx_elapsed = 0.0;
static int64_t g_gfx_fps_val = 60;
static bool g_gfx_keys[256];
static bool g_gfx_keys_prev[256];
static double g_gfx_mouse_x = 0.0;
static double g_gfx_mouse_y = 0.0;
static bool g_gfx_mouse_btns[5];
static int64_t g_gfx_headless_tex_id = 1;

#ifdef _WIN32
static HWND g_gfx_hwnd = NULL;
static HDC g_gfx_hdc = NULL;
static HGLRC g_gfx_hglrc = NULL;
static LARGE_INTEGER g_gfx_qpc_freq;
static LARGE_INTEGER g_gfx_qpc_start;
static LARGE_INTEGER g_gfx_qpc_last;

static LRESULT CALLBACK bazic_gfx_wndproc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp) {
	switch (msg) {
		case WM_CLOSE:
		case WM_DESTROY:
			g_gfx_should_close = true;
			return 0;
		case WM_SIZE:
			g_gfx_w = (int64_t)LOWORD(lp);
			g_gfx_h = (int64_t)HIWORD(lp);
			if (g_gfx_w < 1) g_gfx_w = 1;
			if (g_gfx_h < 1) g_gfx_h = 1;
			if (g_gfx_hglrc) glViewport(0, 0, (GLsizei)g_gfx_w, (GLsizei)g_gfx_h);
			return 0;
		case WM_KEYDOWN:
			if (wp < 256) g_gfx_keys[wp] = true;
			if (wp == VK_ESCAPE) g_gfx_should_close = true;
			return 0;
		case WM_KEYUP:
			if (wp < 256) g_gfx_keys[wp] = false;
			return 0;
		case WM_MOUSEMOVE:
			g_gfx_mouse_x = (double)(short)LOWORD(lp);
			g_gfx_mouse_y = (double)(short)HIWORD(lp);
			return 0;
		case WM_LBUTTONDOWN: g_gfx_mouse_btns[0] = true; return 0;
		case WM_LBUTTONUP:   g_gfx_mouse_btns[0] = false; return 0;
		case WM_RBUTTONDOWN: g_gfx_mouse_btns[1] = true; return 0;
		case WM_RBUTTONUP:   g_gfx_mouse_btns[1] = false; return 0;
		case WM_MBUTTONDOWN: g_gfx_mouse_btns[2] = true; return 0;
		case WM_MBUTTONUP:   g_gfx_mouse_btns[2] = false; return 0;
	}
	return DefWindowProcA(hwnd, msg, wp, lp);
}
#endif

static void bazic_gfx_setup_2d(void) {
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return;
	glDisable(GL_DEPTH_TEST);
	glEnable(GL_BLEND);
	glBlendFunc(GL_SRC_ALPHA, GL_ONE_MINUS_SRC_ALPHA);
	glMatrixMode(GL_PROJECTION);
	glLoadIdentity();
	glOrtho(0.0, (double)g_gfx_w, (double)g_gfx_h, 0.0, -1.0, 1.0);
	glMatrixMode(GL_MODELVIEW);
	glLoadIdentity();
#endif
}

int64_t __std_gfx_init(char *title, int64_t width, int64_t height, int64_t target_fps) {
	g_gfx_w = width > 0 ? width : 800;
	g_gfx_h = height > 0 ? height : 600;
	g_gfx_target_fps = target_fps > 0 ? target_fps : 60;
	g_gfx_should_close = false;
	g_gfx_elapsed = 0.0;
	g_gfx_dt = 1.0 / (double)g_gfx_target_fps;
	g_gfx_fps_val = g_gfx_target_fps;
	memset(g_gfx_keys, 0, sizeof(g_gfx_keys));
	memset(g_gfx_keys_prev, 0, sizeof(g_gfx_keys_prev));
	memset(g_gfx_mouse_btns, 0, sizeof(g_gfx_mouse_btns));

	const char *hl = getenv("BAZIC_GFX_HEADLESS");
	g_gfx_headless = (hl && hl[0] == '1');
	g_gfx_initialized = true;

#ifdef _WIN32
	QueryPerformanceFrequency(&g_gfx_qpc_freq);
	QueryPerformanceCounter(&g_gfx_qpc_start);
	g_gfx_qpc_last = g_gfx_qpc_start;
	if (g_gfx_headless) return 1;

	WNDCLASSA wc;
	memset(&wc, 0, sizeof(wc));
	wc.style = CS_OWNDC | CS_HREDRAW | CS_VREDRAW;
	wc.lpfnWndProc = bazic_gfx_wndproc;
	wc.hInstance = GetModuleHandleA(NULL);
	wc.hCursor = LoadCursorA(NULL, IDC_ARROW);
	wc.lpszClassName = "BazicGfxOpenGLClass";
	RegisterClassA(&wc);

	RECT rc = { 0, 0, (LONG)g_gfx_w, (LONG)g_gfx_h };
	DWORD style = WS_OVERLAPPEDWINDOW | WS_VISIBLE;
	AdjustWindowRect(&rc, style, FALSE);

	g_gfx_hwnd = CreateWindowExA(
		0, wc.lpszClassName, (title && title[0]) ? title : "Bazic GPU App",
		style, CW_USEDEFAULT, CW_USEDEFAULT,
		rc.right - rc.left, rc.bottom - rc.top,
		NULL, NULL, wc.hInstance, NULL
	);
	if (!g_gfx_hwnd) {
		g_gfx_headless = true;
		return 1;
	}
	g_gfx_hdc = GetDC(g_gfx_hwnd);
	PIXELFORMATDESCRIPTOR pfd;
	memset(&pfd, 0, sizeof(pfd));
	pfd.nSize = sizeof(pfd);
	pfd.nVersion = 1;
	pfd.dwFlags = PFD_DRAW_TO_WINDOW | PFD_SUPPORT_OPENGL | PFD_DOUBLEBUFFER;
	pfd.iPixelType = PFD_TYPE_RGBA;
	pfd.cColorBits = 32;
	pfd.cDepthBits = 24;
	pfd.iLayerType = PFD_MAIN_PLANE;
	int pf = ChoosePixelFormat(g_gfx_hdc, &pfd);
	SetPixelFormat(g_gfx_hdc, pf, &pfd);
	g_gfx_hglrc = wglCreateContext(g_gfx_hdc);
	wglMakeCurrent(g_gfx_hdc, g_gfx_hglrc);
	glViewport(0, 0, (GLsizei)g_gfx_w, (GLsizei)g_gfx_h);
	bazic_gfx_setup_2d();
	return (int64_t)(uintptr_t)g_gfx_hwnd;
#else
	(void)title;
	g_gfx_headless = true;
	return 1;
#endif
}

bool __std_gfx_should_close(void) { return g_gfx_should_close; }

bool __std_gfx_poll(void) {
	memcpy(g_gfx_keys_prev, g_gfx_keys, sizeof(g_gfx_keys));
#ifdef _WIN32
	if (!g_gfx_headless && g_gfx_hwnd) {
		MSG msg;
		while (PeekMessageA(&msg, NULL, 0, 0, PM_REMOVE)) {
			if (msg.message == WM_QUIT) g_gfx_should_close = true;
			TranslateMessage(&msg);
			DispatchMessageA(&msg);
		}
	}
#endif
	return !g_gfx_should_close;
}

void __std_gfx_begin_frame(void) {
#ifdef _WIN32
	if (!g_gfx_headless && g_gfx_hglrc) {
		glViewport(0, 0, (GLsizei)g_gfx_w, (GLsizei)g_gfx_h);
		bazic_gfx_setup_2d();
	}
#endif
}

void __std_gfx_end_frame(void) {
#ifdef _WIN32
	if (!g_gfx_headless && g_gfx_hdc) {
		SwapBuffers(g_gfx_hdc);
	}
	LARGE_INTEGER now;
	QueryPerformanceCounter(&now);
	double raw_dt = (double)(now.QuadPart - g_gfx_qpc_last.QuadPart) / (double)g_gfx_qpc_freq.QuadPart;
	double target_dt = 1.0 / (double)g_gfx_target_fps;
	if (!g_gfx_headless && raw_dt < target_dt) {
		DWORD sleep_ms = (DWORD)((target_dt - raw_dt) * 1000.0);
		if (sleep_ms > 0) Sleep(sleep_ms);
		QueryPerformanceCounter(&now);
		raw_dt = (double)(now.QuadPart - g_gfx_qpc_last.QuadPart) / (double)g_gfx_qpc_freq.QuadPart;
	}
	g_gfx_qpc_last = now;
	if (raw_dt <= 0.0001 || raw_dt > 0.25) raw_dt = target_dt;
	g_gfx_dt = raw_dt;
	g_gfx_elapsed = (double)(now.QuadPart - g_gfx_qpc_start.QuadPart) / (double)g_gfx_qpc_freq.QuadPart;
	g_gfx_fps_val = (int64_t)(1.0 / g_gfx_dt + 0.5);
#else
	g_gfx_elapsed += g_gfx_dt;
#endif
}

void __std_gfx_close(void) {
	g_gfx_should_close = true;
	g_gfx_initialized = false;
#ifdef _WIN32
	if (g_gfx_hglrc) {
		wglMakeCurrent(NULL, NULL);
		wglDeleteContext(g_gfx_hglrc);
		g_gfx_hglrc = NULL;
	}
	if (g_gfx_hdc && g_gfx_hwnd) {
		ReleaseDC(g_gfx_hwnd, g_gfx_hdc);
		g_gfx_hdc = NULL;
	}
	if (g_gfx_hwnd) {
		DestroyWindow(g_gfx_hwnd);
		g_gfx_hwnd = NULL;
	}
#endif
}

double __std_gfx_delta_time(void) { return g_gfx_dt; }
int64_t __std_gfx_fps(void) { return g_gfx_fps_val; }
double __std_gfx_time(void) { return g_gfx_elapsed; }
int64_t __std_gfx_width(void) { return g_gfx_w; }
int64_t __std_gfx_height(void) { return g_gfx_h; }

void __std_gfx_clear(int64_t r, int64_t g, int64_t b) {
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return;
	glClearColor((float)r / 255.0f, (float)g / 255.0f, (float)b / 255.0f, 1.0f);
	glClear(GL_COLOR_BUFFER_BIT | GL_DEPTH_BUFFER_BIT);
#else
	(void)r; (void)g; (void)b;
#endif
}

void __std_gfx_rect(double x, double y, double w, double h, int64_t r, int64_t g, int64_t b, int64_t a) {
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return;
	glColor4ub((GLubyte)r, (GLubyte)g, (GLubyte)b, (GLubyte)a);
	glBegin(GL_QUADS);
	glVertex2d(x, y);
	glVertex2d(x + w, y);
	glVertex2d(x + w, y + h);
	glVertex2d(x, y + h);
	glEnd();
#else
	(void)x; (void)y; (void)w; (void)h; (void)r; (void)g; (void)b; (void)a;
#endif
}

void __std_gfx_rect_outline(double x, double y, double w, double h, double thickness, int64_t r, int64_t g, int64_t b, int64_t a) {
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return;
	glLineWidth((GLfloat)(thickness > 0.5 ? thickness : 1.0));
	glColor4ub((GLubyte)r, (GLubyte)g, (GLubyte)b, (GLubyte)a);
	glBegin(GL_LINE_LOOP);
	glVertex2d(x, y);
	glVertex2d(x + w, y);
	glVertex2d(x + w, y + h);
	glVertex2d(x, y + h);
	glEnd();
#else
	(void)x; (void)y; (void)w; (void)h; (void)thickness; (void)r; (void)g; (void)b; (void)a;
#endif
}

void __std_gfx_circle(double cx, double cy, double radius, int64_t r, int64_t g, int64_t b, int64_t a) {
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return;
	const int segs = 32;
	glColor4ub((GLubyte)r, (GLubyte)g, (GLubyte)b, (GLubyte)a);
	glBegin(GL_TRIANGLE_FAN);
	glVertex2d(cx, cy);
	for (int i = 0; i <= segs; i++) {
		double ang = (2.0 * M_PI * (double)i) / (double)segs;
		glVertex2d(cx + cos(ang) * radius, cy + sin(ang) * radius);
	}
	glEnd();
#else
	(void)cx; (void)cy; (void)radius; (void)r; (void)g; (void)b; (void)a;
#endif
}

void __std_gfx_line(double x1, double y1, double x2, double y2, double thickness, int64_t r, int64_t g, int64_t b, int64_t a) {
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return;
	glLineWidth((GLfloat)(thickness > 0.5 ? thickness : 1.0));
	glColor4ub((GLubyte)r, (GLubyte)g, (GLubyte)b, (GLubyte)a);
	glBegin(GL_LINES);
	glVertex2d(x1, y1);
	glVertex2d(x2, y2);
	glEnd();
#else
	(void)x1; (void)y1; (void)x2; (void)y2; (void)thickness; (void)r; (void)g; (void)b; (void)a;
#endif
}

void __std_gfx_triangle(double x1, double y1, double x2, double y2, double x3, double y3, int64_t r, int64_t g, int64_t b, int64_t a) {
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return;
	glColor4ub((GLubyte)r, (GLubyte)g, (GLubyte)b, (GLubyte)a);
	glBegin(GL_TRIANGLES);
	glVertex2d(x1, y1);
	glVertex2d(x2, y2);
	glVertex2d(x3, y3);
	glEnd();
#else
	(void)x1; (void)y1; (void)x2; (void)y2; (void)x3; (void)y3; (void)r; (void)g; (void)b; (void)a;
#endif
}

/* Crisp built-in 5x7 uppercase/digits pixel font for zero-dependency GPU HUD text */
static const uint8_t *bazic_gfx_glyph5x7(char c) {
	static const uint8_t g_space[7] = {0,0,0,0,0,0,0};
	static const uint8_t g_digits[10][7] = {
		{14,17,19,21,25,17,14},{4,12,4,4,4,4,14},{14,17,1,6,8,16,31},{30,1,1,14,1,1,30},{2,6,10,18,31,2,2},
		{31,16,30,1,1,17,14},{14,16,30,17,17,17,14},{31,1,2,4,8,8,8},{14,17,17,14,17,17,14},{14,17,17,15,1,1,14}
	};
	static const uint8_t g_alpha[26][7] = {
		{14,17,17,31,17,17,17},{30,17,17,30,17,17,30},{14,17,16,16,16,17,14},{28,18,17,17,17,18,28},
		{31,16,16,30,16,16,31},{31,16,16,30,16,16,16},{14,17,16,23,17,17,15},{17,17,17,31,17,17,17},
		{14,4,4,4,4,4,14},{7,2,2,2,2,18,12},{17,18,20,24,20,18,17},{16,16,16,16,16,16,31},
		{17,27,21,21,17,17,17},{17,25,21,19,17,17,17},{14,17,17,17,17,17,14},{30,17,17,30,16,16,16},
		{14,17,17,17,21,18,13},{30,17,17,30,20,18,17},{15,16,16,14,1,1,30},{31,4,4,4,4,4,4},
		{17,17,17,17,17,17,14},{17,17,17,17,17,10,4},{17,17,17,21,21,27,17},{17,17,10,4,10,17,17},
		{17,17,10,4,4,4,4},{31,1,2,4,8,16,31}
	};
	static const uint8_t g_colon[7] = {0,4,4,0,4,4,0};
	static const uint8_t g_dash[7]  = {0,0,0,31,0,0,0};
	static const uint8_t g_dot[7]   = {0,0,0,0,0,12,12};
	static const uint8_t g_excl[7]  = {4,4,4,4,4,0,4};
	static const uint8_t g_slash[7] = {1,2,2,4,8,8,16};
	if (c >= '0' && c <= '9') return g_digits[c - '0'];
	if (c >= 'A' && c <= 'Z') return g_alpha[c - 'A'];
	if (c >= 'a' && c <= 'z') return g_alpha[c - 'a'];
	if (c == ':') return g_colon;
	if (c == '-') return g_dash;
	if (c == '.') return g_dot;
	if (c == '!') return g_excl;
	if (c == '/') return g_slash;
	return g_space;
}

void __std_gfx_text(double x, double y, char *text, double scale, int64_t r, int64_t g, int64_t b) {
	if (!text) return;
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return;
	double px = scale > 0.5 ? scale : 2.0;
	double cur_x = x;
	glColor4ub((GLubyte)r, (GLubyte)g, (GLubyte)b, 255);
	glBegin(GL_QUADS);
	for (const char *p = text; *p; p++) {
		const uint8_t *rows = bazic_gfx_glyph5x7(*p);
		for (int row = 0; row < 7; row++) {
			uint8_t bits = rows[row];
			for (int col = 0; col < 5; col++) {
				if (bits & (1 << (4 - col))) {
					double gx = cur_x + (double)col * px;
					double gy = y + (double)row * px;
					glVertex2d(gx, gy);
					glVertex2d(gx + px, gy);
					glVertex2d(gx + px, gy + px);
					glVertex2d(gx, gy + px);
				}
			}
		}
		cur_x += 6.0 * px;
	}
	glEnd();
#else
	(void)x; (void)y; (void)scale; (void)r; (void)g; (void)b;
#endif
}

int64_t __std_gfx_texture_create(int64_t width, int64_t height, int64_t rgba_ptr) {
	if (width <= 0 || height <= 0 || rgba_ptr == 0) return 0;
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return g_gfx_headless_tex_id++;
	GLuint tid = 0;
	glGenTextures(1, &tid);
	glBindTexture(GL_TEXTURE_2D, tid);
	glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_MIN_FILTER, GL_LINEAR);
	glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_MAG_FILTER, GL_NEAREST);
	glTexImage2D(GL_TEXTURE_2D, 0, GL_RGBA, (GLsizei)width, (GLsizei)height, 0, GL_RGBA, GL_UNSIGNED_BYTE, (const void *)(uintptr_t)rgba_ptr);
	glBindTexture(GL_TEXTURE_2D, 0);
	return (int64_t)tid;
#else
	return g_gfx_headless_tex_id++;
#endif
}

void __std_gfx_texture_draw(int64_t tex_id, double x, double y, double w, double h) {
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc || tex_id <= 0) return;
	glEnable(GL_TEXTURE_2D);
	glBindTexture(GL_TEXTURE_2D, (GLuint)tex_id);
	glColor4ub(255, 255, 255, 255);
	glBegin(GL_QUADS);
	glTexCoord2f(0.0f, 0.0f); glVertex2d(x, y);
	glTexCoord2f(1.0f, 0.0f); glVertex2d(x + w, y);
	glTexCoord2f(1.0f, 1.0f); glVertex2d(x + w, y + h);
	glTexCoord2f(0.0f, 1.0f); glVertex2d(x, y + h);
	glEnd();
	glBindTexture(GL_TEXTURE_2D, 0);
	glDisable(GL_TEXTURE_2D);
#else
	(void)tex_id; (void)x; (void)y; (void)w; (void)h;
#endif
}

void __std_gfx_begin_3d(double fov, double cam_x, double cam_y, double cam_z, double tgt_x, double tgt_y, double tgt_z) {
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return;
	glEnable(GL_DEPTH_TEST);
	glMatrixMode(GL_PROJECTION);
	glLoadIdentity();
	double aspect = (double)g_gfx_w / (double)(g_gfx_h > 0 ? g_gfx_h : 1);
	double znear = 0.1, zfar = 500.0;
	double top = znear * tan((fov * 0.5) * M_PI / 180.0);
	double right = top * aspect;
	glFrustum(-right, right, -top, top, znear, zfar);

	glMatrixMode(GL_MODELVIEW);
	glLoadIdentity();
	double fx = tgt_x - cam_x, fy = tgt_y - cam_y, fz = tgt_z - cam_z;
	double flen = sqrt(fx*fx + fy*fy + fz*fz);
	if (flen < 1e-6) flen = 1.0;
	fx /= flen; fy /= flen; fz /= flen;
	double ux = 0.0, uy = 1.0, uz = 0.0;
	double sx = fy*uz - fz*uy, sy = fz*ux - fx*uz, sz = fx*uy - fy*ux;
	double slen = sqrt(sx*sx + sy*sy + sz*sz);
	if (slen < 1e-6) { sx = 1.0; sy = 0.0; sz = 0.0; slen = 1.0; }
	sx /= slen; sy /= slen; sz /= slen;
	double vx = sy*fz - sz*fy, vy = sz*fx - sx*fz, vz = sx*fy - sy*fx;
	double m[16] = {
		sx, vx, -fx, 0.0,
		sy, vy, -fy, 0.0,
		sz, vz, -fz, 0.0,
		0.0, 0.0, 0.0, 1.0
	};
	glMultMatrixd(m);
	glTranslated(-cam_x, -cam_y, -cam_z);
#else
	(void)fov; (void)cam_x; (void)cam_y; (void)cam_z; (void)tgt_x; (void)tgt_y; (void)tgt_z;
#endif
}

void __std_gfx_end_3d(void) {
	bazic_gfx_setup_2d();
}

void __std_gfx_cube_3d(double x, double y, double z, double sx, double sy, double sz, double rot_y, int64_t r, int64_t g, int64_t b) {
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return;
	glPushMatrix();
	glTranslated(x, y, z);
	glRotated(rot_y, 0.0, 1.0, 0.0);
	glScaled(sx * 0.5, sy * 0.5, sz * 0.5);
	glBegin(GL_QUADS);
	/* Front */
	glColor3ub((GLubyte)r, (GLubyte)g, (GLubyte)b);
	glVertex3f(-1,-1, 1); glVertex3f( 1,-1, 1); glVertex3f( 1, 1, 1); glVertex3f(-1, 1, 1);
	/* Back */
	glColor3ub((GLubyte)(r*3/4), (GLubyte)(g*3/4), (GLubyte)(b*3/4));
	glVertex3f(-1,-1,-1); glVertex3f(-1, 1,-1); glVertex3f( 1, 1,-1); glVertex3f( 1,-1,-1);
	/* Top */
	glColor3ub((GLubyte)(r + (255-r)/4), (GLubyte)(g + (255-g)/4), (GLubyte)(b + (255-b)/4));
	glVertex3f(-1, 1,-1); glVertex3f(-1, 1, 1); glVertex3f( 1, 1, 1); glVertex3f( 1, 1,-1);
	/* Bottom */
	glColor3ub((GLubyte)(r/2), (GLubyte)(g/2), (GLubyte)(b/2));
	glVertex3f(-1,-1,-1); glVertex3f( 1,-1,-1); glVertex3f( 1,-1, 1); glVertex3f(-1,-1, 1);
	/* Right */
	glColor3ub((GLubyte)(r*5/6), (GLubyte)(g*5/6), (GLubyte)(b*5/6));
	glVertex3f( 1,-1,-1); glVertex3f( 1, 1,-1); glVertex3f( 1, 1, 1); glVertex3f( 1,-1, 1);
	/* Left */
	glColor3ub((GLubyte)(r*2/3), (GLubyte)(g*2/3), (GLubyte)(b*2/3));
	glVertex3f(-1,-1,-1); glVertex3f(-1,-1, 1); glVertex3f(-1, 1, 1); glVertex3f(-1, 1,-1);
	glEnd();
	glPopMatrix();
#else
	(void)x; (void)y; (void)z; (void)sx; (void)sy; (void)sz; (void)rot_y; (void)r; (void)g; (void)b;
#endif
}

void __std_gfx_grid_3d(int64_t slices, double spacing) {
#ifdef _WIN32
	if (g_gfx_headless || !g_gfx_hglrc) return;
	double half = (double)slices * spacing * 0.5;
	glLineWidth(1.0f);
	glColor4ub(90, 100, 125, 160);
	glBegin(GL_LINES);
	for (int64_t i = -slices / 2; i <= slices / 2; i++) {
		double p = (double)i * spacing;
		glVertex3d(p, 0.0, -half); glVertex3d(p, 0.0, half);
		glVertex3d(-half, 0.0, p); glVertex3d(half, 0.0, p);
	}
	glEnd();
#else
	(void)slices; (void)spacing;
#endif
}

bool __std_gfx_key_down(int64_t k) { return (k >= 0 && k < 256) ? g_gfx_keys[k] : false; }
bool __std_gfx_key_pressed(int64_t k) { return (k >= 0 && k < 256) ? (g_gfx_keys[k] && !g_gfx_keys_prev[k]) : false; }
double __std_gfx_mouse_x(void) { return g_gfx_mouse_x; }
double __std_gfx_mouse_y(void) { return g_gfx_mouse_y; }
bool __std_gfx_mouse_down(int64_t btn) { return (btn >= 0 && btn < 5) ? g_gfx_mouse_btns[btn] : false; }

#ifdef _WIN32
typedef DWORD (WINAPI *bazic_xinput_get_state_fn)(DWORD, XINPUT_STATE *);
static bazic_xinput_get_state_fn bazic_load_xinput(void) {
	static bool tried = false;
	static bazic_xinput_get_state_fn fn = NULL;
	if (!tried) {
		tried = true;
		HMODULE hm = LoadLibraryA("xinput1_4.dll");
		if (!hm) hm = LoadLibraryA("xinput9_1_0.dll");
		if (!hm) hm = LoadLibraryA("xinput1_3.dll");
		if (hm) fn = (bazic_xinput_get_state_fn)GetProcAddress(hm, "XInputGetState");
	}
	return fn;
}
#endif

bool __std_gfx_gamepad_connected(int64_t idx) {
#ifdef _WIN32
	if (g_gfx_headless || idx < 0 || idx > 3) return false;
	bazic_xinput_get_state_fn xfn = bazic_load_xinput();
	if (!xfn) return false;
	XINPUT_STATE st;
	return xfn((DWORD)idx, &st) == ERROR_SUCCESS;
#else
	(void)idx; return false;
#endif
}

double __std_gfx_gamepad_axis(int64_t idx, int64_t axis) {
#ifdef _WIN32
	if (g_gfx_headless || idx < 0 || idx > 3) return 0.0;
	bazic_xinput_get_state_fn xfn = bazic_load_xinput();
	if (!xfn) return 0.0;
	XINPUT_STATE st;
	if (xfn((DWORD)idx, &st) != ERROR_SUCCESS) return 0.0;
	double v = 0.0;
	if (axis == 0) v = (double)st.Gamepad.sThumbLX / 32767.0;
	else if (axis == 1) v = (double)st.Gamepad.sThumbLY / 32767.0;
	else if (axis == 2) v = (double)st.Gamepad.sThumbRX / 32767.0;
	else if (axis == 3) v = (double)st.Gamepad.sThumbRY / 32767.0;
	if (fabs(v) < 0.15) return 0.0;
	return v;
#else
	(void)idx; (void)axis; return 0.0;
#endif
}

bool __std_gfx_gamepad_button(int64_t idx, int64_t mask) {
#ifdef _WIN32
	if (g_gfx_headless || idx < 0 || idx > 3) return false;
	bazic_xinput_get_state_fn xfn = bazic_load_xinput();
	if (!xfn) return false;
	XINPUT_STATE st;
	if (xfn((DWORD)idx, &st) != ERROR_SUCCESS) return false;
	return (st.Gamepad.wButtons & (WORD)mask) != 0;
#else
	(void)idx; (void)mask; return false;
#endif
}

/* ============================================================================
 * Bazic-Lang v1.1 Real-Time Native Audio & Synth Engine (std/audio.bz)
 * ============================================================================ */
static int64_t g_audio_sr = 44100;
static bool g_audio_ready = false;
static bool g_audio_headless = false;

bool __std_audio_init(int64_t sample_rate) {
	g_audio_sr = sample_rate > 0 ? sample_rate : 44100;
	const char *hl = getenv("BAZIC_GFX_HEADLESS");
	const char *ahl = getenv("BAZIC_AUDIO_HEADLESS");
	g_audio_headless = (hl && hl[0] == '1') || (ahl && ahl[0] == '1');
	g_audio_ready = true;
	return true;
}

void __std_audio_close(void) {
	g_audio_ready = false;
}

#ifdef _WIN32
typedef struct {
	int16_t *samples;
	int64_t count;
	int64_t sr;
} bazic_audio_job_t;

static DWORD WINAPI bazic_audio_thread_proc(LPVOID arg) {
	bazic_audio_job_t *job = (bazic_audio_job_t *)arg;
	WAVEFORMATEX wf;
	memset(&wf, 0, sizeof(wf));
	wf.wFormatTag = WAVE_FORMAT_PCM;
	wf.nChannels = 1;
	wf.nSamplesPerSec = (DWORD)job->sr;
	wf.wBitsPerSample = 16;
	wf.nBlockAlign = 2;
	wf.nAvgBytesPerSec = wf.nSamplesPerSec * wf.nBlockAlign;
	HWAVEOUT hwo = NULL;
	if (waveOutOpen(&hwo, WAVE_MAPPER, &wf, 0, 0, CALLBACK_NULL) == MMSYSERR_NOERROR) {
		WAVEHDR hdr;
		memset(&hdr, 0, sizeof(hdr));
		hdr.lpData = (LPSTR)job->samples;
		hdr.dwBufferLength = (DWORD)(job->count * sizeof(int16_t));
		waveOutPrepareHeader(hwo, &hdr, sizeof(hdr));
		waveOutWrite(hwo, &hdr, sizeof(hdr));
		while (!(hdr.dwFlags & WHDR_DONE)) Sleep(5);
		waveOutUnprepareHeader(hwo, &hdr, sizeof(hdr));
		waveOutClose(hwo);
	}
	free(job->samples);
	free(job);
	return 0;
}
#endif

bool __std_audio_play_pcm(int64_t ptr, int64_t num_samples, int64_t sample_rate) {
	if (ptr == 0 || num_samples <= 0) return false;
	if (!g_audio_ready) __std_audio_init(sample_rate > 0 ? sample_rate : 44100);
	if (g_audio_headless) return true;
#ifdef _WIN32
	int16_t *copy = (int16_t *)malloc((size_t)num_samples * sizeof(int16_t));
	if (!copy) return false;
	memcpy(copy, (const void *)(uintptr_t)ptr, (size_t)num_samples * sizeof(int16_t));
	bazic_audio_job_t *job = (bazic_audio_job_t *)malloc(sizeof(bazic_audio_job_t));
	if (!job) { free(copy); return false; }
	job->samples = copy;
	job->count = num_samples;
	job->sr = sample_rate > 0 ? sample_rate : g_audio_sr;
	HANDLE th = CreateThread(NULL, 0, bazic_audio_thread_proc, job, 0, NULL);
	if (th) CloseHandle(th);
	else { free(copy); free(job); return false; }
	return true;
#else
	return true;
#endif
}

bool __std_audio_play_tone(double freq_hz, int64_t duration_ms, double volume, int64_t wave_type) {
	if (duration_ms <= 0) return false;
	if (!g_audio_ready) __std_audio_init(44100);
	if (volume < 0.0) volume = 0.0;
	if (volume > 1.0) volume = 1.0;
	int64_t n = (g_audio_sr * duration_ms) / 1000;
	if (n <= 0) n = 1;
	int16_t *buf = (int16_t *)malloc((size_t)n * sizeof(int16_t));
	if (!buf) return false;
	uint32_t rng = 0x12345678u;
	for (int64_t i = 0; i < n; i++) {
		double t = (double)i / (double)g_audio_sr;
		double phase = fmod(t * freq_hz, 1.0);
		double env = 1.0;
		double fade = (double)n * 0.12;
		if (fade > 400.0) fade = 400.0;
		if ((double)i < fade) env = (double)i / fade;
		else if ((double)(n - i) < fade) env = (double)(n - i) / fade;
		double s = 0.0;
		if (wave_type == 1) s = phase < 0.5 ? 1.0 : -1.0;
		else if (wave_type == 2) s = 4.0 * fabs(phase - 0.5) - 1.0;
		else if (wave_type == 3) s = 2.0 * phase - 1.0;
		else if (wave_type == 4) { rng = rng * 1664525u + 1013904223u; s = ((double)(rng >> 16) / 32768.0) - 1.0; }
		else s = sin(2.0 * M_PI * phase);
		buf[i] = (int16_t)(s * env * volume * 28000.0);
	}
	bool ok = __std_audio_play_pcm((int64_t)(uintptr_t)buf, n, g_audio_sr);
	free(buf);
	return ok;
}

bool __std_audio_play_wav(char *path, double volume) {
	(void)volume;
	if (!path || path[0] == '\0') return false;
	if (!g_audio_ready) __std_audio_init(44100);
	if (g_audio_headless) return true;
#ifdef _WIN32
	return PlaySoundA(path, NULL, SND_FILENAME | SND_ASYNC) != 0;
#else
	return false;
#endif
}

#endif /* !BAZIC_RT_CORE_ONLY && BAZIC_GFX_AUDIO */

/* ============================================================================
 * Bazic-Lang v1.1 Hardware, Serial/UART & Bitwise Registers (std/hardware.bz)
 * ============================================================================ */
#ifndef BAZIC_RT_CORE_ONLY
int64_t __std_serial_open(char *port, int64_t baud) {
	if (!port || port[0] == '\0') return -1;
#ifdef _WIN32
	char full[128];
	if (strncmp(port, "\\\\.\\", 4) == 0) snprintf(full, sizeof(full), "%s", port);
	else snprintf(full, sizeof(full), "\\\\.\\%s", port);
	HANDLE h = CreateFileA(full, GENERIC_READ | GENERIC_WRITE, 0, NULL, OPEN_EXISTING, 0, NULL);
	if (h == INVALID_HANDLE_VALUE) return -1;
	DCB dcb;
	memset(&dcb, 0, sizeof(dcb));
	dcb.DCBlength = sizeof(dcb);
	if (GetCommState(h, &dcb)) {
		dcb.BaudRate = (DWORD)(baud > 0 ? baud : 115200);
		dcb.ByteSize = 8;
		dcb.StopBits = ONESTOPBIT;
		dcb.Parity = NOPARITY;
		SetCommState(h, &dcb);
	}
	COMMTIMEOUTS to;
	memset(&to, 0, sizeof(to));
	to.ReadIntervalTimeout = 20;
	to.ReadTotalTimeoutConstant = 50;
	SetCommTimeouts(h, &to);
	return (int64_t)(uintptr_t)h;
#else
	int fd = open(port, O_RDWR | O_NOCTTY | O_NONBLOCK);
	if (fd < 0) return -1;
	struct termios tty;
	if (tcgetattr(fd, &tty) == 0) {
		speed_t sp = B115200;
		if (baud == 9600) sp = B9600;
		else if (baud == 19200) sp = B19200;
		else if (baud == 38400) sp = B38400;
		else if (baud == 57600) sp = B57600;
		cfsetospeed(&tty, sp);
		cfsetispeed(&tty, sp);
		tty.c_cflag = (tty.c_cflag & ~CSIZE) | CS8;
		tty.c_cflag |= (CLOCAL | CREAD);
		tty.c_cflag &= ~(PARENB | CSTOPB);
		tcsetattr(fd, TCSANOW, &tty);
	}
	return (int64_t)fd;
#endif
}

int64_t __std_serial_write(int64_t handle, char *data) {
	if (handle <= 0 || !data) return -1;
	size_t n = strlen(data);
#ifdef _WIN32
	DWORD written = 0;
	if (!WriteFile((HANDLE)(uintptr_t)handle, data, (DWORD)n, &written, NULL)) return -1;
	return (int64_t)written;
#else
	ssize_t r = write((int)handle, data, n);
	return (int64_t)r;
#endif
}

char *__std_serial_read(int64_t handle, int64_t max_bytes) {
	if (handle <= 0 || max_bytes <= 0) return bazic_strdup("");
	if (max_bytes > 65536) max_bytes = 65536;
	char *buf = (char *)malloc((size_t)max_bytes + 1);
	if (!buf) return bazic_strdup("");
#ifdef _WIN32
	DWORD got = 0;
	if (!ReadFile((HANDLE)(uintptr_t)handle, buf, (DWORD)max_bytes, &got, NULL)) got = 0;
	buf[got] = '\0';
#else
	ssize_t got = read((int)handle, buf, (size_t)max_bytes);
	if (got < 0) got = 0;
	buf[got] = '\0';
#endif
	char *out = bazic_strdup(buf);
	free(buf);
	return out;
}

bool __std_serial_close(int64_t handle) {
	if (handle <= 0) return false;
#ifdef _WIN32
	return CloseHandle((HANDLE)(uintptr_t)handle) != 0;
#else
	return close((int)handle) == 0;
#endif
}

int64_t __std_hw_bit_set(int64_t reg, int64_t bit) {
	if (bit < 0 || bit >= 64) return reg;
	return (int64_t)((uint64_t)reg | ((uint64_t)1ULL << (unsigned)bit));
}

int64_t __std_hw_bit_clear(int64_t reg, int64_t bit) {
	if (bit < 0 || bit >= 64) return reg;
	return (int64_t)((uint64_t)reg & ~((uint64_t)1ULL << (unsigned)bit));
}

bool __std_hw_bit_get(int64_t reg, int64_t bit) {
	if (bit < 0 || bit >= 64) return false;
	return (((uint64_t)reg >> (unsigned)bit) & 1ULL) != 0;
}

int64_t __std_hw_crc16(char *data) {
	if (!data) return 0;
	uint16_t crc = 0xFFFF;
	for (const uint8_t *p = (const uint8_t *)data; *p; p++) {
		crc ^= (uint16_t)(*p) << 8;
		for (int j = 0; j < 8; j++) {
			if (crc & 0x8000) crc = (uint16_t)((crc << 1) ^ 0x1021);
			else crc <<= 1;
		}
	}
	return (int64_t)crc;
}

int64_t __std_hw_crc32(char *data) {
	if (!data) return 0;
	uint32_t crc = 0xFFFFFFFFu;
	for (const uint8_t *p = (const uint8_t *)data; *p; p++) {
		crc ^= (uint32_t)(*p);
		for (int j = 0; j < 8; j++) {
			if (crc & 1u) crc = (crc >> 1) ^ 0xEDB88320u;
			else crc >>= 1;
		}
	}
	return (int64_t)(~crc);
}
#endif /* !BAZIC_RT_CORE_ONLY (GFX / Audio / Hardware) */
