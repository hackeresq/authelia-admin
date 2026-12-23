// Package authelia reads and writes the files an Authelia instance loads.
package authelia

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"syscall"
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

	mu sync.Mutex
}

func NewStore(dir, internalDir, adminGroup string) *Store {
	return &Store{Dir: dir, InternalDir: internalDir, AdminGroup: adminGroup}
}

func (s *Store) ConfigExists() bool {
	_, err := os.Stat(s.path(configFile))

	return err == nil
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

func (s *Store) IsAdmin(user User) bool {
	return !user.Disabled && user.InGroup(s.AdminGroup)
}

func (s *Store) path(name ...string) string {
	return filepath.Join(append([]string{s.Dir}, name...)...)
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
