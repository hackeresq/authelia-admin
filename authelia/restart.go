package authelia

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrManualRestart reports that this application can't restart Authelia
// itself, so the files it wrote take effect once someone restarts it.
var ErrManualRestart = errors.New("authelia: restart Authelia to apply the changes")

// Restarter restarts Authelia and waits until it serves requests again.
type Restarter interface {
	Restart(ctx context.Context) error
}

// Healther reports whether Authelia serves requests right now.
type Healther interface {
	Healthy(ctx context.Context) bool
}

// ManualRestart is the [Restarter] of an installation without Docker access.
type ManualRestart struct{}

func (ManualRestart) Restart(context.Context) error {
	return ErrManualRestart
}

// Docker restarts Authelia's container through the Docker Engine API.
type Docker struct {
	// Host is the Docker endpoint, as tcp://host:port or unix:///path.
	Host string
	// Container is the name of Authelia's container.
	Container string
	// Health checks Authelia after the restart.
	Health Healther
	// Timeout is how long Authelia may take to come back.
	Timeout time.Duration
}

func (d Docker) Restart(ctx context.Context) error {
	client, base, err := d.client()
	if err != nil {
		return err
	}

	endpoint := base + "/containers/" + url.PathEscape(d.Container) + "/restart?t=10"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return fmt.Errorf("restart Authelia: %w", err)
	}

	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("restart Authelia: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("restart Authelia: Docker answered %s for container %q", response.Status, d.Container)
	}

	return d.awaitHealthy(ctx)
}

func (d Docker) awaitHealthy(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, d.Timeout)
	defer cancel()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("Authelia did not become healthy within %s of restarting", d.Timeout)
		case <-ticker.C:
			if d.Health.Healthy(ctx) {
				return nil
			}
		}
	}
}

func (d Docker) client() (*http.Client, string, error) {
	scheme, address, ok := strings.Cut(d.Host, "://")
	if !ok {
		return nil, "", fmt.Errorf("DOCKER_HOST %q must start with tcp:// or unix://", d.Host)
	}

	switch scheme {
	case "unix":
		transport := &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "unix", address)
			},
		}

		return &http.Client{Transport: transport, Timeout: time.Minute}, "http://docker", nil
	case "tcp", "http":
		return &http.Client{Timeout: time.Minute}, "http://" + address, nil
	default:
		return nil, "", fmt.Errorf("DOCKER_HOST %q must start with tcp:// or unix://", d.Host)
	}
}

// HealthEndpoint checks Authelia's own health route.
type HealthEndpoint struct {
	// URL is Authelia's address as this application reaches it.
	URL string
}

func (h HealthEndpoint) Healthy(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(h.URL, "/")+"/api/health", nil)
	if err != nil {
		return false
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return false
	}
	defer response.Body.Close()

	return response.StatusCode == http.StatusOK
}
