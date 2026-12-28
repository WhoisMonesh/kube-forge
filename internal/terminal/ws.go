package terminal

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// Handler upgrades GET /api/terminal to an RFC 6455 WebSocket backed by a real interactive PTY
// (zero external Go deps — uses python3 stdlib pty for portable macOS/Linux PTY + resize).
func Handler(shellCmd []string, kubeconfig string, allowed func() bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if allowed != nil && !allowed() {
			http.Error(w, "terminal locked: start an exam session first", http.StatusForbidden)
			return
		}
		if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			http.Error(w, "websocket upgrade required", http.StatusBadRequest)
			return
		}
		key := r.Header.Get("Sec-WebSocket-Key")
		if key == "" {
			http.Error(w, "missing Sec-WebSocket-Key", http.StatusBadRequest)
			return
		}
		hj, ok := w.(http.Hijacker)
		if !ok {
			http.Error(w, "hijacking unsupported", http.StatusInternalServerError)
			return
		}
		conn, brw, err := hj.Hijack()
		if err != nil {
			return
		}
		defer conn.Close()

		accept := computeAccept(key)
		resp := "HTTP/1.1 101 Switching Protocols\r\n" +
			"Upgrade: websocket\r\n" +
			"Connection: Upgrade\r\n" +
			"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"
		if _, err := conn.Write([]byte(resp)); err != nil {
			return
		}

		// Spawn interactive shell attached to a PTY pipe.
		args := shellCmd
		if len(args) == 0 {
			args = []string{"bash"}
		}
		pyBridge := `import fcntl, json, os, pty, select, struct, sys, termios

def set_size(fd, rows, cols):
    try:
        fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", rows, cols, 0, 0))
    except OSError:
        pass

pid, fd = pty.fork()
if pid == 0:
    os.execvp(sys.argv[1], sys.argv[1:])

set_size(fd, 30, 120)
RESIZE_PREFIX = b"\x1b]KF_RESIZE;"
RESIZE_END = b"\x07"
while True:
    r, _, _ = select.select([fd, 0], [], [])
    if fd in r:
        try:
            d = os.read(fd, 4096)
            if not d:
                break
            os.write(1, d)
        except OSError:
            break
    if 0 in r:
        d = os.read(0, 4096)
        if not d:
            break
        while RESIZE_PREFIX in d:
            i = d.find(RESIZE_PREFIX)
            j = d.find(RESIZE_END, i + len(RESIZE_PREFIX))
            if j == -1:
                break
            before = d[:i]
            payload = d[i + len(RESIZE_PREFIX):j]
            d = before + d[j + 1:]
            try:
                dims = json.loads(payload.decode())
                set_size(fd, int(dims.get("rows", 30)), int(dims.get("cols", 120)))
            except Exception:
                pass
        if d:
            os.write(fd, d)
`
		cmd := exec.Command("python3", append([]string{"-u", "-c", pyBridge}, args...)...)
		cmd.Env = append(os.Environ(), "TERM=xterm-256color")
		if kubeconfig != "" {
			cmd.Env = append(cmd.Env, "KUBECONFIG="+kubeconfig)
		}
		stdin, err := cmd.StdinPipe()
		if err != nil {
			return
		}
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return
		}
		cmd.Stderr = cmd.Stdout
		if err := cmd.Start(); err != nil {
			_ = writeFrame(conn, 0x1, []byte("\r\n[kube-forge] failed to spawn shell: "+err.Error()+"\r\n"))
			return
		}
		defer func() {
			_ = stdin.Close()
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
			_ = cmd.Wait()
		}()

		var writeMu sync.Mutex
		send := func(opcode byte, payload []byte) error {
			writeMu.Lock()
			defer writeMu.Unlock()
			return writeFrame(conn, opcode, payload)
		}

		// PTY -> WebSocket
		done := make(chan struct{})
		go func() {
			defer close(done)
			buf := make([]byte, 4096)
			for {
				n, err := stdout.Read(buf)
				if n > 0 {
					if werr := send(0x1, buf[:n]); werr != nil {
						return
					}
				}
				if err != nil {
					return
				}
			}
		}()

		// WebSocket -> PTY
		for {
			op, data, err := readFrame(brw.Reader)
			if err != nil {
				break
			}
			switch op {
			case 0x8: // close
				_ = send(0x8, nil)
				<-done
				return
			case 0x9: // ping
				_ = send(0xA, data)
			case 0x1, 0x2:
				// Forward terminal resize control messages via OSC escape so the Python PTY executes TIOCSWINSZ.
				if len(data) > 0 && data[0] == '{' {
					var ctrl struct {
						Type string `json:"type"`
						Cols int    `json:"cols"`
						Rows int    `json:"rows"`
					}
					if json.Unmarshal(data, &ctrl) == nil && ctrl.Type == "resize" && ctrl.Cols > 0 && ctrl.Rows > 0 {
						esc := []byte("\x1b]KF_RESIZE;" + string(data) + "\x07")
						_, _ = stdin.Write(esc)
						continue
					}
				}
				if _, err := stdin.Write(data); err != nil {
					<-done
					return
				}
			}
		}
	})
}

func computeAccept(key string) string {
	h := sha1.New()
	_, _ = io.WriteString(h, key+wsGUID)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func readFrame(r *bufio.Reader) (byte, []byte, error) {
	hdr := make([]byte, 2)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return 0, nil, err
	}
	opcode := hdr[0] & 0x0F
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7F)
	switch length {
	case 126:
		ext := make([]byte, 2)
		if _, err := io.ReadFull(r, ext); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext))
	case 127:
		ext := make([]byte, 8)
		if _, err := io.ReadFull(r, ext); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext)
	}
	if length > 1<<20 {
		return 0, nil, errors.New("frame too large")
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(r, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
	}
	return opcode, payload, nil
}

func writeFrame(w io.Writer, opcode byte, payload []byte) error {
	var hdr [10]byte
	hdr[0] = 0x80 | opcode
	n := 2
	l := len(payload)
	switch {
	case l < 126:
		hdr[1] = byte(l)
	case l <= 65535:
		hdr[1] = 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(l))
		n = 4
	default:
		hdr[1] = 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(l))
		n = 10
	}
	if _, err := w.Write(hdr[:n]); err != nil {
		return err
	}
	if l > 0 {
		_, err := w.Write(payload)
		return err
	}
	return nil
}
