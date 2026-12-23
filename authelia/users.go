package authelia

import (
	"errors"
	"fmt"
	"slices"
	"sort"

	"go.yaml.in/yaml/v3"
)

var (
	ErrUserNotFound = errors.New("authelia: user not found")
	ErrUserExists   = errors.New("authelia: user already exists")
)

// User is one entry of Authelia's users file.
type User struct {
	Username    string   `json:"username"`
	DisplayName string   `json:"display_name"`
	Email       string   `json:"email"`
	Groups      []string `json:"groups"`
	Disabled    bool     `json:"disabled"`
	Password    string   `json:"-"`
}

func (u User) InGroup(group string) bool {
	return slices.Contains(u.Groups, group)
}

type usersDocument struct {
	Users map[string]struct {
		DisplayName string   `yaml:"displayname"`
		Email       string   `yaml:"email"`
		Groups      []string `yaml:"groups"`
		Disabled    bool     `yaml:"disabled"`
		Password    string   `yaml:"password"`
	} `yaml:"users"`
}

// Users returns every user in the users file, ordered by username.
func (s *Store) Users() ([]User, error) {
	file, err := s.usersPath()
	if err != nil {
		return nil, err
	}

	contents, err := s.read(file)
	if err != nil {
		return nil, fmt.Errorf("read users: %w", err)
	}

	var document usersDocument
	if err := yaml.Unmarshal(contents, &document); err != nil {
		return nil, fmt.Errorf("parse %s: %w", file, err)
	}

	users := make([]User, 0, len(document.Users))
	for username, entry := range document.Users {
		groups := entry.Groups
		if groups == nil {
			groups = []string{}
		}

		users = append(users, User{
			Username:    username,
			DisplayName: entry.DisplayName,
			Email:       entry.Email,
			Groups:      groups,
			Disabled:    entry.Disabled,
			Password:    entry.Password,
		})
	}

	sort.Slice(users, func(i, j int) bool { return users[i].Username < users[j].Username })

	return users, nil
}

func (s *Store) User(username string) (User, error) {
	users, err := s.Users()
	if err != nil {
		return User{}, err
	}

	for _, user := range users {
		if user.Username == username {
			return user, nil
		}
	}

	return User{}, ErrUserNotFound
}

// Groups returns every group any user belongs to, plus the admin group.
func (s *Store) Groups() ([]string, error) {
	users, err := s.Users()
	if err != nil {
		return nil, err
	}

	groups := []string{s.AdminGroup}
	for _, user := range users {
		for _, group := range user.Groups {
			if !slices.Contains(groups, group) {
				groups = append(groups, group)
			}
		}
	}

	sort.Strings(groups)

	return groups, nil
}

// CreateUser adds a user, whose Password field holds the hash to store.
func (s *Store) CreateUser(user User) error {
	return s.editUsers(func(users *yaml.Node) error {
		if mappingValue(users, user.Username) != nil {
			return ErrUserExists
		}

		entry := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		writeUser(entry, user)
		setMappingValue(entry, "password", stringNode(user.Password))
		setMappingValue(users, user.Username, entry)

		return nil
	})
}

// UpdateUser rewrites a user's profile and leaves the password, and any
// fields this application doesn't manage, as they are.
func (s *Store) UpdateUser(user User) error {
	return s.editUsers(func(users *yaml.Node) error {
		entry := mappingValue(users, user.Username)
		if entry == nil || entry.Kind != yaml.MappingNode {
			return ErrUserNotFound
		}

		writeUser(entry, user)

		return nil
	})
}

func (s *Store) SetPassword(username, hash string) error {
	return s.editUsers(func(users *yaml.Node) error {
		entry := mappingValue(users, username)
		if entry == nil || entry.Kind != yaml.MappingNode {
			return ErrUserNotFound
		}

		setMappingValue(entry, "password", stringNode(hash))

		return nil
	})
}

func (s *Store) DeleteUser(username string) error {
	return s.editUsers(func(users *yaml.Node) error {
		if !deleteMappingValue(users, username) {
			return ErrUserNotFound
		}

		return nil
	})
}

// editUsers edits the users file as a YAML tree, so comments and fields that
// were written by hand or by Authelia survive.
func (s *Store) editUsers(edit func(users *yaml.Node) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := s.usersPath()
	if err != nil {
		return err
	}

	contents, err := s.read(file)
	if err != nil {
		return fmt.Errorf("read users: %w", err)
	}

	var document yaml.Node
	if err := yaml.Unmarshal(contents, &document); err != nil {
		return fmt.Errorf("parse %s: %w", file, err)
	}

	if document.Kind == 0 {
		document = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
	}

	root := document.Content[0]
	if root.Kind != yaml.MappingNode {
		root.Kind, root.Tag, root.Value, root.Content = yaml.MappingNode, "!!map", "", nil
	}

	users := mappingValue(root, "users")
	if users == nil || users.Kind != yaml.MappingNode {
		users = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		setMappingValue(root, "users", users)
	}

	if err := edit(users); err != nil {
		return err
	}

	updated, err := yaml.Marshal(&document)
	if err != nil {
		return fmt.Errorf("encode %s: %w", file, err)
	}

	return s.write(file, updated)
}

func writeUser(entry *yaml.Node, user User) {
	setMappingValue(entry, "disabled", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: fmt.Sprint(user.Disabled)})
	setMappingValue(entry, "displayname", stringNode(user.DisplayName))
	setMappingValue(entry, "email", stringNode(user.Email))

	groups := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, group := range user.Groups {
		groups.Content = append(groups.Content, stringNode(group))
	}
	setMappingValue(entry, "groups", groups)
}

func stringNode(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value, Style: yaml.SingleQuotedStyle}
}

func mappingValue(mapping *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}

	return nil
}

func setMappingValue(mapping *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			mapping.Content[i+1] = value

			return
		}
	}

	mapping.Content = append(mapping.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, value)
}

func deleteMappingValue(mapping *yaml.Node, key string) bool {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			mapping.Content = slices.Delete(mapping.Content, i, i+2)

			return true
		}
	}

	return false
}
