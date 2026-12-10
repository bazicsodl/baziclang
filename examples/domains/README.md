# Bazic-Lang Domain Starter Frameworks

This directory contains verified, runnable starter templates demonstrating Bazic-Lang across four target application domains:

| Domain | Path | Key Capabilities Exercised |
|---|---|---|
| Full-Stack Web SSR | [`web_ssr/`](web_ssr/) | HTML Server-Side Rendering, JSON API routing, structured logging (`std/json`, `std/log`, `std/http`) |
| AI / ML Tensor FFI | [`ai_tensor/`](ai_tensor/) | Native C11 `matmul` / `relu` / `dot` tensor kernels via `extern "C" fn` on LLVM `-O2` |
| Mobile Embedding | [`mobile_embed/`](mobile_embed/) | `--emit staticlib` (`.a` + auto-generated `.h`) with Android NDK JNI + iOS Swift wrappers |
| Robotics Control | [`robotics_control/`](robotics_control/) | Closed-loop PID controller driving a C hardware abstraction layer (`sensor_hal.c`) via `extern "C" fn` |

All four templates are continuously compiled and executed by `go test ./internal/compiler -run TestDomainExamples`.
