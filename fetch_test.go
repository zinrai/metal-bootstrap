package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const chunk = "0123456789abcdef"

// A server that sends `chunks` chunks, `gap` apart, and then, when
// `thenStalls`, keeps the connection open without sending anything more.
func chunkServer(t *testing.T, chunks int, gap time.Duration, thenStalls bool) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i < chunks; i++ {
			w.Write([]byte(chunk))
			w.(http.Flusher).Flush()
			time.Sleep(gap)
		}
		if thenStalls {
			<-r.Context().Done()
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestDownloadThatGetsNoResponseIsGivenUp(t *testing.T) {
	srv := chunkServer(t, 0, 0, true)
	dest := filepath.Join(t.TempDir(), "file")

	start := time.Now()
	_, err := downloadTo(srv.URL, dest, 200*time.Millisecond)

	if err == nil {
		t.Fatal("download from a server that never answered returned no error")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("gave up after %s, want about the stall timeout of 200ms", elapsed)
	}
}

func TestDownloadThatStopsReceivingIsGivenUp(t *testing.T) {
	srv := chunkServer(t, 2, 0, true)
	dest := filepath.Join(t.TempDir(), "file")

	start := time.Now()
	_, err := downloadTo(srv.URL, dest, 200*time.Millisecond)

	if err == nil {
		t.Fatal("download from a server that stopped sending returned no error")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("gave up after %s, want about the stall timeout of 200ms", elapsed)
	}
}

// Six chunks 100ms apart take three times the stall timeout in all.
func TestDownloadLongerThanTheStallTimeoutCompletes(t *testing.T) {
	srv := chunkServer(t, 6, 100*time.Millisecond, false)
	dest := filepath.Join(t.TempDir(), "file")

	got, err := downloadTo(srv.URL, dest, 200*time.Millisecond)

	if err != nil {
		t.Fatalf("downloadTo: %v", err)
	}
	if want := sha256Hex(strings.Repeat(chunk, 6)); got != want {
		t.Errorf("sha256: got %s, want %s", got, want)
	}
}
