package intrinsics

import (
	"strings"
	"testing"
)

func TestGoStdRuntimeHelperCodeIncludesCoreHelpers(t *testing.T) {
	code := GoStdRuntimeHelperCode()
	for _, want := range []string{
		"func __std_read_file(path string) Result[string, Error]",
		"func __std_time_add_days(rfc3339 string, days int64) Result[string, Error]",
		"func __std_getenv(key string) Result[string, Error]",
		"func __std_path_join(a string, b string) string",
		"func __std_sb_new() string",
		"func __std_sb_append(handle string, s string) string",
		"func __std_sb_string(handle string) string",
		"func __std_sb_len(handle string) int64",
		"func __std_sb_clear(handle string) string",
		"func __std_strcat3(a string, b string, c string) string",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("expected helper code to include %q", want)
		}
	}
}

func TestGoHelperCodeIncludesUnsafeStringByteViews(t *testing.T) {
	code := GoHelperCode()
	for _, want := range []string{
		"func __std_string_bytes(s string) []byte",
		"return unsafe.Slice(unsafe.StringData(s), len(s))",
		"func __std_bytes_string(b []byte) string",
		"return unsafe.String(unsafe.SliceData(b), len(b))",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("expected core helper code to include %q", want)
		}
	}
}

func TestGoStdJSONWebHelperCodeIncludesTargetSpecificWebBindings(t *testing.T) {
	wasm := GoStdJSONWebHelperCode("wasm")
	if !strings.Contains(wasm, "bridge := js.Global().Get(\"BAZIC_WEB\")") {
		t.Fatalf("expected wasm helper code to use js bridge")
	}
	host := GoStdJSONWebHelperCode("native")
	if !strings.Contains(host, "web interop only supported in wasm") {
		t.Fatalf("expected non-wasm helper code to emit stub message")
	}
	if !strings.Contains(host, "func __std_json_get_float(s string, key string) Result[float64, Error]") {
		t.Fatalf("expected json helpers to be included in helper code")
	}
	for _, want := range []string{
		"enc.Encode(out, __std_string_bytes(s))",
		"n, err := enc.Decode(out, __std_string_bytes(s))",
		"return json.Valid(__std_string_bytes(s))",
		"Value: __std_bytes_string(out)",
	} {
		if !strings.Contains(host, want) {
			t.Fatalf("expected base64 helper code to include %q", want)
		}
	}
}

func TestGoStdHTTPHelperCodeIncludesTypedResponseAndHeaderHelpers(t *testing.T) {
	code := GoStdHTTPHelperCode("HttpResponse", true, true)
	for _, want := range []string{
		"func __std_http_get_opts(url string, connectTimeoutMs int64, timeoutMs int64, headers string, userAgent string, tlsInsecure bool, caBundle string) Result[string, Error]",
		"func __std_http_get_opts_resp(url string, connectTimeoutMs int64, timeoutMs int64, headers string, userAgent string, tlsInsecure bool, caBundle string) Result[HttpResponse, Error]",
		"func headerString(h http.Header) string",
		"func buildHTTPClient(connectTimeoutMs int64, timeoutMs int64, tlsInsecure bool, caBundle string) (*http.Client, error)",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("expected http helper code to include %q", want)
		}
	}
	plain := GoStdHTTPHelperCode("", false, false)
	if strings.Contains(plain, "__std_http_get_opts_resp") {
		t.Fatalf("did not expect typed response helpers without HttpResponse support")
	}
}

