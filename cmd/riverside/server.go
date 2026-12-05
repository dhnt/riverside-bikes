package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type serverInfo struct {
	PID  int    `json:"pid"`
	Port int    `json:"port"`
	URL  string `json:"url"`
}

func serverPath() string { return filepath.Join(stateDir(), "server.json") }

func readServer() *serverInfo {
	data, err := os.ReadFile(serverPath())
	if err != nil {
		return nil
	}
	var info serverInfo
	if json.Unmarshal(data, &info) != nil || info.PID == 0 {
		return nil
	}
	return &info
}

func serverAlive(info *serverInfo) bool {
	if info == nil {
		return false
	}
	proc, err := os.FindProcess(info.PID)
	if err != nil {
		return false
	}
	if err := proc.Signal(syscall.Signal(0)); err != nil {
		return false
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(info.Port)), time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func cmdStart(args []string) {
	parseFlags(args, nil, nil)
	if info := readServer(); serverAlive(info) {
		printJSON(map[string]any{"status": "running", "url": info.URL})
		return
	}
	if err := os.MkdirAll(stateDir(), 0o755); err != nil {
		fail("cannot create %s: %v", stateDir(), err)
	}
	exe, err := os.Executable()
	if err != nil {
		fail("cannot find own executable: %v", err)
	}
	readyPath := filepath.Join(stateDir(), "ready")
	os.Remove(readyPath)
	cmd := exec.Command(exe, "serve")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdin = nil
	var logf *os.File
	if f, err := os.OpenFile(filepath.Join(stateDir(), "server.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
		logf = f
		cmd.Stdout = logf
		cmd.Stderr = logf
	} else {
		cmd.Stdout, cmd.Stderr = nil, nil
	}
	if err := cmd.Start(); err != nil {
		if logf != nil {
			logf.Close()
		}
		fail("cannot start server: %v", err)
	}
	if logf != nil {
		logf.Close()
	}
	// Wait until the server writes its ready file and the pages answer.
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		info := readServer()
		if info != nil {
			resp, err := http.Get(info.URL)
			if err == nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					printJSON(map[string]any{"status": "running", "url": info.URL})
					return
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	fail("server did not answer")
}

func cmdStop(args []string) {
	parseFlags(args, nil, nil)
	info := readServer()
	if info != nil {
		if proc, err := os.FindProcess(info.PID); err == nil {
			_ = proc.Signal(syscall.SIGTERM)
			for i := 0; i < 20; i++ {
				time.Sleep(100 * time.Millisecond)
				if !serverAlive(info) {
					break
				}
			}
			if serverAlive(info) {
				_ = proc.Kill()
			}
		}
		os.Remove(serverPath())
	}
	os.Exit(0)
}

func serveForever() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleHome)
	mux.HandleFunc("/item/", handleItem)
	mux.HandleFunc("/order", handleOrder)
	mux.HandleFunc("/book", handleBook)
	mux.HandleFunc("/staff", handleStaff)
	mux.HandleFunc("/app.js", handleAppJS)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot listen: %v\n", err)
		os.Exit(1)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	info := serverInfo{
		PID:  os.Getpid(),
		Port: port,
		URL:  "http://localhost:" + strconv.Itoa(port) + "/",
	}
	if err := os.MkdirAll(stateDir(), 0o755); err == nil {
		if data, err := json.Marshal(info); err == nil {
			tmp := serverPath() + ".tmp"
			if os.WriteFile(tmp, data, 0o644) == nil {
				_ = os.Rename(tmp, serverPath())
			}
			_ = os.WriteFile(filepath.Join(stateDir(), "ready"), []byte("ready"), 0o644)
		}
	}
	fmt.Fprintf(os.Stderr, "riverside serving on %s\n", info.URL)
	if err := http.Serve(ln, mux); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "serve: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

var _ = strings.TrimSpace
