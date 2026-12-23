// Package authelia reads and writes the files an Authelia instance loads.
package authelia

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"go.yaml.in/yaml/v3"
)

const (
	configFile = "configuration.yml"
	usersFile  = "users_database.yml"
	oidcFile   = "oidc.yml"
	stateDir   = ".authelia-admin"
)

// Store is the Authelia configuration directory as this application sees it.
type Store struct {
	// Dir is the configuration directory as mounted into this container.
	Dir string
	// InternalDir is the same directory as Authelia's own container sees it.
	InternalDir string
	// AdminGroup is the group whose members may sign in to this application.
	AdminGroup string
	// UsersFile overrides where this application finds the users file, for
	// a configuration that doesn't name it in plain YAML.
	UsersFile string
	// PortalURL overrides where users reach Authelia, for a configuration
	// that doesn't name it in plain YAML.
	PortalURL string
	// ExternalProvider leaves the OpenID Connect secrets and signing keys to
	// Authelia's own configuration, so oidc.yml only holds clients.
	ExternalProvider bool

	mu sync.Mutex
}

func NewStore(dir, internalDir, adminGroup string) *Store {
	return &Store{Dir: dir, InternalDir: internalDir, AdminGroup: adminGroup}
}

// ConfigExists reports whether Authelia has a configuration someone wrote.
// Authelia's container image writes its configuration template on its first
// start, which configures nothing, so that file doesn't count.
func (s *Store) ConfigExists() bool {
	contents, err := os.ReadFile(s.path(configFile))

	return err == nil && !isTemplate(contents)
}

func isTemplate(contents []byte) bool {
	if !bytes.Contains(contents, []byte("Authelia Configuration")) {
		return false
	}

	var settings map[string]any
	if err := yaml.Unmarshal(contents, &settings); err != nil {
		return false
	}

	for _, section := range []string{"authentication_backend", "storage", "access_control", "notifier"} {
		if _, configured := settings[section]; configured {
			return false
		}
	}

	return true
}

// SetupNeeded reports whether Authelia still lacks a configuration or an
// administrator who can sign in.
func (s *Store) SetupNeeded() (bool, error) {
	if !s.ConfigExists() {
		return true, nil
	}

	users, err := s.Users()
	if err != nil {
		return false, err
	}

	for _, user := range users {
		if s.IsAdmin(user) {
			return false, nil
		}
	}

	return true, nil
}

// Incompatibility explains why this application can't manage the users of
// this Authelia installation, or returns "" when it can.
func (s *Store) Incompatibility() string {
	inspection := s.Inspect()
	if inspection.LDAP {
		return "Authelia keeps its users in an LDAP server. This application manages the users file, so it only works with the file backend (authentication_backend.file)."
	}

	if _, err := s.usersPath(); err != nil {
		return "Authelia's users file is at " + inspection.UsersPath + ", which is outside " + s.InternalDir +
			", the directory shared with this application. Move the users file into that directory, or mount it here and set AUTHELIA_USERS_FILE."
	}

	return ""
}

// Notifications returns the emails Authelia wrote to a file instead of
// sending them, and false when it sends its email or the file is out of reach.
func (s *Store) Notifications() (contents string, written time.Time, available bool) {
	relative, inside := s.shared(s.Inspect().NotificationsPath)
	if !inside {
		return "", time.Time{}, false
	}

	info, err := os.Stat(s.path(relative))
	if err != nil {
		return "", time.Time{}, true
	}

	file, err := s.read(relative)
	if err != nil {
		return "", time.Time{}, false
	}

	return string(file), info.ModTime(), true
}

// Portal returns where users reach Authelia, or "" when that's unknown.
func (s *Store) Portal() string {
	if s.PortalURL != "" {
		return strings.TrimRight(s.PortalURL, "/")
	}

	return strings.TrimRight(s.Inspect().PortalURL, "/")
}

// OIDCPath is oidc.yml as Authelia's container sees it.
func (s *Store) OIDCPath() string {
	return s.internalPath(oidcFile)
}

// ConfigPath is configuration.yml as Authelia's container sees it.
func (s *Store) ConfigPath() string {
	return s.internalPath(configFile)
}

func (s *Store) IsAdmin(user User) bool {
	return !user.Disabled && user.InGroup(s.AdminGroup)
}

func (s *Store) path(name string) string {
	if filepath.IsAbs(name) {
		return name
	}

	return filepath.Join(s.Dir, name)
}

func (s *Store) internalPath(name string) string {
	return filepath.ToSlash(filepath.Join(s.InternalDir, name))
}

func (s *Store) read(name string) ([]byte, error) {
	contents, err := os.ReadFile(s.path(name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	return contents, err
}

// write replaces a file atomically and keeps it readable by Authelia, which
// often runs as another user than this application.
func (s *Store) write(name string, contents []byte) error {
	target := s.path(name)
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(target), err)
	}

	owner, err := os.Stat(target)
	if errors.Is(err, fs.ErrNotExist) {
		owner, err = os.Stat(s.Dir)
	}
	if err != nil {
		return fmt.Errorf("stat %s: %w", target, err)
	}

	temp, err := os.CreateTemp(filepath.Dir(target), ".tmp-*")
	if err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	defer os.Remove(temp.Name())

	if _, err := temp.Write(contents); err != nil {
		temp.Close()

		return fmt.Errorf("write %s: %w", target, err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}

	if stat, ok := owner.Sys().(*syscall.Stat_t); ok {
		_ = os.Chown(temp.Name(), int(stat.Uid), int(stat.Gid))
	}
	if err := os.Chmod(temp.Name(), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}

	if err := os.Rename(temp.Name(), target); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}

	return nil
}

func (s *Store) remove(name string) error {
	err := os.Remove(s.path(name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	return err
}
