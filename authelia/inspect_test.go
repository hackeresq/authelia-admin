package authelia

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestATemplatedConfigurationIsUnreadableRatherThanAnError(t *testing.T) {
	store := NewStore(t.TempDir(), "/config", "admins")
	templated := "session:\n  secret: {{ secret \"/run/secrets/session\" }}\n{{- if true }}\nx: [\n{{ end }}\n"
	if err := os.WriteFile(filepath.Join(store.Dir, configFile), []byte(templated), 0o600); err != nil {
		t.Fatal(err)
	}

	if store.Inspect().Readable {
		t.Error("a templated configuration was reported as readable")
	}
	if reason := store.Incompatibility(); reason != "" {
		t.Errorf("a templated configuration was reported as incompatible: %s", reason)
	}

	store.UsersFile = filepath.Join(store.Dir, "elsewhere.yml")
	if err := store.CreateUser(User{Username: "jane", Groups: []string{"admins"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(store.UsersFile); err != nil {
		t.Errorf("AUTHELIA_USERS_FILE wasn't used: %v", err)
	}
}

func TestDockerReadsTheConfigurationFilesAutheliaLoads(t *testing.T) {
	cases := map[string]struct {
		container string
		want      []string
	}{
		"environment": {`{"Config":{"Env":["TZ=UTC","X_AUTHELIA_CONFIG=/config/configuration.yml,/config/oidc.yml"]}}`, []string{"/config/configuration.yml", "/config/oidc.yml"}},
		"command":     {`{"Config":{"Cmd":["--config","/a.yml,/b.yml"]}}`, []string{"/a.yml", "/b.yml"}},
		"arguments":   {`{"Args":["authelia","--config=/a.yml"],"Config":{}}`, []string{"/a.yml"}},
		"default":     {`{"Config":{"Env":["TZ=UTC"]}}`, []string{"/config/configuration.yml"}},
	}

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/containers/authelia/json" {
					w.WriteHeader(http.StatusNotFound)

					return
				}
				w.Write([]byte(test.container))
			}))
			t.Cleanup(docker.Close)

			files, err := Docker{Host: strings.Replace(docker.URL, "http://", "tcp://", 1), Container: "authelia"}.ConfigFiles(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(files, test.want) {
				t.Errorf("ConfigFiles() = %v, want %v", files, test.want)
			}
		})
	}
}
