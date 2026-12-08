package intrinsics

import "strings"

func GoStdConcurrencyNetProcHelperCode() string {
	var b strings.Builder
	// Mutex handles
	b.WriteString(`var __std_sync_mu sync.Mutex
var __std_sync_seq int64
var __std_mutexes = map[int64]*sync.Mutex{}

func __std_mutex_new() int64 {
	__std_sync_mu.Lock()
	defer __std_sync_mu.Unlock()
	__std_sync_seq++
	id := __std_sync_seq
	__std_mutexes[id] = &sync.Mutex{}
	return id
}
func __std_mutex_lock(id int64) {
	__std_sync_mu.Lock()
	m := __std_mutexes[id]
	__std_sync_mu.Unlock()
	if m != nil {
		m.Lock()
	}
}
func __std_mutex_unlock(id int64) {
	__std_sync_mu.Lock()
	m := __std_mutexes[id]
	__std_sync_mu.Unlock()
	if m != nil {
		m.Unlock()
	}
}
func __std_mutex_free(id int64) {
	__std_sync_mu.Lock()
	delete(__std_mutexes, id)
	__std_sync_mu.Unlock()
}

// Channels
type __std_chan_box struct {
	mu     sync.Mutex
	closed bool
	ch     chan string
}
var __std_chans = map[int64]*__std_chan_box{}

func __std_chan_new(capacity int64) int64 {
	if capacity < 0 {
		capacity = 0
	}
	__std_sync_mu.Lock()
	defer __std_sync_mu.Unlock()
	__std_sync_seq++
	id := __std_sync_seq
	__std_chans[id] = &__std_chan_box{ch: make(chan string, int(capacity))}
	return id
}
func __std_chan_send(id int64, msg string) bool {
	__std_sync_mu.Lock()
	box := __std_chans[id]
	__std_sync_mu.Unlock()
	if box == nil {
		return false
	}
	box.mu.Lock()
	if box.closed {
		box.mu.Unlock()
		return false
	}
	ch := box.ch
	box.mu.Unlock()
	defer func() { _ = recover() }()
	ch <- msg
	return true
}
func __std_chan_recv(id int64) Result[string, Error] {
	__std_sync_mu.Lock()
	box := __std_chans[id]
	__std_sync_mu.Unlock()
	if box == nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: "invalid channel"}}
	}
	v, ok := <-box.ch
	if !ok {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: "channel closed"}}
	}
	return Result[string, Error]{Is_ok: true, Value: v, Err: Error{Message: ""}}
}
func __std_chan_close(id int64) {
	__std_sync_mu.Lock()
	box := __std_chans[id]
	__std_sync_mu.Unlock()
	if box == nil {
		return
	}
	box.mu.Lock()
	if !box.closed {
		box.closed = true
		close(box.ch)
	}
	box.mu.Unlock()
}

// Threads
var __std_threads = map[int64]chan struct{}{}

func __std_thread_spawn(task func()) int64 {
	done := make(chan struct{})
	__std_sync_mu.Lock()
	__std_sync_seq++
	id := __std_sync_seq
	__std_threads[id] = done
	__std_sync_mu.Unlock()
	go func() {
		defer close(done)
		if task != nil {
			task()
		}
	}()
	return id
}
func __std_thread_join(id int64) bool {
	__std_sync_mu.Lock()
	done, ok := __std_threads[id]
	delete(__std_threads, id)
	__std_sync_mu.Unlock()
	if !ok {
		return false
	}
	<-done
	return true
}

// Raw TCP & UDP sockets
var __std_net_mu sync.Mutex
var __std_net_seq int64
var __std_tcp_listeners = map[int64]net.Listener{}
var __std_tcp_conns = map[int64]net.Conn{}
var __std_udp_conns = map[int64]*net.UDPConn{}

func __std_tcp_listen(addr string) Result[int64, Error] {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	__std_net_mu.Lock()
	__std_net_seq++
	id := __std_net_seq
	__std_tcp_listeners[id] = ln
	__std_net_mu.Unlock()
	return Result[int64, Error]{Is_ok: true, Value: id, Err: Error{Message: ""}}
}
func __std_tcp_local_addr(id int64) Result[string, Error] {
	__std_net_mu.Lock()
	ln := __std_tcp_listeners[id]
	__std_net_mu.Unlock()
	if ln == nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: "invalid listener"}}
	}
	return Result[string, Error]{Is_ok: true, Value: ln.Addr().String(), Err: Error{Message: ""}}
}
func __std_tcp_accept(id int64) Result[int64, Error] {
	__std_net_mu.Lock()
	ln := __std_tcp_listeners[id]
	__std_net_mu.Unlock()
	if ln == nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: "invalid listener"}}
	}
	conn, err := ln.Accept()
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	__std_net_mu.Lock()
	__std_net_seq++
	cid := __std_net_seq
	__std_tcp_conns[cid] = conn
	__std_net_mu.Unlock()
	return Result[int64, Error]{Is_ok: true, Value: cid, Err: Error{Message: ""}}
}
func __std_tcp_connect(addr string) Result[int64, Error] {
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	__std_net_mu.Lock()
	__std_net_seq++
	cid := __std_net_seq
	__std_tcp_conns[cid] = conn
	__std_net_mu.Unlock()
	return Result[int64, Error]{Is_ok: true, Value: cid, Err: Error{Message: ""}}
}
func __std_tcp_write(id int64, data string) Result[int64, Error] {
	__std_net_mu.Lock()
	conn := __std_tcp_conns[id]
	__std_net_mu.Unlock()
	if conn == nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: "invalid connection"}}
	}
	n, err := conn.Write([]byte(data))
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: int64(n), Err: Error{Message: err.Error()}}
	}
	return Result[int64, Error]{Is_ok: true, Value: int64(n), Err: Error{Message: ""}}
}
func __std_tcp_read(id int64, maxBytes int64) Result[string, Error] {
	__std_net_mu.Lock()
	conn := __std_tcp_conns[id]
	__std_net_mu.Unlock()
	if conn == nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: "invalid connection"}}
	}
	if maxBytes <= 0 {
		maxBytes = 4096
	}
	buf := make([]byte, int(maxBytes))
	n, err := conn.Read(buf)
	if err != nil && err != io.EOF {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	return Result[string, Error]{Is_ok: true, Value: string(buf[:n]), Err: Error{Message: ""}}
}
func __std_tcp_close(id int64) {
	__std_net_mu.Lock()
	if ln, ok := __std_tcp_listeners[id]; ok {
		delete(__std_tcp_listeners, id)
		__std_net_mu.Unlock()
		_ = ln.Close()
		return
	}
	if conn, ok := __std_tcp_conns[id]; ok {
		delete(__std_tcp_conns, id)
		__std_net_mu.Unlock()
		_ = conn.Close()
		return
	}
	__std_net_mu.Unlock()
}
func __std_udp_bind(addr string) Result[int64, Error] {
	uaddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	conn, err := net.ListenUDP("udp", uaddr)
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	__std_net_mu.Lock()
	__std_net_seq++
	id := __std_net_seq
	__std_udp_conns[id] = conn
	__std_net_mu.Unlock()
	return Result[int64, Error]{Is_ok: true, Value: id, Err: Error{Message: ""}}
}
func __std_udp_local_addr(id int64) Result[string, Error] {
	__std_net_mu.Lock()
	conn := __std_udp_conns[id]
	__std_net_mu.Unlock()
	if conn == nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: "invalid udp socket"}}
	}
	return Result[string, Error]{Is_ok: true, Value: conn.LocalAddr().String(), Err: Error{Message: ""}}
}
func __std_udp_send_to(id int64, addr string, data string) Result[int64, Error] {
	__std_net_mu.Lock()
	conn := __std_udp_conns[id]
	__std_net_mu.Unlock()
	if conn == nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: "invalid udp socket"}}
	}
	uaddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	n, err := conn.WriteToUDP([]byte(data), uaddr)
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	return Result[int64, Error]{Is_ok: true, Value: int64(n), Err: Error{Message: ""}}
}
func __std_udp_recv_from(id int64, maxBytes int64) Result[string, Error] {
	__std_net_mu.Lock()
	conn := __std_udp_conns[id]
	__std_net_mu.Unlock()
	if conn == nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: "invalid udp socket"}}
	}
	if maxBytes <= 0 {
		maxBytes = 4096
	}
	buf := make([]byte, int(maxBytes))
	n, remote, err := conn.ReadFromUDP(buf)
	if err != nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	return Result[string, Error]{Is_ok: true, Value: remote.String() + "\n" + string(buf[:n]), Err: Error{Message: ""}}
}
func __std_udp_close(id int64) {
	__std_net_mu.Lock()
	conn, ok := __std_udp_conns[id]
	delete(__std_udp_conns, id)
	__std_net_mu.Unlock()
	if ok && conn != nil {
		_ = conn.Close()
	}
}

// Subprocess execution
func __std_proc_exec(command string, argsNL string) Result[string, Error] {
	var args []string
	if argsNL != "" {
		args = strings.Split(argsNL, "\n")
	}
	cmd := exec.Command(command, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
		} else {
			return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
		}
	}
	outStr := stdout.String()
	errStr := stderr.String()
	packed := strconv.Itoa(exitCode) + "\n" + strconv.Itoa(len(outStr)) + "\n" + outStr + errStr
	return Result[string, Error]{Is_ok: true, Value: packed, Err: Error{Message: ""}}
}
`)
	return b.String()
}

