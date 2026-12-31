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
var __std_exec_completed int64

func __std_thread_spawn(task func()) int64 {
	done := make(chan struct{})
	__std_sync_mu.Lock()
	__std_sync_seq++
	id := __std_sync_seq
	__std_threads[id] = done
	__std_sync_mu.Unlock()
	go func() {
		defer func() {
			__std_sync_mu.Lock()
			__std_exec_completed++
			__std_sync_mu.Unlock()
			close(done)
		}()
		if task != nil {
			task()
		}
	}()
	return id
}
func __std_executor_stats() string {
	__std_sync_mu.Lock()
	c := __std_exec_completed
	__std_sync_mu.Unlock()
	return fmt.Sprintf("workers=go-scheduler,completed=%d", c)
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
var __std_tcp_readers = map[int64]*bufio.Reader{}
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
	br := __std_tcp_readers[id]
	if conn != nil && br == nil {
		br = bufio.NewReader(conn)
		__std_tcp_readers[id] = br
	}
	__std_net_mu.Unlock()
	if conn == nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: "invalid connection"}}
	}
	if maxBytes <= 0 {
		maxBytes = 4096
	}
	buf := make([]byte, int(maxBytes))
	n, err := br.Read(buf)
	if err != nil && err != io.EOF {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	return Result[string, Error]{Is_ok: true, Value: string(buf[:n]), Err: Error{Message: ""}}
}
func __std_tcp_read_b64(id int64, maxBytes int64) Result[string, Error] {
	__std_net_mu.Lock()
	conn := __std_tcp_conns[id]
	br := __std_tcp_readers[id]
	if conn != nil && br == nil {
		br = bufio.NewReader(conn)
		__std_tcp_readers[id] = br
	}
	__std_net_mu.Unlock()
	if conn == nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: "invalid connection"}}
	}
	if maxBytes <= 0 {
		maxBytes = 4096
	}
	buf := make([]byte, int(maxBytes))
	n, err := br.Read(buf)
	if err != nil && err != io.EOF {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	return Result[string, Error]{Is_ok: true, Value: base64.StdEncoding.EncodeToString(buf[:n]), Err: Error{Message: ""}}
}
func __std_tcp_poll_readable(id int64, timeoutMs int64) int64 {
	__std_net_mu.Lock()
	conn := __std_tcp_conns[id]
	br := __std_tcp_readers[id]
	if conn != nil && br == nil {
		br = bufio.NewReader(conn)
		__std_tcp_readers[id] = br
	}
	__std_net_mu.Unlock()
	if conn == nil {
		return -1
	}
	if br.Buffered() > 0 {
		return 1
	}
	if timeoutMs <= 0 {
		timeoutMs = 1
	}
	_ = conn.SetReadDeadline(time.Now().Add(time.Duration(timeoutMs) * time.Millisecond))
	_, err := br.Peek(1)
	_ = conn.SetReadDeadline(time.Time{})
	if err == nil {
		return 1
	}
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		return 0
	}
	return -1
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
		delete(__std_tcp_readers, id)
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

// Math (std/math)
func __std_math_sqrt(x float64) float64 { return math.Sqrt(x) }
func __std_math_pow(x float64, y float64) float64 { return math.Pow(x, y) }
func __std_math_sin(x float64) float64 { return math.Sin(x) }
func __std_math_cos(x float64) float64 { return math.Cos(x) }
func __std_math_tan(x float64) float64 { return math.Tan(x) }
func __std_math_log(x float64) float64 { return math.Log(x) }
func __std_math_exp(x float64) float64 { return math.Exp(x) }
func __std_math_floor(x float64) float64 { return math.Floor(x) }
func __std_math_ceil(x float64) float64 { return math.Ceil(x) }
func __std_math_round(x float64) float64 { return math.Round(x) }
func __std_math_abs_float(x float64) float64 { return math.Abs(x) }

// RFC 6455 WebSocket (std/ws) — pure Go SHA-1 + frame codec over net.Conn (zero extra imports!)
func __std_sha1_bytes(data []byte) [20]byte {
	var h0, h1, h2, h3, h4 uint32 = 0x67452301, 0xEFCDAB89, 0x98BADCFE, 0x10325476, 0xC3D2E1F0
	ml := uint64(len(data)) * 8
	msg := append([]byte(nil), data...)
	msg = append(msg, 0x80)
	for len(msg)%64 != 56 {
		msg = append(msg, 0)
	}
	for i := 7; i >= 0; i-- {
		msg = append(msg, byte(ml>>(uint(i)*8)))
	}
	rotl := func(x uint32, n uint) uint32 { return (x << n) | (x >> (32 - n)) }
	for off := 0; off < len(msg); off += 64 {
		var w [80]uint32
		for i := 0; i < 16; i++ {
			w[i] = uint32(msg[off+4*i])<<24 | uint32(msg[off+4*i+1])<<16 | uint32(msg[off+4*i+2])<<8 | uint32(msg[off+4*i+3])
		}
		for i := 16; i < 80; i++ {
			w[i] = rotl(w[i-3]^w[i-8]^w[i-14]^w[i-16], 1)
		}
		a, b, c, d, e := h0, h1, h2, h3, h4
		for i := 0; i < 80; i++ {
			var f, k uint32
			switch {
			case i < 20:
				f = (b & c) | ((^b) & d)
				k = 0x5A827999
			case i < 40:
				f = b ^ c ^ d
				k = 0x6ED9EBA1
			case i < 60:
				f = (b & c) | (b & d) | (c & d)
				k = 0x8F1BBCDC
			default:
				f = b ^ c ^ d
				k = 0xCA62C1D6
			}
			temp := rotl(a, 5) + f + e + k + w[i]
			e, d, c, b, a = d, c, rotl(b, 30), a, temp
		}
		h0 += a; h1 += b; h2 += c; h3 += d; h4 += e
	}
	var out [20]byte
	for i, hv := range [5]uint32{h0, h1, h2, h3, h4} {
		out[4*i] = byte(hv >> 24)
		out[4*i+1] = byte(hv >> 16)
		out[4*i+2] = byte(hv >> 8)
		out[4*i+3] = byte(hv)
	}
	return out
}

