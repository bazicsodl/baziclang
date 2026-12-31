package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"baziclang/internal/pkgm"
)

func TestV11SystemsMemAndDynamicPlugin(t *testing.T) {
	if _, err := findTool("clang", "BAZIC_CLANG"); err != nil {
		t.Skipf("clang unavailable: %v", err)
	}
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("project root: %v", err)
	}
	t.Setenv("BAZIC_HOME", root)
	tmp := t.TempDir()
	if err := pkgm.Init(tmp, "v11_systems_test"); err != nil {
		t.Fatal(err)
	}
	if err := pkgm.AddDep(tmp, "std", filepath.Join(root, "std")); err != nil {
		t.Fatal(err)
	}
	if err := pkgm.Sync(tmp); err != nil {
		t.Fatal(err)
	}

	// 1. Build a native Bazic shared plugin (.dll / .so / .dylib)
	pluginSrc := filepath.Join(tmp, "math_plugin.bz")
	if err := os.WriteFile(pluginSrc, []byte(`
pub fn plugin_add_mul(a: int, b: int): int {
	return (a + b) * 3;
}

pub fn plugin_square_f(x: float): float {
	return x * x;
}
`), 0644); err != nil {
		t.Fatal(err)
	}

	ext := ".so"
	if runtime.GOOS == "windows" {
		ext = ".dll"
	} else if runtime.GOOS == "darwin" {
		ext = ".dylib"
	}
	pluginOut := filepath.Join(tmp, "math_plugin"+ext)
	if err := Build(BuildOptions{
		Input:   pluginSrc,
		Out:     pluginOut,
		Target:  "native",
		Backend: "llvm",
		Emit:    "sharedlib",
	}); err != nil {
		t.Fatalf("Build sharedlib failed: %v", err)
	}

	// 2. Build a native Bazic host app testing std/mem (C-ABI packing, volatile MMIO) + std/plugin
	hostSrc := filepath.Join(tmp, "host.bz")
	escapedPlugin := strings.ReplaceAll(pluginOut, `\`, `\\`)
	hostCode := `import "std";

fn main(): void {
	// Test fixed-width C-ABI memory packing (std/mem)
	let buf = mem_alloc(64);
	mem_write_u8(buf, 0, 255);
	mem_write_u16(buf, 2, 65000);
	mem_write_u32(buf, 4, 305419896);
	mem_write_i32(buf, 8, -42);
	mem_write_i64(buf, 16, 9876543210);
	mem_write_f32(buf, 24, 3.5);
	mem_write_f64(buf, 32, 6.25);

	// Test volatile MMIO read/write on buffer address
	mem_write_volatile_u32(buf + 40, 123456);
	let mmio = mem_read_volatile_u32(buf + 40);

	// Test C-string interop
	let cs = mem_cstr_from_string("BazicSystems");
	let roundtrip = mem_string_from_cstr(cs);
	mem_free(cs);

	let u8v = mem_read_u8(buf, 0);
	let u16v = mem_read_u16(buf, 2);
	let u32v = mem_read_u32(buf, 4);
	let i32v = mem_read_i32(buf, 8);
	let i64v = mem_read_i64(buf, 16);
	let f32v = mem_read_f32(buf, 24);
	let f64v = mem_read_f64(buf, 32);
	mem_free(buf);

	// Test dynamic plugin loading (.dll / .so)
	let h = plugin_open("` + escapedPlugin + `");
	let fn_add = plugin_sym(h, "plugin_add_mul");
	let fn_sq = plugin_sym(h, "plugin_square_f");
	let r1 = plugin_call_i64_2(fn_add, 4, 6);
	let r2 = plugin_call_f64_1(fn_sq, 2.5);
	let closed = plugin_close(h);

	println("MEM:" + str(u8v) + ":" + str(u16v) + ":" + str(u32v) + ":" + str(i32v) + ":" + str(i64v) + ":" + str(mmio) + ":" + roundtrip);
	if f32v > 3.49 && f32v < 3.51 && f64v > 6.24 && f64v < 6.26 {
		println("FLOAT:OK");
	}
	if r1 == 30 && r2 > 6.24 && r2 < 6.26 && closed {
		println("PLUGIN:OK");
	}
}
`
	if err := os.WriteFile(hostSrc, []byte(hostCode), 0644); err != nil {
		t.Fatal(err)
	}

	exeName := "host"
	if runtime.GOOS == "windows" {
		exeName += ".exe"
	}
	hostExe := filepath.Join(tmp, exeName)
	if err := Build(BuildOptions{
		Input:   hostSrc,
		Out:     hostExe,
		Target:  "native",
		Backend: "llvm",
	}); err != nil {
		t.Fatalf("Build host failed: %v", err)
	}

	out, err := exec.Command(hostExe).CombinedOutput()
	if err != nil {
		t.Fatalf("host exec failed: %v\n%s", err, string(out))
	}
	got := string(out)
	for _, want := range []string{
		"MEM:255:65000:305419896:-42:9876543210:123456:BazicSystems",
		"FLOAT:OK",
		"PLUGIN:OK",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in output:\n%s", want, got)
		}
	}
}

func TestV11GfxAudioHardwareNativeLLVM(t *testing.T) {
	if _, err := findTool("clang", "BAZIC_CLANG"); err != nil {
		t.Skipf("clang unavailable: %v", err)
	}
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("project root: %v", err)
	}
	t.Setenv("BAZIC_HOME", root)

	tmp := t.TempDir()
	if err := pkgm.Init(tmp, "v11_gfx_audio_hw"); err != nil {
		t.Fatal(err)
	}
	if err := pkgm.AddDep(tmp, "std", filepath.Join(root, "std")); err != nil {
		t.Fatal(err)
	}
	if err := pkgm.Sync(tmp); err != nil {
		t.Fatal(err)
	}

	src := filepath.Join(tmp, "main.bz")
	code := `import "std";

fn main(): void {
	// 1. GPU Graphics 2D + 3D + Texture + Input (headless CI mode)
	let win = gfx_init("Bazic GPU Test", 640, 480, 60);
	let tex_buf = mem_alloc(16);
	mem_write_u32(tex_buf, 0, 4294967295);
	let tex = gfx_texture_create(2, 2, tex_buf);
	mem_free(tex_buf);

	let frames = 0;
	while frames < 3 && gfx_poll() {
		gfx_begin_frame();
		gfx_clear(10, 12, 18);
		gfx_begin_3d(60.0, 0.0, 4.0, 8.0, 0.0, 0.0, 0.0);
		gfx_grid_3d(10, 1.0);
		gfx_cube_3d(0.0, 0.5, 0.0, 1.0, 1.0, 1.0, 45.0, 249, 115, 22);
		gfx_end_3d();
		gfx_rect(10.0, 10.0, 100.0, 40.0, 249, 115, 22, 255);
		gfx_rect_outline(10.0, 10.0, 100.0, 40.0, 2.0, 255, 255, 255, 255);
		gfx_circle(320.0, 240.0, 24.0, 56, 189, 248, 255);
		gfx_line(0.0, 0.0, 640.0, 480.0, 1.5, 255, 255, 255, 180);
		gfx_triangle(100.0, 100.0, 140.0, 100.0, 120.0, 60.0, 34, 197, 94, 255);
		gfx_text(20.0, 20.0, "BAZIC GPU 60FPS", 2.0, 255, 255, 255);
		gfx_texture_draw(tex, 50.0, 50.0, 32.0, 32.0);
		gfx_end_frame();
		frames = frames + 1;
	}
	let w = gfx_width();
	let h = gfx_height();
	let dt = gfx_delta_time();
	gfx_close();

	// 2. Native Audio Synth
	let a_ok = audio_init(44100);
	let t1 = audio_play_tone(440.0, 40, 0.4, AUDIO_WAVE_SINE);
	let t2 = audio_play_tone(880.0, 40, 0.3, AUDIO_WAVE_SQUARE);
	audio_close();

	// 3. Hardware Bitwise Registers, CRC16/CRC32 & Serial API
	let reg = hw_bit_set(0, 3);
	reg = hw_bit_set(reg, 7);
	let b3 = hw_bit_get(reg, 3);
	reg = hw_bit_clear(reg, 3);
	let b3_after = hw_bit_get(reg, 3);
	let crc16 = hw_crc16("123456789");
	let crc32 = hw_crc32("123456789");
	let bad_ser = serial_open("NONEXISTENT_COM_999", 115200);

	if win > 0 && tex > 0 && frames == 3 && w == 640 && h == 480 && dt > 0.0 {
		println("GFX:OK");
	}
	if a_ok && t1 && t2 {
		println("AUDIO:OK");
	}
	// Standard IEEE CRC-32 of "123456789" is 0xCBF43926 = 3421780262; CRC-16-CCITT = 0x29B1 = 10673
	if b3 && !b3_after && reg == 128 && crc16 == 10673 && crc32 == 3421780262 && bad_ser < 0 {
		println("HARDWARE:OK");
	} else {
		println("HARDWARE:FAIL:" + str(reg) + ":" + str(crc16) + ":" + str(crc32));
	}
}
`
	if err := os.WriteFile(src, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}
	exeName := "gfx_test"
	if runtime.GOOS == "windows" {
		exeName += ".exe"
	}
	exe := filepath.Join(tmp, exeName)
	if err := Build(BuildOptions{Input: src, Out: exe, Target: "native", Backend: "llvm"}); err != nil {
		t.Fatalf("Build gfx/audio/hw failed: %v", err)
	}
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), "BAZIC_GFX_HEADLESS=1", "BAZIC_AUDIO_HEADLESS=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("exec failed: %v\n%s", err, string(out))
	}
	got := string(out)
	for _, want := range []string{"GFX:OK", "AUDIO:OK", "HARDWARE:OK"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in output:\n%s", want, got)
		}
	}
}

func TestV11BareMetalNoStdObjectEmit(t *testing.T) {
	if _, err := findTool("clang", "BAZIC_CLANG"); err != nil {
		t.Skipf("clang unavailable: %v", err)
	}
	tmp := t.TempDir()
	fwSrc := filepath.Join(tmp, "firmware.bz")
	if err := os.WriteFile(fwSrc, []byte(`
pub fn pid_step(target: int, current: int, kp: int): int {
	let err = target - current;
	return err * kp;
}

pub fn pwm_clamp(val: int, lo: int, hi: int): int {
	if val < lo { return lo; }
	if val > hi { return hi; }
	return val;
}
`), 0644); err != nil {
		t.Fatal(err)
	}

	// Native bare-metal .o object (zero OS/ARC runtime)
	objOut := filepath.Join(tmp, "firmware.o")
	if err := Build(BuildOptions{
		Input:   fwSrc,
		Out:     objOut,
		Target:  "native",
		Backend: "llvm",
		Emit:    "obj",
		NoStd:   true,
	}); err != nil {
		t.Fatalf("bare-metal obj build failed: %v", err)
	}
	fi, err := os.Stat(objOut)
	if err != nil || fi.Size() < 128 {
		t.Fatalf("expected valid .o object file, got err=%v size=%d", err, fi.Size())
	}

	// Cross-compile to ARM64 bare-metal ELF object (aarch64-unknown-none-elf)
	armObj := filepath.Join(tmp, "firmware_arm64.o")
	if err := Build(BuildOptions{
		Input:   fwSrc,
		Out:     armObj,
		Target:  "aarch64-unknown-none-elf",
		Backend: "llvm",
		Emit:    "obj",
		NoStd:   true,
	}); err != nil {
		t.Fatalf("ARM64 bare-metal cross-compile failed: %v", err)
	}
	armInfo, err := os.Stat(armObj)
	if err != nil || armInfo.Size() < 128 {
		t.Fatalf("expected valid ARM64 .o object file, got err=%v size=%d", err, armInfo.Size())
	}
}
