package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"workerlab/internal/jobs"
)

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func newServer(t *testing.T, queueSize int, start bool) http.Handler {
	store := jobs.NewStore()
	pool := jobs.NewPool(jobs.Config{Workers: 2, BackgroundJobQueueSize: queueSize}, store)
	if start {
		pool.Start()
		t.Cleanup(func() { _ = pool.Shutdown(context.Background()) })
	}
	return New(pool, store)
}

func TestEx4_PostThenGet(t *testing.T) {
	h := newServer(t, 10, true)

	w := do(h, "POST", "/ops", `{"a":6,"op":"*","b":7}`)
	if w.Code != http.StatusAccepted {
		t.Fatalf("POST status = %d, want 202 (%s)", w.Code, w.Body)
	}
	var created struct{ ID string }
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID == "" {
		t.Fatalf("POST body = %s", w.Body)
	}

	deadline := time.Now().Add(time.Second)
	for {
		w = do(h, "GET", "/ops/"+created.ID, "")
		if strings.Contains(w.Body.String(), `"done"`) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("never finished: %d %s", w.Code, w.Body)
		}
		time.Sleep(time.Millisecond)
	}
	if !strings.Contains(w.Body.String(), `"result":42`) {
		t.Fatalf("body = %s", w.Body)
	}
}

func TestEx4_Errors(t *testing.T) {
	h := newServer(t, 10, true)
	cases := []struct {
		name, method, path, body string
		want                     int
	}{
		{"bad JSON", "POST", "/ops", `{`, 400},
		{"missing b", "POST", "/ops", `{"a":1,"op":"+"}`, 400},
		{"unknown op", "POST", "/ops", `{"a":1,"op":"%","b":2}`, 400},
		{"zero is a valid number", "POST", "/ops", `{"a":0,"op":"+","b":0}`, 202},
		{"unknown id", "GET", "/ops/nope", "", 404},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := do(h, c.method, c.path, c.body).Code; got != c.want {
				t.Fatalf("status = %d, want %d", got, c.want)
			}
		})
	}
}

func TestEx4_FullQueueIs503(t *testing.T) {
	h := newServer(t, 1, false) // workers never start
	body := `{"a":1,"op":"+","b":1}`
	if got := do(h, "POST", "/ops", body).Code; got != 202 {
		t.Fatalf("first POST = %d, want 202", got)
	}
	if got := do(h, "POST", "/ops", body).Code; got != 503 {
		t.Fatalf("second POST = %d, want 503", got)
	}
}