func __std_ws_accept_key(key string) string {
	sum := __std_sha1_bytes([]byte(strings.TrimSpace(key) + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(sum[:])
}

type __std_ws_conn struct {
	conn     net.Conn
	br       *bufio.Reader
	isClient bool
}
var __std_ws_conns = map[int64]*__std_ws_conn{}

func __std_ws_connect(addr string, path string) Result[int64, Error] {
	if path == "" {
		path = "/"
	}
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	var nonce [16]byte
	_, _ = rand.Read(nonce[:])
	key := base64.StdEncoding.EncodeToString(nonce[:])
	req := "GET " + path + " HTTP/1.1\r\nHost: " + addr + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: " + key + "\r\nSec-WebSocket-Version: 13\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		_ = conn.Close()
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	br := bufio.NewReader(conn)
	statusLine, err := br.ReadString('\n')
	if err != nil || !strings.Contains(statusLine, "101") {
		_ = conn.Close()
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: "ws_connect: handshake rejected"}}
	}
	expectAccept := __std_ws_accept_key(key)
	gotAccept := ""
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			_ = conn.Close()
			return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			break
		}
		if colon := strings.IndexByte(trimmed, ':'); colon > 0 {
			if strings.EqualFold(strings.TrimSpace(trimmed[:colon]), "Sec-WebSocket-Accept") {
				gotAccept = strings.TrimSpace(trimmed[colon+1:])
			}
		}
	}
	if gotAccept != expectAccept {
		_ = conn.Close()
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: "ws_connect: invalid Sec-WebSocket-Accept"}}
	}
	__std_net_mu.Lock()
	__std_net_seq++
	id := __std_net_seq
	__std_ws_conns[id] = &__std_ws_conn{conn: conn, br: br, isClient: true}
	__std_net_mu.Unlock()
	return Result[int64, Error]{Is_ok: true, Value: id, Err: Error{Message: ""}}
}

func __std_ws_accept(listenerID int64) Result[int64, Error] {
	__std_net_mu.Lock()
	ln := __std_tcp_listeners[listenerID]
	__std_net_mu.Unlock()
	if ln == nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: "ws_accept: invalid listener"}}
	}
	conn, err := ln.Accept()
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	br := bufio.NewReader(conn)
	if _, err := br.ReadString('\n'); err != nil {
		_ = conn.Close()
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	wsKey := ""
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			_ = conn.Close()
			return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			break
		}
		if colon := strings.IndexByte(trimmed, ':'); colon > 0 {
			if strings.EqualFold(strings.TrimSpace(trimmed[:colon]), "Sec-WebSocket-Key") {
				wsKey = strings.TrimSpace(trimmed[colon+1:])
			}
		}
	}
	if wsKey == "" {
		_ = conn.Close()
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: "ws_accept: missing Sec-WebSocket-Key"}}
	}
	resp := "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + __std_ws_accept_key(wsKey) + "\r\n\r\n"
	if _, err := conn.Write([]byte(resp)); err != nil {
		_ = conn.Close()
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	__std_net_mu.Lock()
	__std_net_seq++
	id := __std_net_seq
	__std_ws_conns[id] = &__std_ws_conn{conn: conn, br: br, isClient: false}
	__std_net_mu.Unlock()
	return Result[int64, Error]{Is_ok: true, Value: id, Err: Error{Message: ""}}
}

func __std_ws_upgrade_conn(connID int64, wsKey string) Result[int64, Error] {
	if strings.TrimSpace(wsKey) == "" {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: "ws_upgrade_conn: missing Sec-WebSocket-Key"}}
	}
	__std_net_mu.Lock()
	conn := __std_tcp_conns[connID]
	br := __std_tcp_readers[connID]
	if conn != nil {
		delete(__std_tcp_conns, connID)
		delete(__std_tcp_readers, connID)
	}
	__std_net_mu.Unlock()
	if conn == nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: "ws_upgrade_conn: invalid connection"}}
	}
	if br == nil {
		br = bufio.NewReader(conn)
	}
	resp := "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + __std_ws_accept_key(wsKey) + "\r\n\r\n"
	if _, err := conn.Write([]byte(resp)); err != nil {
		_ = conn.Close()
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	__std_net_mu.Lock()
	__std_net_seq++
	id := __std_net_seq
	__std_ws_conns[id] = &__std_ws_conn{conn: conn, br: br, isClient: false}
	__std_net_mu.Unlock()
	return Result[int64, Error]{Is_ok: true, Value: id, Err: Error{Message: ""}}
}

