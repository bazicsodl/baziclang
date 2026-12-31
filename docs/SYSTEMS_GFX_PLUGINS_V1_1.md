# Bazic-Lang v1.1 — Systems, GPU Graphics, Audio, Hardware & Plugins Guide

Bazic-Lang v1.1 expands the native LLVM compiler and standard library into **systems programming**, **hardware-accelerated 2D/3D GPU games**, **real-time PCM audio synthesis**, **dynamic `.dll`/`.so` plugins**, **serial/UART hardware I/O**, and **bare-metal `--no-std` cross-compilation**.

---

## 1. Systems Memory, C-ABI Packing & Volatile MMIO (`std/mem.bz`)
- **Heap & Buffers**: `mem_alloc(size)`, `mem_realloc(ptr, new_size)`, `mem_free(ptr)`, `mem_copy(dst, src, size)`, `mem_zero(ptr, size)`
- **Fixed-Width C-ABI Accessors**: `mem_read_u8`/`mem_write_u8`, `u16`, `u32`, `i32`, `i64`, `f32`, `f64`
- **Volatile Memory-Mapped I/O**: `mem_read_volatile_u32(addr)`, `mem_write_volatile_u32(addr, val)`
- **C-String Interop**: `mem_cstr_from_string(s)`, `mem_string_from_cstr(ptr)`

## 2. Dynamic Plugin & Shared Library Loader (`std/plugin.bz`)
Compile any Bazic module as a native shared library:
```powershell
bazic build --backend llvm --emit sharedlib my_plugin.bz -o my_plugin.dll
```
Load and call it dynamically at runtime from any Bazic host binary:
```bazic
import "std";
let h = plugin_open("my_plugin.dll");
let f = plugin_sym(h, "plugin_add_mul");
let res = plugin_call_i64_2(f, 4, 6);
let _ = plugin_close(h);
```

## 3. Hardware-Accelerated OpenGL 2D/3D Graphics & Gamepad (`std/gfx.bz`)
Zero external DLLs required on Windows (`opengl32` + `WGL` + dynamic `XInput`):
- **Loop & Timing**: `gfx_init(title, w, h, fps)`, `gfx_poll()`, `gfx_begin_frame()`, `gfx_end_frame()`, `gfx_delta_time()`, `gfx_fps()`, `gfx_close()`
- **2D GPU Primitives & Textures**: `gfx_clear`, `gfx_rect`, `gfx_rect_outline`, `gfx_circle`, `gfx_line`, `gfx_triangle`, `gfx_text`, `gfx_texture_create`, `gfx_texture_draw`
- **3D GPU Rendering**: `gfx_begin_3d`, `gfx_end_3d`, `gfx_cube_3d`, `gfx_grid_3d`
- **Input**: `gfx_key_down`, `gfx_key_pressed`, `gfx_mouse_x/y/down`, `gfx_gamepad_connected`, `gfx_gamepad_axis`, `gfx_gamepad_button`
- **Playable Example**: [examples/neon_dodge_game/main.bz](../examples/neon_dodge_game/main.bz)

## 4. Real-Time Native Audio & Synth Engine (`std/audio.bz`)
Zero-dependency PCM audio via WinMM `waveOut`:
- `audio_init(44100)`, `audio_close()`
- `audio_play_tone(freq_hz, duration_ms, volume, wave_type)` (`AUDIO_WAVE_SINE`, `SQUARE`, `TRIANGLE`, `SAW`, `NOISE`)
- `audio_play_wav(path, volume)`, `audio_play_pcm(ptr, num_samples, sample_rate)`

## 5. Hardware, Serial/UART & Bare-Metal `--no-std` (`std/hardware.bz`)
- **Serial/UART Ports** (Arduino, ESP32, STM32, CNC, Robotics): `serial_open("COM3", 115200)`, `serial_write`, `serial_read`, `serial_close`
- **Bitwise Registers & Checksums**: `hw_bit_set`, `hw_bit_clear`, `hw_bit_get`, `hw_crc16`, `hw_crc32`
- **Bare-Metal Object Emission** (zero OS/ARC runtime):
```powershell
bazic build --backend llvm --no-std --target aarch64-unknown-none-elf firmware.bz -o firmware_arm64.o
```

## 6. Self-Hosted Package Registry (`axiom-registry`)
Installed automatically by `install.ps1` / `install.sh`:
```powershell
axiom-registry -addr :8787 -data-dir ./registry-data -token my-secret-token
```
