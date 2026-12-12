//go:build ignore

// capture stands in for a model provider's endpoint in run.sh's clean-input
// stage, so the stage sees the request Codex sends with no model run. It
// listens on a loopback port, which it writes to <file>.port, appends each
// request to <file> as one line of JSON, {method, path, body}, and answers
// each request with an error. A body that is not JSON is kept as a string.
//
//	go build -o <bin> capture.go && <bin> <file>
package main

import (
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: capture <file>")
	}
	out, err := os.OpenFile(os.Args[1], os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		log.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	if err := os.WriteFile(os.Args[1]+".port", []byte(port), 0o600); err != nil {
		log.Fatal(err)
	}
	var mu sync.Mutex
	log.Fatal(http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		kept := json.RawMessage(body)
		if !json.Valid(body) {
			kept, _ = json.Marshal(string(body))
		}
		line, _ := json.Marshal(struct {
			Method string          `json:"method"`
			Path   string          `json:"path"`
			Body   json.RawMessage `json:"body"`
		}{r.Method, r.URL.Path, kept})
		mu.Lock()
		_, _ = out.Write(append(line, '\n'))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":{"message":"kept by capture.go","type":"invalid_request_error"}}`)
	})))
}