func __std_ws_send(id int64, text string) Result[bool, Error] {
	__std_net_mu.Lock()
	ws := __std_ws_conns[id]
	__std_net_mu.Unlock()
	if ws == nil {
		return Result[bool, Error]{Is_ok: false, Value: false, Err: Error{Message: "ws_send: invalid ws handle"}}
	}
	payload := []byte(text)
	var frame bytes.Buffer
	frame.WriteByte(0x81) // FIN + text frame
	maskBit := byte(0)
	if ws.isClient {
		maskBit = 0x80
	}
	n := len(payload)
	if n < 126 {
		frame.WriteByte(maskBit | byte(n))
	} else if n < 65536 {
		frame.WriteByte(maskBit | 126)
		frame.WriteByte(byte(n >> 8))
		frame.WriteByte(byte(n))
	} else {
		frame.WriteByte(maskBit | 127)
		for i := 7; i >= 0; i-- {
			frame.WriteByte(byte(uint64(n) >> (uint(i) * 8)))
		}
	}
	if ws.isClient {
		var mask [4]byte
		_, _ = rand.Read(mask[:])
		frame.Write(mask[:])
		masked := make([]byte, n)
		for i := 0; i < n; i++ {
			masked[i] = payload[i] ^ mask[i%4]
		}
		frame.Write(masked)
	} else {
		frame.Write(payload)
	}
	if _, err := ws.conn.Write(frame.Bytes()); err != nil {
		return Result[bool, Error]{Is_ok: false, Value: false, Err: Error{Message: err.Error()}}
	}
	return Result[bool, Error]{Is_ok: true, Value: true, Err: Error{Message: ""}}
}

func __std_ws_recv(id int64) Result[string, Error] {
	__std_net_mu.Lock()
	ws := __std_ws_conns[id]
	__std_net_mu.Unlock()
	if ws == nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: "ws_recv: invalid ws handle"}}
	}
	var hdr [2]byte
	if _, err := io.ReadFull(ws.br, hdr[:]); err != nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	opcode := hdr[0] & 0x0F
	if opcode == 0x8 {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: "ws closed"}}
	}
	masked := (hdr[1] & 0x80) != 0
	plen := uint64(hdr[1] & 0x7F)
	if plen == 126 {
		var ext [2]byte
		if _, err := io.ReadFull(ws.br, ext[:]); err != nil {
			return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
		}
		plen = uint64(ext[0])<<8 | uint64(ext[1])
	} else if plen == 127 {
		var ext [8]byte
		if _, err := io.ReadFull(ws.br, ext[:]); err != nil {
			return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
		}
		plen = 0
		for i := 0; i < 8; i++ {
			plen = (plen << 8) | uint64(ext[i])
		}
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(ws.br, mask[:]); err != nil {
			return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
		}
	}
	data := make([]byte, plen)
	if _, err := io.ReadFull(ws.br, data); err != nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	if masked {
		for i := range data {
			data[i] ^= mask[i%4]
		}
	}
	return Result[string, Error]{Is_ok: true, Value: string(data), Err: Error{Message: ""}}
}

func __std_ws_close(id int64) {
	__std_net_mu.Lock()
	ws, ok := __std_ws_conns[id]
	delete(__std_ws_conns, id)
	__std_net_mu.Unlock()
	if ok && ws != nil {
		_ = ws.conn.Close()
	}
}

// ===== Native GUI Runtime Parity (Go backend widget model) =====
type __std_gui_widget struct {
	id       int64
	winID    int64
	kind     string
	text     string
	checked  bool
	progress int64
	items    []string
	selIdx   int
	onClick  func()
	onResize func(int64, int64)
	darkMode bool
	drawOps  int64
}

var __std_gui_mu sync.Mutex
var __std_gui_seq int64 = 100
var __std_gui_widgets = map[int64]*__std_gui_widget{}

func __std_gui_alloc(winID int64, kind, text string) *__std_gui_widget {
	__std_gui_mu.Lock()
	defer __std_gui_mu.Unlock()
	__std_gui_seq++
	w := &__std_gui_widget{id: __std_gui_seq, winID: winID, kind: kind, text: text, selIdx: -1}
	__std_gui_widgets[w.id] = w
	return w
}

