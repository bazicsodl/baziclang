package bindgen

import (
	"strings"
	"testing"
)

func TestBindgenParsesCHeaderToBazicExternC(t *testing.T) {
	header := `
#ifndef FASTVEC_H
#define FASTVEC_H
#include <stdint.h>
#include <stdbool.h>

/* Block comment with fake fn: int bogus(int x); */
// Line comment with fake fn: void bogus2(void);

#ifdef __cplusplus
extern "C" {
#endif

typedef struct FastVec FastVec;

__declspec(dllexport) int64_t fastvec_fma(int64_t a, int64_t b, int64_t c);
double fastvec_dot2(double x1, double y1, double x2, double y2);
int64_t fastvec_strlen(const char *s);
bool fastvec_is_positive(int64_t n);
void fastvec_noop(void);
int64_t fastvec_unnamed(int64_t, const char *);
void *fastvec_create(size_t cap);
int fastvec_printf(const char *fmt, ...);

#ifdef __cplusplus
}
#endif
#endif
`
	res, err := Generate(header, Options{HeaderName: "fastvec.h", Public: true})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if len(res.Functions) != 7 {
		t.Fatalf("expected 7 functions, got %d:\n%s", len(res.Functions), res.Code)
	}
	wantLines := []string{
		`pub extern "C" fn fastvec_fma(a: int, b: int, c: int): int`,
		`pub extern "C" fn fastvec_dot2(x1: float, y1: float, x2: float, y2: float): float`,
		`pub extern "C" fn fastvec_strlen(s: string): int`,
		`pub extern "C" fn fastvec_is_positive(n: int): bool`,
		`pub extern "C" fn fastvec_noop(): void`,
		`pub extern "C" fn fastvec_unnamed(arg0: int, arg1: string): int`,
		`pub extern "C" fn fastvec_create(cap: int): int`,
	}
	for _, want := range wantLines {
		if !strings.Contains(res.Code, want) {
			t.Fatalf("expected generated bindings to contain %q, got:\n%s", want, res.Code)
		}
	}
	if len(res.Skipped) == 0 || !strings.Contains(res.Skipped[0], "variadic") {
		t.Fatalf("expected variadic function to be skipped with reason, got %v", res.Skipped)
	}
}

func TestBindgenPrefixAndKeywordSanitization(t *testing.T) {
	header := `
int64_t mylib_compute(int64_t type, int64_t in);
int64_t other_fn(int64_t x);
`
	res, err := Generate(header, Options{HeaderName: "mylib.h", Prefix: "mylib_"})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if len(res.Functions) != 1 {
		t.Fatalf("expected 1 filtered function, got %d:\n%s", len(res.Functions), res.Code)
	}
	want := `extern "C" fn mylib_compute(arg0: int, arg1: int): int`
	if !strings.Contains(res.Code, want) {
		t.Fatalf("expected sanitized keywords %q, got:\n%s", want, res.Code)
	}
}
