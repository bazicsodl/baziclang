package cli

import (
	"flag"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"baziclang/internal/compiler"
)

// DevReloadHub broadcasts Server-Sent Events (SSE) to connected browsers whenever
// `bazic dev` finishes rebuilding and restarting a Bazic application.
type DevReloadHub struct {
	mu      sync.Mutex
	clients map[chan struct{}]struct{}
}

func NewDevReloadHub() *DevReloadHub {
	return &DevReloadHub{clients: map[chan struct{}]struct{}{}}
}

func (h *DevReloadHub) Broadcast() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.clients {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (h *DevReloadHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.clients, ch)
		h.mu.Unlock()
	}()
	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			_, _ = fmt.Fprint(w, "data: reload\n\n")
			flusher.Flush()
		}
	}
}

type bzFileStamp struct {
	Size    int64
	ModUnix int64
}

func SnapshotBZFiles(root string) (map[string]bzFileStamp, error) {
	out := map[string]bzFileStamp{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == ".bazic" || name == "node_modules" || name == "dist" || name == "build" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".bz") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		out[path] = bzFileStamp{Size: info.Size(), ModUnix: info.ModTime().UnixNano()}
		return nil
	})
	return out, err
}

func HasBZChanged(prev, next map[string]bzFileStamp) bool {
	if len(prev) != len(next) {
		return true
	}
	for k, v := range next {
		if pv, ok := prev[k]; !ok || pv != v {
			return true
		}
	}
	return false
}

func devCmd(binaryName string, defaultBackend string, args []string) int {
	args = normalizeArgs(args, map[string]bool{
		"--backend":     true,
		"--reload-port": true,
		"--interval":    true,
	})
	fs := flag.NewFlagSet("dev", flag.ExitOnError)
	backend := fs.String("backend", defaultBackend, "backend: llvm|go")
	reloadPort := fs.Int("reload-port", 35729, "SSE live-reload port")
	intervalMs := fs.Int("interval", 350, "file poll interval in ms")
	_ = fs.Parse(args)

	input, err := defaultInputIfMissing(fs.NArg(), fs.Arg(0))
	if err != nil {
		return die(fmt.Sprintf("usage: %s dev [--backend llvm|go] [--reload-port 35729] [file.bz|dir]", binaryName))
	}
	watchDir := input
	if info, err := os.Stat(input); err == nil && !info.IsDir() {
		watchDir = filepath.Dir(input)
	}
	if !runtimeAvailableForInput(input) && *backend == "llvm" {
		*backend = "go"
	}

	hub := NewDevReloadHub()
	reloadURL := fmt.Sprintf("http://127.0.0.1:%d/events", *reloadPort)
	srv := &http.Server{
		Addr:    fmt.Sprintf("127.0.0.1:%d", *reloadPort),
		Handler: http.HandlerFunc(hub.ServeHTTP),
	}
	go func() { _ = srv.ListenAndServe() }()
	defer srv.Close()

	tmpDir, err := os.MkdirTemp("", "bazic-dev-*")
	if err != nil {
		return die(err.Error())
	}
	defer os.RemoveAll(tmpDir)

	exeExt := ""
	if runtime.GOOS == "windows" {
		exeExt = ".exe"
	}

	var curCmd *exec.Cmd
	stopCur := func() {
		if curCmd != nil && curCmd.Process != nil {
			_ = curCmd.Process.Kill()
			_, _ = curCmd.Process.Wait()
			curCmd = nil
		}
	}
	defer stopCur()

	buildSeq := 0
	rebuildAndRun := func() {
		stopCur()
		buildSeq++
		outExe := filepath.Join(tmpDir, fmt.Sprintf("dev_%d%s", buildSeq, exeExt))
		start := time.Now()
		fmt.Printf("[bazic dev] building %s (%s)...\n", input, *backend)
		err := compiler.Build(compiler.BuildOptions{
			Input:   input,
			Out:     outExe,
			Target:  "native",
			Backend: *backend,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "[bazic dev] build error: %v\n", err)
			return
		}
		fmt.Printf("[bazic dev] built in %v — launching (live reload: %s)\n", time.Since(start).Round(time.Millisecond), reloadURL)
		cmd := exec.Command(outExe)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Env = append(os.Environ(), "BAZIC_DEV_RELOAD="+reloadURL)
		if err := cmd.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "[bazic dev] start error: %v\n", err)
			return
		}
		curCmd = cmd
		hub.Broadcast()
	}

	prev, _ := SnapshotBZFiles(watchDir)
	rebuildAndRun()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	ticker := time.NewTicker(time.Duration(*intervalMs) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-sigCh:
			fmt.Println("\n[bazic dev] shutting down...")
			stopCur()
			return 0
		case <-ticker.C:
			next, err := SnapshotBZFiles(watchDir)
			if err != nil {
				continue
			}
			if HasBZChanged(prev, next) {
				prev = next
				fmt.Println("[bazic dev] change detected — rebuilding...")
				rebuildAndRun()
			}
		}
	}
}

func templateMainSource(tpl, projectName string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(tpl)) {
	case "", "cli":
		return defaultMainTemplate(), nil
	case "web":
		return fmt.Sprintf(`import "std"

fn main(): void {
    let app = webapp_new(%q)
    let store = app.store
    ui_store_write_int(store, "clicks", 0)

    app = webapp_page(app, "/", fn(_: WebCtx): VNode {
        let clicks = ui_store_read_int(store, "clicks", 0)
        return bz_container([
            bz_hero(
                "Bazic Native Web",
                %q,
                "Full-stack SSR + live reactive hydration compiled straight to native machine code.",
                [
                    bz_button("Clicks: " + str(clicks), "primary", "inc"),
                    bz_button("Reset", "ghost", "reset")
                ]
            )
        ])
    })

    app = webapp_action(app, "inc", fn(_: WebCtx): void {
        let _ = ui_store_inc(store, "clicks", 1)
    })
    app = webapp_action(app, "reset", fn(_: WebCtx): void {
        ui_store_write_int(store, "clicks", 0)
    })

    let _ = webapp_listen(app, "127.0.0.1:3000")
}
`, projectName, "Welcome to "+projectName), nil
	case "desktop":
		return fmt.Sprintf(`import "std"

fn main(): void {
    let win = gui_window(%q, 640, 420)
    let clicks = signal_new(0)
    let status = gui_label(win, "Ready (Clicks: 0)", 24, 24, 360, 28)
    let _ = gui_button(win, "Click Me", 24, 64, 140, 34, fn(): void {
        let next = signal_get(clicks) + 1
        signal_set(clicks, next)
        let _ = gui_set_text(status, "Clicked natively: " + str(next))
    })
    let _ = gui_show(win)
    let _ = gui_run()
}
`, projectName), nil
	case "api":
		return fmt.Sprintf(`import "std"

fn main(): void {
    let app = webapp_new(%q)
    app = webapp_api(app, "GET", "/api/health", fn(_: WebCtx): WebResp {
        return web_resp_json(200, "{\"ok\":true,\"service\":\"" + json_escape(%q) + "\"}")
    })
    app = webapp_api(app, "GET", "/api/users/:id", fn(ctx: WebCtx): WebResp {
        let uid = "0"
        if ctx.params.has("id") {
            uid = ctx.params["id"]
        }
        return web_resp_json(200, "{\"id\":\"" + json_escape(uid) + "\"}")
    })
    let _ = webapp_listen(app, "127.0.0.1:8080")
}
`, projectName, projectName), nil
	default:
		return "", fmt.Errorf("unknown template '%s' (expected cli|web|desktop|api)", tpl)
	}
}
