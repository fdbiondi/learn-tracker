package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Statuses in UI order.
var Statuses = []string{"in-progress", "wishlist", "catalog", "done", "dropped"}

// Store is the courses folder (<vault_path>/<courses_dir>).
type Store struct {
	Dir string
}

// List reads every course note directly inside Dir (type: course). Files
// that fail to parse are returned as errors in errs; subfolders such as
// _templates/ are not read.
func (s Store) List() (notes []*Note, errs []error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, []error{err}
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		n, err := ReadNote(filepath.Join(s.Dir, e.Name()))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if n.Front.Get("type") != "course" {
			continue
		}
		notes = append(notes, n)
	}
	return notes, errs
}

// Find returns the course whose slug equals query, or the only one whose
// slug starts with it.
func Find(notes []*Note, query string) (*Note, error) {
	var matches []*Note
	for _, n := range notes {
		if n.Slug() == query {
			return n, nil
		}
		if strings.HasPrefix(n.Slug(), query) {
			matches = append(matches, n)
		}
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("no hay ningún curso %q", query)
	case 1:
		return matches[0], nil
	}
	var slugs []string
	for _, m := range matches {
		slugs = append(slugs, m.Slug())
	}
	return nil, fmt.Errorf("%q es ambiguo: %s", query, strings.Join(slugs, ", "))
}

// Write saves the note atomically (temp file + rename).
func Write(n *Note) error {
	tmp, err := os.CreateTemp(filepath.Dir(n.Path), ".learn-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(n.Bytes()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), n.Path)
}

// Wishlist returns the wishlist notes ordered by priority (empty last, then slug).
func Wishlist(notes []*Note) []*Note {
	var out []*Note
	for _, n := range notes {
		if n.Status() == "wishlist" {
			out = append(out, n)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi, pj := out[i].Priority(), out[j].Priority()
		if (pi == 0) != (pj == 0) {
			return pj == 0
		}
		if pi != pj {
			return pi < pj
		}
		return out[i].Slug() < out[j].Slug()
	})
	return out
}

// SetStatus changes the status of target and keeps "Mis deseos" numbered
// 1..k without gaps. For wishlist, pos is the place (1 = next; 0 = last).
// Dates: started is set on in-progress if empty, finished on done if empty.
// It returns the notes that changed (target included).
func SetStatus(all []*Note, target *Note, status string, pos int, today string) ([]*Note, error) {
	if !validStatus(status) {
		return nil, fmt.Errorf("estado inválido %q", status)
	}
	changed := map[*Note]bool{}
	set := func(n *Note, key, val string) error {
		c, err := n.Front.Set(key, val, Plain)
		if c {
			changed[n] = true
		}
		return err
	}
	if err := set(target, "status", status); err != nil {
		return nil, err
	}
	switch status {
	case "in-progress":
		if target.Front.Get("started") == "" {
			if err := set(target, "started", today); err != nil {
				return nil, err
			}
		}
	case "done":
		if target.Front.Get("finished") == "" {
			if err := set(target, "finished", today); err != nil {
				return nil, err
			}
		}
	}
	// Renumber the wishlist.
	var others []*Note
	for _, n := range Wishlist(all) {
		if n != target {
			others = append(others, n)
		}
	}
	order := others
	if status == "wishlist" {
		if pos <= 0 || pos > len(others)+1 {
			pos = len(others) + 1
		}
		order = append(append(append([]*Note{}, others[:pos-1]...), target), others[pos-1:]...)
	} else if err := set(target, "priority", ""); err != nil {
		return nil, err
	}
	for i, n := range order {
		if err := set(n, "priority", strconv.Itoa(i+1)); err != nil {
			return nil, err
		}
	}
	var out []*Note
	for _, n := range all {
		if changed[n] {
			out = append(out, n)
		}
	}
	if changed[target] && !contains(all, target) {
		out = append(out, target)
	}
	return out, nil
}

func validStatus(s string) bool {
	for _, v := range Statuses {
		if v == s {
			return true
		}
	}
	return false
}

func contains(all []*Note, n *Note) bool {
	for _, x := range all {
		if x == n {
			return true
		}
	}
	return false
}
