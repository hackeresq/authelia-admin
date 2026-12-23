package authelia

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDockerRestartsTheContainerAndWaitsForAuthelia(t *testing.T) {
	var restarted atomic.Bool
	docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/containers/authelia/restart" {
			restarted.Store(true)
			w.WriteHeader(http.StatusNoContent)

			return
		}

		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(docker.Close)

	var checks atomic.Int32
	autheliaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/health" || !restarted.Load() || checks.Add(1) < 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	t.Cleanup(autheliaServer.Close)

	restarter := Docker{
		Host:      strings.Replace(docker.URL, "http://", "tcp://", 1),
		Container: "authelia",
		Health:    HealthEndpoint{URL: autheliaServer.URL},
		Timeout:   10 * time.Second,
	}

	if err := restarter.Restart(context.Background()); err != nil {
		t.Fatal(err)
	}
	if checks.Load() < 2 {
		t.Error("Restart returned before Authelia was healthy")
	}
}

func TestDockerReportsARefusedRestart(t *testing.T) {
	docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(docker.Close)

	restarter := Docker{Host: strings.Replace(docker.URL, "http://", "tcp://", 1), Container: "missing", Timeout: time.Second}

	err := restarter.Restart(context.Background())
	if err == nil || !strings.Contains(err.Error(), `"missing"`) {
		t.Errorf("Restart returned %v, want an error naming the container", err)
	}
}

func TestDockerGivesUpWhenAutheliaStaysDown(t *testing.T) {
	docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(docker.Close)

	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(down.Close)

	restarter := Docker{
		Host:      strings.Replace(docker.URL, "http://", "tcp://", 1),
		Container: "authelia",
		Health:    HealthEndpoint{URL: down.URL},
		Timeout:   2 * time.Second,
	}

	if err := restarter.Restart(context.Background()); err == nil {
		t.Error("Restart succeeded although Authelia never became healthy")
	}
}
