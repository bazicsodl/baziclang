package compiler

import (
	"encoding/binary"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"baziclang/internal/pkgm"
)

func startMockPostgresServer(t *testing.T, expectedPassword string) (string, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen mock pg: %v", err)
	}
	writeMsg := func(c net.Conn, mtype byte, payload []byte) {
		hdr := make([]byte, 5)
		hdr[0] = mtype
		binary.BigEndian.PutUint32(hdr[1:5], uint32(len(payload)+4))
		_, _ = c.Write(hdr)
		if len(payload) > 0 {
			_, _ = c.Write(payload)
		}
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				var lenBuf [4]byte
				if _, err := io.ReadFull(conn, lenBuf[:]); err != nil {
					return
				}
				slen := int(binary.BigEndian.Uint32(lenBuf[:])) - 4
				if slen <= 0 || slen > 8192 {
					return
				}
				startup := make([]byte, slen)
				if _, err := io.ReadFull(conn, startup); err != nil {
					return
				}
				// Request CleartextPassword (auth type 3)
				var authReq [4]byte
				binary.BigEndian.PutUint32(authReq[:], 3)
				writeMsg(conn, 'R', authReq[:])

				var phdr [5]byte
				if _, err := io.ReadFull(conn, phdr[:]); err != nil || phdr[0] != 'p' {
					return
				}
				plen := int(binary.BigEndian.Uint32(phdr[1:5])) - 4
				pbuf := make([]byte, plen)
				if _, err := io.ReadFull(conn, pbuf); err != nil {
					return
				}
				gotPw := strings.TrimRight(string(pbuf), "\x00")
				if gotPw != expectedPassword {
					writeMsg(conn, 'E', []byte("SERROR\x00Mpassword authentication failed\x00\x00"))
					return
				}
				// AuthOk + ReadyForQuery
				var okBuf [4]byte
				binary.BigEndian.PutUint32(okBuf[:], 0)
				writeMsg(conn, 'R', okBuf[:])
				writeMsg(conn, 'Z', []byte{'I'})

				// Simple Query loop
				for {
					var qhdr [5]byte
					if _, err := io.ReadFull(conn, qhdr[:]); err != nil {
						return
					}
					if qhdr[0] == 'X' {
						return
					}
					qlen := int(binary.BigEndian.Uint32(qhdr[1:5])) - 4
					qbuf := make([]byte, qlen)
					if qlen > 0 {
						if _, err := io.ReadFull(conn, qbuf); err != nil {
							return
						}
					}
					if qhdr[0] == 'Q' {
						// Send RowDescription for 2 columns: id, name
						var td []byte
						td = append(td, 0, 2)
						td = append(td, []byte("id\x00")...)
						td = append(td, make([]byte, 18)...)
						td = append(td, []byte("name\x00")...)
						td = append(td, make([]byte, 18)...)
						writeMsg(conn, 'T', td)

						// Send DataRow: ["1", "Bazic"]
						var dr []byte
						dr = append(dr, 0, 2)
						var fl [4]byte
						binary.BigEndian.PutUint32(fl[:], 1)
						dr = append(dr, fl[:]...)
						dr = append(dr, '1')
						binary.BigEndian.PutUint32(fl[:], 5)
						dr = append(dr, fl[:]...)
						dr = append(dr, []byte("Bazic")...)
						writeMsg(conn, 'D', dr)

						writeMsg(conn, 'C', []byte("SELECT 1\x00"))
						writeMsg(conn, 'Z', []byte{'I'})
					}
				}
			}(c)
		}
	}()
	return ln.Addr().String(), func() { _ = ln.Close() }
}

func TestPostgresWireProtocolGoAndLLVM(t *testing.T) {
	addr, stop := startMockPostgresServer(t, "bazic-secret")
	defer stop()

	root, err := projectRoot()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("BAZIC_HOME", root)

	src := `import "std"

fn main(): void {
    let addr = os_getenv("PG_TEST_ADDR").value
    let bad = pg_connect(addr, "postgres", password: "wrong", database: "appdb")
    let conn = pg_connect(addr, "postgres", password: "bazic-secret", database: "appdb")
    if !conn.is_ok {
        println("PG_CONNECT_FAIL:" + conn.err.message)
        return
    }
    let res = pg_query_json(conn.value, "SELECT id, name FROM users")
    pg_close(conn.value)
    if !bad.is_ok && res.is_ok && res.value.contains("\"SELECT 1\"") && res.value.contains("\"Bazic\"") {
        println("PG_WIRE_OK")
    } else {
        println("PG_WIRE_FAIL:" + res.value)
    }
}
`
	tmpDir := t.TempDir()
	if err := pkgm.Init(tmpDir, "pg_wire_test"); err != nil {
		t.Fatal(err)
	}
	if err := pkgm.AddDep(tmpDir, "std", filepath.Join(root, "std")); err != nil {
		t.Fatal(err)
	}
	if err := pkgm.Sync(tmpDir); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(tmpDir, "pg_test.bz")
	if err := os.WriteFile(entry, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PG_TEST_ADDR", addr)

	// Go backend
	goExe := filepath.Join(tmpDir, "pg_go.exe")
	if err := Build(BuildOptions{Input: entry, Out: goExe, Target: "native", Backend: "go"}); err != nil {
		t.Fatalf("pg go build failed: %v", err)
	}
	if out, err := exec.Command(goExe).CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "PG_WIRE_OK" {
		t.Fatalf("pg go run failed: err=%v out=%q", err, string(out))
	}

	// LLVM backend
	if _, err := findTool("clang", "BAZIC_CLANG"); err == nil {
		llvmExe := filepath.Join(tmpDir, "pg_llvm.exe")
		if err := Build(BuildOptions{Input: entry, Out: llvmExe, Target: "native", Backend: "llvm"}); err != nil {
			t.Fatalf("pg llvm build failed: %v", err)
		}
		if out, err := exec.Command(llvmExe).CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "PG_WIRE_OK" {
			t.Fatalf("pg llvm run failed: err=%v out=%q", err, string(out))
		}
	}
}