func __std_gui_window(title string, width, height int64) int64 {
	return __std_gui_alloc(0, "window", title).id
}
func __std_gui_show(win int64) bool {
	__std_gui_mu.Lock()
	_, ok := __std_gui_widgets[win]
	__std_gui_mu.Unlock()
	return ok
}
func __std_gui_close(win int64) bool {
	__std_gui_mu.Lock()
	defer __std_gui_mu.Unlock()
	if _, ok := __std_gui_widgets[win]; !ok {
		return false
	}
	delete(__std_gui_widgets, win)
	for id, w := range __std_gui_widgets {
		if w.winID == win {
			delete(__std_gui_widgets, id)
		}
	}
	return true
}
func __std_gui_set_title(win int64, title string) bool { return __std_gui_set_text(win, title) }
func __std_gui_label(win int64, text string, x, y, w, h int64) int64 {
	return __std_gui_alloc(win, "label", text).id
}
func __std_gui_button(win int64, label string, x, y, w, h int64, cb func()) int64 {
	btn := __std_gui_alloc(win, "button", label)
	btn.onClick = cb
	return btn.id
}
func __std_gui_input(win int64, placeholder string, x, y, w, h int64) int64 {
	return __std_gui_alloc(win, "input", "").id
}
func __std_gui_textarea(win int64, x, y, w, h int64) int64 {
	return __std_gui_alloc(win, "textarea", "").id
}
func __std_gui_checkbox(win int64, label string, x, y, w, h int64, checked bool) int64 {
	cb := __std_gui_alloc(win, "checkbox", label)
	cb.checked = checked
	return cb.id
}
func __std_gui_listbox(win int64, x, y, w, h int64) int64 {
	return __std_gui_alloc(win, "listbox", "").id
}
func __std_gui_listbox_add(id int64, item string) bool {
	__std_gui_mu.Lock()
	defer __std_gui_mu.Unlock()
	w := __std_gui_widgets[id]
	if w == nil {
		return false
	}
	w.items = append(w.items, item)
	if w.selIdx < 0 {
		w.selIdx = 0
	}
	return true
}
func __std_gui_listbox_selected(id int64) string {
	__std_gui_mu.Lock()
	defer __std_gui_mu.Unlock()
	w := __std_gui_widgets[id]
	if w == nil || w.selIdx < 0 || w.selIdx >= len(w.items) {
		return ""
	}
	return w.items[w.selIdx]
}
func __std_gui_progress(win int64, x, y, w, h int64) int64 {
	return __std_gui_alloc(win, "progress", "").id
}
func __std_gui_progress_set(id int64, pct int64) bool {
	__std_gui_mu.Lock()
	defer __std_gui_mu.Unlock()
	w := __std_gui_widgets[id]
	if w == nil {
		return false
	}
	w.progress = pct
	return true
}
func __std_gui_get_text(id int64) string {
	__std_gui_mu.Lock()
	defer __std_gui_mu.Unlock()
	if w := __std_gui_widgets[id]; w != nil {
		return w.text
	}
	return ""
}
func __std_gui_set_text(id int64, text string) bool {
	__std_gui_mu.Lock()
	defer __std_gui_mu.Unlock()
	if w := __std_gui_widgets[id]; w != nil {
		w.text = text
		return true
	}
	return false
}
func __std_gui_get_checked(id int64) bool {
	__std_gui_mu.Lock()
	defer __std_gui_mu.Unlock()
	if w := __std_gui_widgets[id]; w != nil {
		return w.checked
	}
	return false
}
func __std_gui_set_checked(id int64, checked bool) bool {
	__std_gui_mu.Lock()
	defer __std_gui_mu.Unlock()
	if w := __std_gui_widgets[id]; w != nil {
		w.checked = checked
		return true
	}
	return false
}
func __std_gui_canvas(win int64, x, y, w, h int64) int64 {
	return __std_gui_alloc(win, "canvas", "").id
}
func __std_gui_canvas_clear(id int64, rgb int64) bool {
	__std_gui_mu.Lock()
	defer __std_gui_mu.Unlock()
	if w := __std_gui_widgets[id]; w != nil {
		w.drawOps++
		return true
	}
	return false
}
func __std_gui_canvas_rect(id, x, y, width, height, rgb int64) bool {
	return __std_gui_canvas_clear(id, rgb)
}
func __std_gui_canvas_circle(id, cx, cy, r, rgb int64) bool {
	return __std_gui_canvas_clear(id, rgb)
}
func __std_gui_canvas_line(id, x1, y1, x2, y2, rgb int64) bool {
	return __std_gui_canvas_clear(id, rgb)
}
func __std_gui_canvas_text(id, x, y int64, text string, rgb int64) bool {
	return __std_gui_canvas_clear(id, rgb)
}
func __std_gui_message_box(win int64, title, message string) bool { return true }
func __std_gui_trigger_click(id int64) bool {
	__std_gui_mu.Lock()
	w := __std_gui_widgets[id]
	var cb func()
	if w != nil {
		cb = w.onClick
	}
	__std_gui_mu.Unlock()
	if w == nil {
		return false
	}
	if cb != nil {
		cb()
	}
	return true
}
func __std_gui_poll_events() bool { return true }
func __std_gui_run() bool { return true }
func __std_gui_set_bounds(id, x, y, w, h int64) bool {
	__std_gui_mu.Lock()
	_, ok := __std_gui_widgets[id]
	__std_gui_mu.Unlock()
	return ok
}
func __std_gui_set_dark_mode(win int64, dark bool) bool {
	__std_gui_mu.Lock()
	w := __std_gui_widgets[win]
	if w != nil {
		w.darkMode = dark
	}
	__std_gui_mu.Unlock()
	return w != nil
}
func __std_gui_on_resize(win int64, cb func(int64, int64)) bool {
	__std_gui_mu.Lock()
	w := __std_gui_widgets[win]
	if w != nil {
		w.onResize = cb
	}
	__std_gui_mu.Unlock()
	return w != nil
}
func __std_gui_trigger_resize(win, width, height int64) bool {
	__std_gui_mu.Lock()
	w := __std_gui_widgets[win]
	var cb func(int64, int64)
	if w != nil {
		cb = w.onResize
	}
	__std_gui_mu.Unlock()
	if w == nil {
		return false
	}
	if cb != nil {
		cb(width, height)
	}
	return true
}
func __std_gui_timer(win, intervalMs int64, cb func()) int64 {
	__std_gui_mu.Lock()
	_, ok := __std_gui_widgets[win]
	__std_gui_mu.Unlock()
	if !ok {
		return 0
	}
	t := __std_gui_alloc(win, "timer", "")
	t.onClick = cb
	return t.id
}
func __std_gui_trigger_timer(timerID int64) bool {
	return __std_gui_trigger_click(timerID)
}
func __std_gui_open_file_dialog(win int64, title, filter string) string {
	return ""
}
func __std_gui_save_file_dialog(win int64, title, filter string) string {
	return ""
}

func __std_str_index_of(s, needle string) int64 {
	return int64(strings.Index(s, needle))
}

func __std_str_slice(s string, start, length int64) string {
	n := int64(len(s))
	if start < 0 {
		start = 0
	}
	if start >= n || length <= 0 {
		return ""
	}
	end := start + length
	if end > n {
		end = n
	}
	return s[start:end]
}

func __std_str_byte_len(s string) int64 {
	return int64(len(s))
}

