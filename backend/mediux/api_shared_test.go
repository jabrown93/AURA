package mediux

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunReusesResponsesAcrossItemLogs(t *testing.T) {
	var requests atomic.Int32
	useFakeMediux(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) > 1 {
			if r.Header.Get("If-None-Match") != "version" {
				t.Error("missing ETag")
			}
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", "version")
		w.Write([]byte(`{"data":"set"}`))
	}))
	run := OncePerRun(testContext())
	for i, ctx := range []context.Context{run, SameRun(run, testContext()), testContext(), OncePerRun(testContext())} {
		var data string
		if _, err := getAPI(ctx, "/sets/1", &data, nil); err.Message != "" || data != "set" {
			t.Fatal(data, err)
		}
		if got := requests.Load(); got != int32(max(i, 1)) {
			t.Fatalf("step %d requests = %d", i, got)
		}
	}
}

func TestFailedDecodeDoesNotPoisonRun(t *testing.T) {
	var requests atomic.Int32
	useFakeMediux(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			w.Write([]byte(`{"data":123}`))
			return
		}
		w.Write([]byte(`{"data":"set"}`))
	}))
	run := OncePerRun(testContext())
	var data string
	if _, err := getAPI(run, "/bad", &data, nil); err.Message == "" {
		t.Fatal("expected decode failure")
	}
	if _, err := getAPI(run, "/bad", &data, nil); err.Message != "" || data != "set" {
		t.Fatal(data, err)
	}
}

func TestCacheOnlyMissingPaths(t *testing.T) {
	var requests atomic.Int32
	useFakeMediux(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path == "/missing" {
			w.WriteHeader(404)
		} else {
			w.WriteHeader(500)
		}
	}))
	run := OncePerRun(testContext())
	for range 2 {
		status, err := getAPI(run, "/missing", nil, nil)
		if status != 404 || err.Detail["status_code"] != 404 {
			t.Fatal(status, err)
		}
		err.Detail["status_code"] = 0
		if status, _ := getAPI(run, "/broken", nil, nil); status != 500 {
			t.Fatal(status)
		}
	}
	if requests.Load() != 3 {
		t.Fatal(requests.Load())
	}
	key := MediuxApiURL + "/missing"
	responseCache.Lock()
	cached := responseCache.entries[key]
	cached.until = time.Now().Add(-time.Second)
	responseCache.entries[key] = cached
	responseCache.Unlock()
	getAPI(run, "/missing", nil, nil)
	if requests.Load() != 4 {
		t.Fatal("expired miss reused")
	}
}

func TestCanceledWaiterLeavesSharedFetchRunning(t *testing.T) {
	var requests atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	useFakeMediux(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			close(started)
		}
		<-release
		w.Write([]byte(`{"data":"set"}`))
	}))
	ctx, cancel := context.WithCancel(testContext())
	defer cancel()
	done := make(chan string, 1)
	go func() { _, err := getAPI(ctx, "/sets/1", nil, nil); done <- err.Message }()
	<-started
	cancel()
	if <-done == "" {
		t.Error("canceled request succeeded")
	}
	// Release the server only after the second caller has joined the flight.
	var data string
	_, err := getAPI(&releaseOnWait{testContext(), release}, "/sets/1", &data, nil)
	if err.Message != "" || data != "set" || requests.Load() != 1 {
		t.Fatal(err, data, requests.Load())
	}
}

type releaseOnWait struct {
	context.Context
	release chan struct{}
}

func (c *releaseOnWait) Done() <-chan struct{} {
	close(c.release)
	return nil
}