func TestGoStdCryptoSystemHelperCodeRespectsFeatureFlags(t *testing.T) {
	full := GoStdCryptoSystemHelperCode(true, true, true)
	for _, want := range []string{
		"func __std_open_url(url string) Result[bool, Error]",
		"func __std_sha256_hex(s string) string",
		"sum := sha256.Sum256(__std_string_bytes(s))",
		"type __std_hmacPads struct {",
		"type __std_hashState interface {",
		"func __std_hmac_sha256_cache(secret string) __std_hmacCache {",
		"cache.innerState, _ = h.MarshalBinary()",
		"_ = h.UnmarshalBinary(cache.innerState)",
		"func __std_hmac_sha256_sum(secret string, message []byte) [32]byte {",
		"func __std_hmac_sha256_hex(message string, secret string) string",
		"func __std_jwt_sign_hs256(headerJSON string, payloadJSON string, secret string) Result[string, Error]",
		"func __std_jwt_sign_hs256_prehdr(headerB64 string, payloadJSON string, secret string) Result[string, Error]",
		"return __std_jwt_sign_hs256_prehdr(base64.RawURLEncoding.EncodeToString(__std_string_bytes(headerJSON)), payloadJSON, secret)",
		"signing = append(signing, __std_string_bytes(headerB64)...)",
		"sig := __std_hmac_sha256_sum(secret, signing)",
		"token = enc.AppendEncode(token, sig[:])",
		"first := strings.IndexByte(token, '.')",
		"expectedDigest := __std_hmac_sha256_sum(secret, __std_string_bytes(signing))",
		"if !hmac.Equal(__std_string_bytes(sig), expected) {",
		"func __std_bcrypt_hash(password string, cost int64) Result[string, Error]",
	} {
		if !strings.Contains(full, want) {
			t.Fatalf("expected crypto/system helper code to include %q", want)
		}
	}
	minimal := GoStdCryptoSystemHelperCode(false, false, false)
	for _, unwanted := range []string{"__std_hmac_sha256_hex", "__std_jwt_sign_hs256", "__std_bcrypt_hash"} {
		if strings.Contains(minimal, unwanted) {
			t.Fatalf("did not expect %q without feature flag", unwanted)
		}
	}
}

func TestGoStdSessionHelperCodeIncludesCoreSessionOps(t *testing.T) {
	code := GoStdSessionHelperCode()
	for _, want := range []string{
		"func __std_session_init(path string) Result[bool, Error]",
		"func __std_session_put(path string, tokenHash string, userID string, expiresAt string) Result[bool, Error]",
		"func __std_session_get_user(path string, tokenHash string) Result[string, Error]",
		"func __std_session_delete(path string, tokenHash string) Result[bool, Error]",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("expected session helper code to include %q", want)
		}
	}
}

func TestGoStdDBHelperCodeIncludesCoreDBOps(t *testing.T) {
	code := GoStdDBHelperCode()
	for _, want := range []string{
		"func __std_db_exec(path string, sqlText string) Result[bool, Error]",
		"func normalizeDBDriver(driver string) string",
		"func parseSQLParams(params string) ([]any, error)",
		"func rowsToJSON(rows *sql.Rows) (string, error)",
		"func __std_db_exec_returning_id_with(driver string, dsn string, sqlText string) Result[int64, Error]",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("expected db helper code to include %q", want)
		}
	}
}

func TestGoHTTPServeAppHelperCodeIncludesRoutingAndEmptyCase(t *testing.T) {
	empty := GoHTTPServeAppHelperCode(nil, "ServerRequest", "ServerResponse")
	if !strings.Contains(empty, "no http handlers found") {
		t.Fatalf("expected empty app helper code to reject missing handlers")
	}
	handlers := []HTTPHandlerSpec{
		{
			Method: "GET",
			Segments: []HTTPRouteSegmentSpec{
				{Literal: "users"},
				{Param: "id", IsParam: true},
			},
			FuncName: "GET_users_p_id",
		},
	}
	code := GoHTTPServeAppHelperCode(handlers, "ServerRequest", "ServerResponse")
	for _, want := range []string{
		"func cookieString(cookies []*http.Cookie) string",
		"func __std_http_write_response(w http.ResponseWriter, resp ServerResponse)",
		"if method == \"GET\" && len(segs) == 2",
		"params = append(params, \"id=\"+segs[1])",
		"resp := GET_users_p_id(req)",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("expected app helper code to include %q", want)
		}
	}
}