// ===== Native PostgreSQL Wire-Protocol v3.0 Client (zero external drivers) =====
type __std_pg_conn struct {
	conn net.Conn
	br   *bufio.Reader
}

var __std_pg_conns = map[int64]*__std_pg_conn{}

func __std_pg_put_u32(b []byte, v uint32) {
	b[0] = byte(v >> 24)
	b[1] = byte(v >> 16)
	b[2] = byte(v >> 8)
	b[3] = byte(v)
}

func __std_pg_get_i32(b []byte) int32 {
	return int32(uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3]))
}

func __std_pg_get_i16(b []byte) int16 {
	return int16(uint16(b[0])<<8 | uint16(b[1]))
}

func __std_pg_read_msg(br *bufio.Reader) (byte, []byte, error) {
	hdr := make([]byte, 5)
	if _, err := io.ReadFull(br, hdr); err != nil {
		return 0, nil, err
	}
	mtype := hdr[0]
	mlen := int(__std_pg_get_i32(hdr[1:5])) - 4
	if mlen < 0 || mlen > 64*1024*1024 {
		return 0, nil, fmt.Errorf("pg: invalid message length %d", mlen)
	}
	payload := make([]byte, mlen)
	if mlen > 0 {
		if _, err := io.ReadFull(br, payload); err != nil {
			return 0, nil, err
		}
	}
	return mtype, payload, nil
}

func __std_pg_parse_err(payload []byte) string {
	i := 0
	for i < len(payload) {
		code := payload[i]
		i++
		if code == 0 {
			break
		}
		end := i
		for end < len(payload) && payload[end] != 0 {
			end++
		}
		if code == 'M' {
			return string(payload[i:end])
		}
		i = end + 1
	}
	return "postgres error"
}

func __std_pg_connect(addr, user, password, database string) Result[int64, Error] {
	c, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	br := bufio.NewReader(c)
	var body bytes.Buffer
	var proto [4]byte
	__std_pg_put_u32(proto[:], 196608) // 3.0
	body.Write(proto[:])
	body.WriteString("user\x00" + user + "\x00")
	if database != "" {
		body.WriteString("database\x00" + database + "\x00")
	}
	body.WriteByte(0)
	var pkt bytes.Buffer
	var lenBuf [4]byte
	__std_pg_put_u32(lenBuf[:], uint32(body.Len()+4))
	pkt.Write(lenBuf[:])
	pkt.Write(body.Bytes())
	if _, err := c.Write(pkt.Bytes()); err != nil {
		_ = c.Close()
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	for {
		mt, pl, err := __std_pg_read_msg(br)
		if err != nil {
			_ = c.Close()
			return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
		}
		switch mt {
		case 'R':
			if len(pl) >= 4 {
				authType := __std_pg_get_i32(pl[0:4])
				if authType == 3 {
					// CleartextPassword
					pwPayload := append([]byte(password), 0)
					var pmsg bytes.Buffer
					pmsg.WriteByte('p')
					var plb [4]byte
					__std_pg_put_u32(plb[:], uint32(len(pwPayload)+4))
					pmsg.Write(plb[:])
					pmsg.Write(pwPayload)
					if _, err := c.Write(pmsg.Bytes()); err != nil {
						_ = c.Close()
						return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
					}
				} else if authType != 0 {
					_ = c.Close()
					return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: fmt.Sprintf("pg: unsupported auth method %d", authType)}}
				}
			}
		case 'E':
			_ = c.Close()
			return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: __std_pg_parse_err(pl)}}
		case 'Z':
			__std_net_mu.Lock()
			__std_net_seq++
			id := __std_net_seq
			__std_pg_conns[id] = &__std_pg_conn{conn: c, br: br}
			__std_net_mu.Unlock()
			return Result[int64, Error]{Is_ok: true, Value: id, Err: Error{Message: ""}}
		}
	}
}

func __std_pg_query_json(id int64, sql string) Result[string, Error] {
	__std_net_mu.Lock()
	pg := __std_pg_conns[id]
	__std_net_mu.Unlock()
	if pg == nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: "pg_query: invalid connection handle"}}
	}
	qBytes := append([]byte(sql), 0)
	var msg bytes.Buffer
	msg.WriteByte('Q')
	var lb [4]byte
	__std_pg_put_u32(lb[:], uint32(len(qBytes)+4))
	msg.Write(lb[:])
	msg.Write(qBytes)
	if _, err := pg.conn.Write(msg.Bytes()); err != nil {
		return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
	}
	cols := []string{}
	rows := [][]string{}
	cmdTag := ""
	var queryErr string
	for {
		mt, pl, err := __std_pg_read_msg(pg.br)
		if err != nil {
			return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: err.Error()}}
		}
		switch mt {
		case 'T':
			if len(pl) >= 2 {
				n := int(__std_pg_get_i16(pl[0:2]))
				pos := 2
				for i := 0; i < n && pos < len(pl); i++ {
					end := pos
					for end < len(pl) && pl[end] != 0 {
						end++
					}
					cols = append(cols, string(pl[pos:end]))
					pos = end + 1 + 18
				}
			}
		case 'D':
			if len(pl) >= 2 {
				n := int(__std_pg_get_i16(pl[0:2]))
				pos := 2
				row := make([]string, 0, n)
				for i := 0; i < n && pos+4 <= len(pl); i++ {
					flen := int(__std_pg_get_i32(pl[pos : pos+4]))
					pos += 4
					if flen < 0 {
						row = append(row, "")
					} else if pos+flen <= len(pl) {
						row = append(row, string(pl[pos:pos+flen]))
						pos += flen
					}
				}
				rows = append(rows, row)
			}
		case 'C':
			cmdTag = strings.TrimRight(string(pl), "\x00")
		case 'E':
			queryErr = __std_pg_parse_err(pl)
		case 'Z':
			if queryErr != "" {
				return Result[string, Error]{Is_ok: false, Value: "", Err: Error{Message: queryErr}}
			}
			var jb strings.Builder
			jb.WriteString("{\"command\":\"")
			jb.WriteString(__std_json_escape(cmdTag))
			jb.WriteString("\",\"columns\":[")
			for i, c := range cols {
				if i > 0 {
					jb.WriteByte(',')
				}
				jb.WriteByte('"')
				jb.WriteString(__std_json_escape(c))
				jb.WriteByte('"')
			}
			jb.WriteString("],\"rows\":[")
			for i, r := range rows {
				if i > 0 {
					jb.WriteByte(',')
				}
				jb.WriteByte('[')
				for j, v := range r {
					if j > 0 {
						jb.WriteByte(',')
					}
					jb.WriteByte('"')
					jb.WriteString(__std_json_escape(v))
					jb.WriteByte('"')
				}
				jb.WriteByte(']')
			}
			jb.WriteString("]}")
			return Result[string, Error]{Is_ok: true, Value: jb.String(), Err: Error{Message: ""}}
		}
	}
}

