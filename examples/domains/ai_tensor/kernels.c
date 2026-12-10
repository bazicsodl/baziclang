#include <stdint.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
    int64_t rows;
    int64_t cols;
    double *data;
} BazicTensor;

int64_t bazic_tensor_create(int64_t rows, int64_t cols) {
    if (rows <= 0 || cols <= 0) return 0;
    BazicTensor *t = (BazicTensor *)calloc(1, sizeof(BazicTensor));
    if (!t) return 0;
    t->rows = rows;
    t->cols = cols;
    t->data = (double *)calloc((size_t)(rows * cols), sizeof(double));
    if (!t->data) {
        free(t);
        return 0;
    }
    return (int64_t)(uintptr_t)t;
}

void bazic_tensor_free(int64_t handle) {
    BazicTensor *t = (BazicTensor *)(uintptr_t)handle;
    if (!t) return;
    free(t->data);
    free(t);
}

void bazic_tensor_set(int64_t handle, int64_t r, int64_t c, double val) {
    BazicTensor *t = (BazicTensor *)(uintptr_t)handle;
    if (!t || r < 0 || r >= t->rows || c < 0 || c >= t->cols) return;
    t->data[r * t->cols + c] = val;
}

double bazic_tensor_get(int64_t handle, int64_t r, int64_t c) {
    BazicTensor *t = (BazicTensor *)(uintptr_t)handle;
    if (!t || r < 0 || r >= t->rows || c < 0 || c >= t->cols) return 0.0;
    return t->data[r * t->cols + c];
}

int64_t bazic_tensor_matmul(int64_t a_handle, int64_t b_handle) {
    BazicTensor *a = (BazicTensor *)(uintptr_t)a_handle;
    BazicTensor *b = (BazicTensor *)(uintptr_t)b_handle;
    if (!a || !b || a->cols != b->rows) return 0;
    int64_t out_h = bazic_tensor_create(a->rows, b->cols);
    BazicTensor *out = (BazicTensor *)(uintptr_t)out_h;
    if (!out) return 0;
    for (int64_t i = 0; i < a->rows; i++) {
        for (int64_t k = 0; k < a->cols; k++) {
            double aik = a->data[i * a->cols + k];
            for (int64_t j = 0; j < b->cols; j++) {
                out->data[i * b->cols + j] += aik * b->data[k * b->cols + j];
            }
        }
    }
    return out_h;
}

void bazic_tensor_relu_inplace(int64_t handle) {
    BazicTensor *t = (BazicTensor *)(uintptr_t)handle;
    if (!t) return;
    int64_t n = t->rows * t->cols;
    for (int64_t i = 0; i < n; i++) {
        if (t->data[i] < 0.0) {
            t->data[i] = 0.0;
        }
    }
}

double bazic_tensor_sum(int64_t handle) {
    BazicTensor *t = (BazicTensor *)(uintptr_t)handle;
    if (!t) return 0.0;
    double acc = 0.0;
    int64_t n = t->rows * t->cols;
    for (int64_t i = 0; i < n; i++) {
        acc += t->data[i];
    }
    return acc;
}
