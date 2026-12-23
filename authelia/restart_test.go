package authelia

import (
	"context"
	"fmt"
	"io"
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

func TestDockerRunsAutheliasCommandLineInItsContainer(t *testing.T) {
	exit := 0
	docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /containers/authelia/exec":
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), `"Cmd":["authelia","storage","user","totp","delete","zoe"]`) {
				t.Errorf("exec created with %s", body)
			}
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"Id":"abc123"}`))
		case "POST /exec/abc123/start":
			w.Write([]byte("Error: no TOTP configuration for user 'zoe'\r\nUsage: ...\r\n"))
		case "GET /exec/abc123/json":
			fmt.Fprintf(w, `{"ExitCode":%d}`, exit)
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	t.Cleanup(docker.Close)

	restarter := Docker{Host: strings.Replace(docker.URL, "http://", "tcp://", 1), Container: "authelia"}

	output, err := restarter.Run(context.Background(), "storage", "user", "totp", "delete", "zoe")
	if err != nil || !strings.HasPrefix(output, "Error: no TOTP") {
		t.Errorf("Run() = %q, %v", output, err)
	}

	exit = 1
	_, err = restarter.Run(context.Background(), "storage", "user", "totp", "delete", "zoe")
	if err == nil || err.Error() != "authelia storage user totp delete zoe failed: no TOTP configuration for user 'zoe'" {
		t.Errorf("a failed command returned %v", err)
	}
}