func __std_pg_close(id int64) {
	__std_net_mu.Lock()
	pg, ok := __std_pg_conns[id]
	delete(__std_pg_conns, id)
	__std_net_mu.Unlock()
	if ok && pg != nil {
		_, _ = pg.conn.Write([]byte{'X', 0, 0, 0, 4})
		_ = pg.conn.Close()
	}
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
func __std_tcp_write_gzip_http(id int64, headerPrefix string, plainBody string) Result[int64, Error] {
	__std_net_mu.Lock()
	conn := __std_tcp_conns[id]
	__std_net_mu.Unlock()
	if conn == nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: "invalid connection"}}
	}
	var gz bytes.Buffer
	gw := gzip.NewWriter(&gz)
	if _, err := gw.Write([]byte(plainBody)); err != nil {
		_ = gw.Close()
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	if err := gw.Close(); err != nil {
		return Result[int64, Error]{Is_ok: false, Value: 0, Err: Error{Message: err.Error()}}
	}
	gzBytes := gz.Bytes()
	var wire bytes.Buffer
	wire.WriteString(headerPrefix)
	wire.WriteString("Content-Encoding: gzip\r\nContent-Length: ")
	wire.WriteString(strconv.Itoa(len(gzBytes)))
	wire.WriteString("\r\n\r\n")
	wire.Write(gzBytes)
	n, err := conn.Write(wire.Bytes())
	if err != nil {
		return Result[int64, Error]{Is_ok: false, Value: int64(n), Err: Error{Message: err.Error()}}
	}
	return Result[int64, Error]{Is_ok: true, Value: int64(n), Err: Error{Message: ""}}
}

// ===== Systems Memory & Fixed-Width C-ABI Packing (std/mem) =====
var __std_mem_mu sync.Mutex
var __std_mem_next int64 = 0x100000
var __std_mem_bufs = map[int64][]byte{}

func __std_mem_alloc(size int64) int64 {
	if size <= 0 {
		return 0
	}
	__std_mem_mu.Lock()
	defer __std_mem_mu.Unlock()
	id := __std_mem_next
	__std_mem_next += ((size + 15) &^ 15) + 16
	__std_mem_bufs[id] = make([]byte, size)
	return id
}

func __std_mem_realloc(ptr, newSize int64) int64 {
	if ptr == 0 {
		return __std_mem_alloc(newSize)
	}
	if newSize <= 0 {
		__std_mem_free(ptr)
		return 0
	}
	__std_mem_mu.Lock()
	defer __std_mem_mu.Unlock()
	old := __std_mem_bufs[ptr]
	nb := make([]byte, newSize)
	copy(nb, old)
	__std_mem_bufs[ptr] = nb
	return ptr
}

func __std_mem_free(ptr int64) {
	__std_mem_mu.Lock()
	delete(__std_mem_bufs, ptr)
	__std_mem_mu.Unlock()
}

func __std_mem_copy(dst, src, size int64) {
	if size <= 0 {
		return
	}
	__std_mem_mu.Lock()
	defer __std_mem_mu.Unlock()
	d, ok1 := __std_mem_bufs[dst]
	s, ok2 := __std_mem_bufs[src]
	if ok1 && ok2 {
		n := int(size)
		if n > len(d) { n = len(d) }
		if n > len(s) { n = len(s) }
		copy(d[:n], s[:n])
	}
}

func __std_mem_zero(ptr, size int64) {
	if size <= 0 {
		return
	}
	__std_mem_mu.Lock()
	defer __std_mem_mu.Unlock()
	if b, ok := __std_mem_bufs[ptr]; ok {
		n := int(size)
		if n > len(b) { n = len(b) }
		for i := 0; i < n; i++ { b[i] = 0 }
	}
}

func __std_mem_read_u8(ptr, off int64) int64 {
	__std_mem_mu.Lock(); defer __std_mem_mu.Unlock()
	b := __std_mem_bufs[ptr]
	if off < 0 || int(off) >= len(b) { return 0 }
	return int64(b[off])
}

func __std_mem_write_u8(ptr, off, val int64) {
	__std_mem_mu.Lock(); defer __std_mem_mu.Unlock()
	b := __std_mem_bufs[ptr]
	if off >= 0 && int(off) < len(b) { b[off] = byte(val) }
}

