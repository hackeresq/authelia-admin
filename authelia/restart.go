package authelia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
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

// ConfigFiles returns the configuration files Authelia's container is told
// to load, in order, as that container sees them.
func (d Docker) ConfigFiles(ctx context.Context) ([]string, error) {
	client, base, err := d.client()
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/containers/"+url.PathEscape(d.Container)+"/json", nil)
	if err != nil {
		return nil, fmt.Errorf("inspect Authelia: %w", err)
	}

	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("inspect Authelia: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("inspect Authelia: Docker answered %s for container %q", response.Status, d.Container)
	}

	var container struct {
		Args   []string
		Config struct {
			Env []string
			Cmd []string
		}
	}
	if err := json.NewDecoder(response.Body).Decode(&container); err != nil {
		return nil, fmt.Errorf("inspect Authelia: %w", err)
	}

	arguments := append(slices.Clone(container.Config.Cmd), container.Args...)
	for i, argument := range arguments {
		if value, ok := strings.CutPrefix(argument, "--config="); ok {
			return strings.Split(value, ","), nil
		}
		if (argument == "--config" || argument == "-c") && i+1 < len(arguments) {
			return strings.Split(arguments[i+1], ","), nil
		}
	}

	for _, variable := range container.Config.Env {
		if value, ok := strings.CutPrefix(variable, "X_AUTHELIA_CONFIG="); ok {
			return strings.Split(value, ","), nil
		}
	}

	return []string{"/config/configuration.yml"}, nil
}

// ConfigLister reports which configuration files Authelia loads.
type ConfigLister interface {
	ConfigFiles(ctx context.Context) ([]string, error)
}

// Commander runs Authelia's own command line, for the changes that only it
// can make to its database.
type Commander interface {
	// Run runs the authelia command with the given arguments and returns
	// what it printed.
	Run(ctx context.Context, arguments ...string) (string, error)
}

// Run runs the authelia command inside Authelia's container, so it uses the
// same version, configuration, and database as Authelia itself.
func (d Docker) Run(ctx context.Context, arguments ...string) (string, error) {
	client, base, err := d.client()
	if err != nil {
		return "", err
	}

	var created struct{ Id string }
	create := map[string]any{"AttachStdout": true, "AttachStderr": true, "Tty": true, "Cmd": append([]string{"authelia"}, arguments...)}
	if err := d.post(ctx, client, base+"/containers/"+url.PathEscape(d.Container)+"/exec", create, http.StatusCreated, &created); err != nil {
		return "", fmt.Errorf("run authelia %s: %w", strings.Join(arguments, " "), err)
	}

	var output strings.Builder
	if err := d.post(ctx, client, base+"/exec/"+created.Id+"/start", map[string]any{"Detach": false, "Tty": true}, http.StatusOK, &output); err != nil {
		return "", fmt.Errorf("run authelia %s: %w", strings.Join(arguments, " "), err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/exec/"+created.Id+"/json", nil)
	if err != nil {
		return "", err
	}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("run authelia %s: %w", strings.Join(arguments, " "), err)
	}
	defer response.Body.Close()

	var finished struct{ ExitCode int }
	if err := json.NewDecoder(response.Body).Decode(&finished); err != nil {
		return "", fmt.Errorf("run authelia %s: %w", strings.Join(arguments, " "), err)
	}

	printed := strings.TrimSpace(output.String())
	if finished.ExitCode != 0 {
		return printed, &CommandError{Arguments: arguments, Output: printed}
	}

	return printed, nil
}

// CommandError reports that an authelia command ran and failed.
type CommandError struct {
	Arguments []string
	Output    string
}

func (e *CommandError) Error() string {
	lines := strings.Split(e.Output, "\n")

	return "authelia " + strings.Join(e.Arguments, " ") + " failed: " + strings.TrimPrefix(strings.TrimSpace(lines[0]), "Error: ")
}

// post sends a JSON body, and decodes the answer into a struct or copies it
// into a strings.Builder.
func (d Docker) post(ctx context.Context, client *http.Client, endpoint string, body any, want int, into any) error {
	encoded, err := json.Marshal(body)
	if err != nil {
		return err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(encoded))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != want {
		return fmt.Errorf("Docker answered %s for container %q", response.Status, d.Container)
	}

	if output, ok := into.(*strings.Builder); ok {
		_, err = io.Copy(output, response.Body)

		return err
	}

	return json.NewDecoder(response.Body).Decode(into)
}
