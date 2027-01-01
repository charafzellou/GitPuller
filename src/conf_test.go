package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"testing"
)

func TestSetVarEnvsDoesNotPrintToken(t *testing.T) {
	raw := make([]byte, 20)
	rand.Read(raw)
	secret := hex.EncodeToString(raw)

	for _, mode := range []string{"users", "orgs"} {
		t.Setenv("MODE", mode)
		t.Setenv("PSEUDONAME", "octocat")
		t.Setenv("PERSONAL_ACCESS_TOKEN", secret)

		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		stdout := os.Stdout
		var logs bytes.Buffer
		os.Stdout = w
		log.SetOutput(&logs)
		_, _, token := setVarEnvs()
		os.Stdout = stdout
		log.SetOutput(os.Stderr)
		w.Close()
		out, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}

		if token != secret {
			t.Fatalf("%s: token was not returned unchanged", mode)
		}
		if strings.Contains(string(out)+logs.String(), secret) {
			t.Errorf("%s: the token appears in the output", mode)
		}
	}
}

func TestListenAddress(t *testing.T) {
	t.Setenv("LISTEN_ADDR", "")
	host, port, err := net.SplitHostPort(listenAddress())
	if err != nil {
		t.Fatal(err)
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() || port != "3000" {
		t.Errorf("default address is %s:%s, want a loopback address on port 3000", host, port)
	}

	t.Setenv("LISTEN_ADDR", `"0.0.0.0:3000" `)
	if got := listenAddress(); got != "0.0.0.0:3000" {
		t.Errorf("listenAddress() = %q, want 0.0.0.0:3000", got)
	}
}