func __std_mem_read_u16(ptr, off int64) int64 {
	__std_mem_mu.Lock(); defer __std_mem_mu.Unlock()
	b := __std_mem_bufs[ptr]
	if off < 0 || int(off)+2 > len(b) { return 0 }
	return int64(uint16(b[off]) | uint16(b[off+1])<<8)
}

func __std_mem_write_u16(ptr, off, val int64) {
	__std_mem_mu.Lock(); defer __std_mem_mu.Unlock()
	b := __std_mem_bufs[ptr]
	if off >= 0 && int(off)+2 <= len(b) {
		b[off] = byte(val); b[off+1] = byte(val >> 8)
	}
}

func __std_mem_read_u32(ptr, off int64) int64 {
	__std_mem_mu.Lock(); defer __std_mem_mu.Unlock()
	b := __std_mem_bufs[ptr]
	if off < 0 || int(off)+4 > len(b) { return 0 }
	return int64(uint32(b[off]) | uint32(b[off+1])<<8 | uint32(b[off+2])<<16 | uint32(b[off+3])<<24)
}

func __std_mem_write_u32(ptr, off, val int64) {
	__std_mem_mu.Lock(); defer __std_mem_mu.Unlock()
	b := __std_mem_bufs[ptr]
	if off >= 0 && int(off)+4 <= len(b) {
		u := uint32(val)
		b[off] = byte(u); b[off+1] = byte(u >> 8); b[off+2] = byte(u >> 16); b[off+3] = byte(u >> 24)
	}
}

func __std_mem_read_i32(ptr, off int64) int64 {
	return int64(int32(__std_mem_read_u32(ptr, off)))
}

func __std_mem_write_i32(ptr, off, val int64) {
	__std_mem_write_u32(ptr, off, val)
}

func __std_mem_read_i64(ptr, off int64) int64 {
	__std_mem_mu.Lock(); defer __std_mem_mu.Unlock()
	b := __std_mem_bufs[ptr]
	if off < 0 || int(off)+8 > len(b) { return 0 }
	var u uint64
	for i := 0; i < 8; i++ { u |= uint64(b[int(off)+i]) << (8 * i) }
	return int64(u)
}

func __std_mem_write_i64(ptr, off, val int64) {
	__std_mem_mu.Lock(); defer __std_mem_mu.Unlock()
	b := __std_mem_bufs[ptr]
	if off >= 0 && int(off)+8 <= len(b) {
		u := uint64(val)
		for i := 0; i < 8; i++ { b[int(off)+i] = byte(u >> (8 * i)) }
	}
}

func __std_mem_read_f32(ptr, off int64) float64 {
	return float64(math.Float32frombits(uint32(__std_mem_read_u32(ptr, off))))
}

func __std_mem_write_f32(ptr, off int64, val float64) {
	__std_mem_write_u32(ptr, off, int64(math.Float32bits(float32(val))))
}

func __std_mem_read_f64(ptr, off int64) float64 {
	return math.Float64frombits(uint64(__std_mem_read_i64(ptr, off)))
}

func __std_mem_write_f64(ptr, off int64, val float64) {
	__std_mem_write_i64(ptr, off, int64(math.Float64bits(val)))
}

func __std_mem_read_volatile_u32(addr int64) int64 {
	return __std_mem_read_u32(addr, 0)
}

func __std_mem_write_volatile_u32(addr, val int64) {
	__std_mem_write_u32(addr, 0, val)
}

func __std_mem_cstr_from_string(s string) int64 {
	p := __std_mem_alloc(int64(len(s)) + 1)
	__std_mem_mu.Lock()
	if b, ok := __std_mem_bufs[p]; ok {
		copy(b, s)
		b[len(s)] = 0
	}
	__std_mem_mu.Unlock()
	return p
}

func __std_mem_string_from_cstr(ptr int64) string {
	__std_mem_mu.Lock(); defer __std_mem_mu.Unlock()
	b := __std_mem_bufs[ptr]
	if b == nil { return "" }
	n := 0
	for n < len(b) && b[n] != 0 { n++ }
	return string(b[:n])
}

// ===== Dynamic Plugin Loader (Go backend stub; full native dlopen/LoadLibrary in LLVM backend) =====
func __std_plugin_open(path string) int64 { _ = path; return 0 }
func __std_plugin_sym(handle int64, sym string) int64 { _, _ = handle, sym; return 0 }
func __std_plugin_close(handle int64) bool { _ = handle; return false }
func __std_plugin_call_i64_0(fnPtr int64) int64 { _ = fnPtr; return 0 }
func __std_plugin_call_i64_1(fnPtr, a int64) int64 { _, _ = fnPtr, a; return 0 }
func __std_plugin_call_i64_2(fnPtr, a, b int64) int64 { _, _, _ = fnPtr, a, b; return 0 }
func __std_plugin_call_i64_3(fnPtr, a, b, c int64) int64 { _, _, _, _ = fnPtr, a, b, c; return 0 }
func __std_plugin_call_f64_1(fnPtr int64, a float64) float64 { _, _ = fnPtr, a; return 0 }
func __std_plugin_call_str_1(fnPtr int64, s string) int64 { _, _ = fnPtr, s; return 0 }
func __std_plugin_last_error() string { return "dynamic plugins require --backend llvm" }

// ===== GPU Graphics, Audio & Hardware (Go backend headless/parity implementations) =====
var __std_gfx_w, __std_gfx_h int64 = 800, 600
var __std_gfx_closed bool
var __std_gfx_frames int64

