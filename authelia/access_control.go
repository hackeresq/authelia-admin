package authelia

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"

	"go.yaml.in/yaml/v3"
)

// ErrConfigChanged reports that configuration.yml changed after the rules
// being saved were read from it.
var ErrConfigChanged = errors.New("authelia: configuration.yml changed since these rules were loaded")

// AccessControl is the access_control section of configuration.yml: which
// policy applies to a request for a site Authelia protects.
type AccessControl struct {
	DefaultPolicy string `json:"default_policy"`
	Rules         []Rule `json:"rules"`
	// Networks names the networks the section defines, which rules may use.
	Networks []string `json:"networks"`
	// Version identifies the configuration these rules were read from.
	Version string `json:"version"`
}

// Rule is one access control rule. Authelia applies the first rule that
// matches a request.
type Rule struct {
	// Original is the rule's position when it was read, or -1 for a new rule.
	Original  int      `json:"original"`
	Domains   []string `json:"domains"`
	Policy    string   `json:"policy"`
	Subjects  []string `json:"subjects"`
	Networks  []string `json:"networks"`
	Resources []string `json:"resources"`
	Methods   []string `json:"methods"`
	// Advanced names the parts of the rule a form can't express. Such a
	// rule can be moved or deleted, and otherwise stays as it was written.
	Advanced []string `json:"advanced"`
}

// AccessControl reads the access control rules.
func (s *Store) AccessControl() (AccessControl, error) {
	contents, err := s.read(configFile)
	if err != nil {
		return AccessControl{}, err
	}

	_, section, err := accessControlNode(contents)
	if err != nil {
		return AccessControl{}, err
	}

	access := AccessControl{Rules: []Rule{}, Networks: []string{}, Version: version(contents)}
	if policy := mappingValue(section, "default_policy"); policy != nil {
		access.DefaultPolicy = policy.Value
	}

	if networks := mappingValue(section, "networks"); networks != nil {
		for _, network := range networks.Content {
			if name := mappingValue(network, "name"); name != nil {
				access.Networks = append(access.Networks, name.Value)
			}
		}
	}

	if rules := mappingValue(section, "rules"); rules != nil {
		for i, node := range rules.Content {
			access.Rules = append(access.Rules, readRule(node, i))
		}
	}

	return access, nil
}

// SetAccessControl replaces the access control rules, keeping every rule it
// can't express and the comments around the ones it can. It returns the
// configuration it replaced, for [Store.RestoreConfig].
func (s *Store) SetAccessControl(access AccessControl) (previous []byte, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	previous, err = s.read(configFile)
	if err != nil {
		return nil, err
	}
	if version(previous) != access.Version {
		return nil, ErrConfigChanged
	}

	updated, err := renderAccessControl(previous, access)
	if err != nil {
		return nil, err
	}

	return previous, s.write(configFile, updated)
}

// DraftAccessControl writes the configuration these rules would produce next
// to configuration.yml, for Authelia to validate before it's used, and returns
// its path as Authelia's container sees it.
func (s *Store) DraftAccessControl(access AccessControl) (path string, discard func(), err error) {
	current, err := s.read(configFile)
	if err != nil {
		return "", nil, err
	}

	draft, err := renderAccessControl(current, access)
	if err != nil {
		return "", nil, err
	}

	const name = "configuration.draft.yml"
	if err := s.write(name, draft); err != nil {
		return "", nil, err
	}

	return s.internalPath(name), func() { _ = s.remove(name) }, nil
}

func renderAccessControl(config []byte, access AccessControl) ([]byte, error) {
	document, section, err := accessControlNode(config)
	if err != nil {
		return nil, err
	}

	var originals []*yaml.Node
	if rules := mappingValue(section, "rules"); rules != nil {
		originals = rules.Content
	}

	rules := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, rule := range access.Rules {
		node := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		if rule.Original >= 0 && rule.Original < len(originals) {
			node = originals[rule.Original]
		}

		if len(readRule(node, rule.Original).Advanced) == 0 {
			writeRule(node, rule)
		}
		rules.Content = append(rules.Content, node)
	}

	setMappingValue(section, "default_policy", stringNode(access.DefaultPolicy))
	if len(rules.Content) > 0 {
		setMappingValue(section, "rules", rules)
	} else {
		deleteMappingValue(section, "rules")
	}

	updated, err := yaml.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", configFile, err)
	}

	return updated, nil
}

