package core

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Frontmatter keeps the raw YAML lines of a note and a parsed yaml.Node used
// for reading. Writes patch only the lines of the key being changed, so key
// order, comments, quoting and untouched values stay byte-for-byte equal.
type Frontmatter struct {
	lines []string
	root  *yaml.Node // mapping node
}

func parseFrontmatter(text string) (*Frontmatter, error) {
	fm := &Frontmatter{}
	if text != "" {
		fm.lines = strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	}
	if err := fm.reparse(); err != nil {
		return nil, err
	}
	return fm, nil
}

func (f *Frontmatter) reparse() error {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(f.String()), &doc); err != nil {
		return fmt.Errorf("frontmatter: %w", err)
	}
	if len(doc.Content) == 0 {
		f.root = &yaml.Node{Kind: yaml.MappingNode}
		return nil
	}
	if doc.Content[0].Kind != yaml.MappingNode {
		return fmt.Errorf("frontmatter: no es un mapa clave: valor")
	}
	f.root = doc.Content[0]
	return nil
}

// String returns the frontmatter text (without the --- fences), ending in "\n".
func (f *Frontmatter) String() string {
	if len(f.lines) == 0 {
		return ""
	}
	return strings.Join(f.lines, "\n") + "\n"
}

func (f *Frontmatter) find(key string) (k, v *yaml.Node, idx int) {
	for i := 0; i+1 < len(f.root.Content); i += 2 {
		if f.root.Content[i].Value == key {
			return f.root.Content[i], f.root.Content[i+1], i
		}
	}
	return nil, nil, -1
}

// Has reports whether key exists.
func (f *Frontmatter) Has(key string) bool {
	k, _, _ := f.find(key)
	return k != nil
}

// Get returns the scalar value of key ("" if missing, null or not a scalar).
func (f *Frontmatter) Get(key string) string {
	_, v, _ := f.find(key)
	if v == nil || v.Kind != yaml.ScalarNode || v.Tag == "!!null" {
		return ""
	}
	return v.Value
}

// GetList returns a sequence value as strings (a scalar becomes one element).
func (f *Frontmatter) GetList(key string) []string {
	_, v, _ := f.find(key)
	if v == nil {
		return nil
	}
	switch v.Kind {
	case yaml.SequenceNode:
		out := make([]string, 0, len(v.Content))
		for _, c := range v.Content {
			if c.Kind == yaml.ScalarNode {
				out = append(out, c.Value)
			}
		}
		return out
	case yaml.ScalarNode:
		if v.Tag == "!!null" || v.Value == "" {
			return nil
		}
		return []string{v.Value}
	}
	return nil
}

// Value kinds for Set.
const (
	Plain  = iota // written as is: numbers, dates, slugs
	Quoted        // written as a double-quoted YAML string
)

// Set writes key = value. Empty value writes "key:" (null). If the current
// value is already equal, nothing changes. Missing keys are appended.
// It returns whether the text changed.
func (f *Frontmatter) Set(key, value string, kind int) (bool, error) {
	k, v, idx := f.find(key)
	if k != nil && v.Kind == yaml.ScalarNode {
		cur := v.Value
		if v.Tag == "!!null" {
			cur = ""
		}
		if cur == value {
			return false, nil
		}
	}
	line := key + ":"
	if value != "" {
		line += " " + renderScalar(value, kind)
	}
	if k == nil {
		f.lines = append(f.lines, line)
		return true, f.reparse()
	}
	start := k.Line - 1
	end := lastLine(v) // 1-based, inclusive
	if idx+2 < len(f.root.Content) {
		next := f.root.Content[idx+2].Line - 1 // 1-based line of previous line
		if end > next {
			end = next
		}
	}
	if end < k.Line {
		end = k.Line
	}
	repl := append([]string{}, f.lines[:start]...)
	repl = append(repl, line)
	repl = append(repl, f.lines[end:]...)
	f.lines = repl
	return true, f.reparse()
}

func lastLine(n *yaml.Node) int {
	max := n.Line
	for _, c := range n.Content {
		if l := lastLine(c); l > max {
			max = l
		}
	}
	return max
}

func renderScalar(value string, kind int) string {
	if kind == Quoted {
		return quote(value)
	}
	return value
}

// quote renders s as a YAML double-quoted string.
func quote(s string) string {
	n := &yaml.Node{Kind: yaml.ScalarNode, Style: yaml.DoubleQuotedStyle, Value: s}
	b, err := yaml.Marshal(n)
	if err != nil {
		return `"` + s + `"`
	}
	return strings.TrimSuffix(string(b), "\n")
}