func __std_gfx_init(title string, w, h, fps int64) int64 { _ = title; _ = fps; __std_gfx_w = w; __std_gfx_h = h; __std_gfx_closed = false; __std_gfx_frames = 0; return 1 }
func __std_gfx_should_close() bool { return __std_gfx_closed }
func __std_gfx_poll() bool { return !__std_gfx_closed }
func __std_gfx_begin_frame() {}
func __std_gfx_end_frame() { __std_gfx_frames++ }
func __std_gfx_close() { __std_gfx_closed = true }
func __std_gfx_delta_time() float64 { return 1.0 / 60.0 }
func __std_gfx_fps() int64 { return 60 }
func __std_gfx_time() float64 { return float64(__std_gfx_frames) / 60.0 }
func __std_gfx_width() int64 { return __std_gfx_w }
func __std_gfx_height() int64 { return __std_gfx_h }
func __std_gfx_clear(r, g, b int64) { _, _, _ = r, g, b }
func __std_gfx_rect(x, y, w, h float64, r, g, b, a int64) { _, _, _, _, _, _, _, _ = x, y, w, h, r, g, b, a }
func __std_gfx_rect_outline(x, y, w, h, th float64, r, g, b, a int64) { _, _, _, _, _, _, _, _, _ = x, y, w, h, th, r, g, b, a }
func __std_gfx_circle(cx, cy, rad float64, r, g, b, a int64) { _, _, _, _, _, _, _ = cx, cy, rad, r, g, b, a }
func __std_gfx_line(x1, y1, x2, y2, th float64, r, g, b, a int64) { _, _, _, _, _, _, _, _, _ = x1, y1, x2, y2, th, r, g, b, a }
func __std_gfx_triangle(x1, y1, x2, y2, x3, y3 float64, r, g, b, a int64) { _, _, _, _, _, _, _, _, _, _ = x1, y1, x2, y2, x3, y3, r, g, b, a }
func __std_gfx_text(x, y float64, text string, scale float64, r, g, b int64) { _, _, _, _, _, _, _ = x, y, text, scale, r, g, b }
func __std_gfx_texture_create(w, h, ptr int64) int64 { _, _, _ = w, h, ptr; return 1 }
func __std_gfx_texture_draw(tex int64, x, y, w, h float64) { _, _, _, _, _ = tex, x, y, w, h }
func __std_gfx_begin_3d(fov, cx, cy, cz, tx, ty, tz float64) { _, _, _, _, _, _, _ = fov, cx, cy, cz, tx, ty, tz }
func __std_gfx_end_3d() {}
func __std_gfx_cube_3d(x, y, z, sx, sy, sz, ry float64, r, g, b int64) { _, _, _, _, _, _, _, _, _, _ = x, y, z, sx, sy, sz, ry, r, g, b }
func __std_gfx_grid_3d(slices int64, spacing float64) { _, _ = slices, spacing }
func __std_gfx_key_down(k int64) bool { _ = k; return false }
func __std_gfx_key_pressed(k int64) bool { _ = k; return false }
func __std_gfx_mouse_x() float64 { return 0 }
func __std_gfx_mouse_y() float64 { return 0 }
func __std_gfx_mouse_down(b int64) bool { _ = b; return false }
func __std_gfx_gamepad_connected(i int64) bool { _ = i; return false }
func __std_gfx_gamepad_axis(i, a int64) float64 { _, _ = i, a; return 0 }
func __std_gfx_gamepad_button(i, m int64) bool { _, _ = i, m; return false }

func __std_audio_init(sr int64) bool { _ = sr; return true }
func __std_audio_close() {}
func __std_audio_play_tone(freq float64, dur int64, vol float64, wave int64) bool { _, _, _, _ = freq, dur, vol, wave; return true }
func __std_audio_play_wav(path string, vol float64) bool { _, _ = path, vol; return true }
func __std_audio_play_pcm(ptr, n, sr int64) bool { _, _, _ = ptr, n, sr; return true }

func __std_serial_open(port string, baud int64) int64 { _, _ = port, baud; return -1 }
func __std_serial_write(h int64, data string) int64 { _, _ = h, data; return -1 }
func __std_serial_read(h, maxBytes int64) string { _, _ = h, maxBytes; return "" }
func __std_serial_close(h int64) bool { _ = h; return false }

func __std_hw_bit_set(reg, bit int64) int64 {
	if bit < 0 || bit >= 64 { return reg }
	return reg | (int64(1) << uint(bit))
}
func __std_hw_bit_clear(reg, bit int64) int64 {
	if bit < 0 || bit >= 64 { return reg }
	return reg &^ (int64(1) << uint(bit))
}
func __std_hw_bit_get(reg, bit int64) bool {
	if bit < 0 || bit >= 64 { return false }
	return (reg & (int64(1) << uint(bit))) != 0
}
func __std_hw_crc16(data string) int64 {
	var crc uint16 = 0xFFFF
	for i := 0; i < len(data); i++ {
		crc ^= uint16(data[i]) << 8
		for j := 0; j < 8; j++ {
			if (crc & 0x8000) != 0 { crc = (crc << 1) ^ 0x1021 } else { crc <<= 1 }
		}
	}
	return int64(crc)
}
func __std_hw_crc32(data string) int64 {
	var crc uint32 = 0xFFFFFFFF
	for i := 0; i < len(data); i++ {
		crc ^= uint32(data[i])
		for j := 0; j < 8; j++ {
			if (crc & 1) != 0 { crc = (crc >> 1) ^ 0xEDB88320 } else { crc >>= 1 }
		}
	}
	return int64(^crc)
}
`
}