func GoStdRegexHelperCode() string {
	return `func __std_regex_match(pattern string, text string) Result[bool, Error] {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return Result[bool, Error]{Is_ok: false, Value: false, Err: Error{Message: err.Error()}}
	}
	return Result[bool, Error]{Is_ok: true, Value: re.MatchString(text), Err: Error{Message: ""}}
}
func __std_regex_find(pattern string, text string) Result[string, Error] {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	return Result[string, Error]{Is_ok: true, Value: re.FindString(text), Err: Error{Message: ""}}
}
func __std_regex_replace(pattern string, text string, repl string) Result[string, Error] {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	return Result[string, Error]{Is_ok: true, Value: re.ReplaceAllString(text, repl), Err: Error{Message: ""}}
}
`
}

func GoStdCompressHelperCode() string {
	return `func __std_gzip_compress_b64(data string) Result[string, Error] {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	if _, err := gw.Write([]byte(data)); err != nil {
		_ = gw.Close()
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	if err := gw.Close(); err != nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	return Result[string, Error]{Is_ok: true, Value: base64.StdEncoding.EncodeToString(buf.Bytes()), Err: Error{Message: ""}}
}
func __std_gzip_decompress_b64(b64 string) Result[string, Error] {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	gr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	defer gr.Close()
	out, err := io.ReadAll(gr)
	if err != nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	return Result[string, Error]{Is_ok: true, Value: string(out), Err: Error{Message: ""}}
}
`
}