// accessControlNode parses the configuration and returns its access_control
// section, adding one when the configuration has none.
func accessControlNode(config []byte) (document, section *yaml.Node, err error) {
	document = &yaml.Node{}
	if err := yaml.Unmarshal(config, document); err != nil || document.Kind == 0 || document.Content[0].Kind != yaml.MappingNode || isTemplate(config) {
		return nil, nil, ErrConfigUnreadable
	}

	section = mappingValue(document.Content[0], "access_control")
	if section == nil || section.Kind != yaml.MappingNode {
		section = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		setMappingValue(document.Content[0], "access_control", section)
	}

	return document, section, nil
}

func version(config []byte) string {
	digest := sha256.Sum256(config)

	return hex.EncodeToString(digest[:8])
}

var ruleSettings = []string{"domain", "policy", "subject", "networks", "resources", "methods"}

func readRule(node *yaml.Node, position int) Rule {
	rule := Rule{Original: position, Domains: []string{}, Subjects: []string{}, Networks: []string{}, Resources: []string{}, Methods: []string{}, Advanced: []string{}}
	if node.Kind != yaml.MappingNode {
		rule.Advanced = append(rule.Advanced, "not a list of settings")

		return rule
	}

	for i := 0; i+1 < len(node.Content); i += 2 {
		setting, value := node.Content[i].Value, node.Content[i+1]

		switch setting {
		case "policy":
			rule.Policy = value.Value
		case "domain":
			rule.Domains = scalars(value)
		case "networks":
			rule.Networks = scalars(value)
		case "resources":
			rule.Resources = scalars(value)
		case "methods":
			rule.Methods = scalars(value)
		case "subject":
			subjects, anyOf := readSubjects(value)
			rule.Subjects = subjects
			if !anyOf {
				rule.Advanced = append(rule.Advanced, "subjects that must all match")
			}
		default:
			rule.Advanced = append(rule.Advanced, setting)
		}
	}

	return rule
}

// readSubjects reads a rule's subjects. A form lists subjects of which any
// one may match, so it can't express a list whose subjects must all match.
func readSubjects(value *yaml.Node) (subjects []string, anyOf bool) {
	if value.Kind == yaml.ScalarNode {
		return []string{value.Value}, true
	}

	subjects = []string{}
	nested := 0
	for _, item := range value.Content {
		if item.Kind == yaml.SequenceNode {
			nested++
			if len(item.Content) != 1 {
				return scalars(value), false
			}
			subjects = append(subjects, item.Content[0].Value)
		} else {
			subjects = append(subjects, item.Value)
		}
	}

	return subjects, nested == len(value.Content) || len(value.Content) == 1
}

func writeRule(node *yaml.Node, rule Rule) {
	lists := map[string][]string{"domain": rule.Domains, "networks": rule.Networks, "resources": rule.Resources, "methods": rule.Methods}

	for _, setting := range ruleSettings {
		switch setting {
		case "policy":
			setMappingValue(node, "policy", stringNode(rule.Policy))
		case "subject":
			switch len(rule.Subjects) {
			case 0:
				deleteMappingValue(node, "subject")
			case 1:
				setMappingValue(node, "subject", stringNode(rule.Subjects[0]))
			default:
				anyOf := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
				for _, subject := range rule.Subjects {
					anyOf.Content = append(anyOf.Content, &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Style: yaml.FlowStyle, Content: []*yaml.Node{stringNode(subject)}})
				}
				setMappingValue(node, "subject", anyOf)
			}
		default:
			if len(lists[setting]) == 0 {
				deleteMappingValue(node, setting)

				continue
			}
			if existing := mappingValue(node, setting); existing != nil && slices.Equal(scalars(existing), lists[setting]) {
				continue
			}

			list := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
			for _, item := range lists[setting] {
				list.Content = append(list.Content, stringNode(item))
			}
			setMappingValue(node, setting, list)
		}
	}
}

// scalars reads a setting that holds one value or a list of them.
func scalars(value *yaml.Node) []string {
	if value.Kind == yaml.ScalarNode {
		return []string{value.Value}
	}

	list := make([]string, 0, len(value.Content))
	for _, item := range value.Content {
		if item.Kind == yaml.ScalarNode {
			list = append(list, item.Value)
		} else {
			for _, nested := range item.Content {
				list = append(list, nested.Value)
			}
		}
	}

	return list
}
