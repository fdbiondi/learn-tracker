package core

import (
	"fmt"
	"strings"
)

// MarkOptions describes a "learn mark" call (D3).
type MarkOptions struct {
	Lesson int
	To     bool   // mark every previous lesson as watched ("hasta acá")
	At     string // position "9:15" (elapsed) or "-3:45" (left): lesson stays [/]
	Undo   bool   // back to [ ]
	Date   string // today, YYYY-MM-DD
}

// Mark applies opts to the note and returns the session items to log
// (e.g. "L1–L3 ✅", "L4 → 4:08"). Lessons already watched keep their date.
func (n *Note) Mark(o MarkOptions) ([]string, error) {
	target, err := n.Lesson(o.Lesson)
	if err != nil {
		return nil, err
	}
	if o.Undo {
		if o.To || o.At != "" {
			return nil, fmt.Errorf("--undo no se combina con --to ni --at")
		}
		target.State, target.Date, target.Pos, target.dirty = Pending, "", -1, true
		return nil, nil
	}
	pos := -1
	if o.At != "" {
		if pos, err = ParsePosition(o.At, target.Dur); err != nil {
			return nil, err
		}
	}
	var items []string
	if o.To {
		var nums []int
		for _, l := range n.Lessons() {
			if l == target {
				break
			}
			if l.State != Watched {
				l.State, l.Date, l.Pos, l.dirty = Watched, o.Date, -1, true
				nums = append(nums, l.Num)
			}
		}
		if pos >= 0 {
			if len(nums) > 0 {
				items = append(items, ranges(nums)+" ✅")
			}
		} else if target.State != Watched {
			nums = append(nums, target.Num)
			items = append(items, ranges(nums)+" ✅")
		} else if len(nums) > 0 {
			items = append(items, ranges(nums)+" ✅")
		}
	}
	switch {
	case pos >= 0:
		target.State, target.Date, target.Pos, target.dirty = Started, "", pos, true
		items = append(items, fmt.Sprintf("L%d → %s", target.Num, FormatDuration(pos)))
	case target.State != Watched:
		if !o.To {
			items = append(items, fmt.Sprintf("L%d ✅", target.Num))
		}
		target.State, target.Date, target.Pos, target.dirty = Watched, o.Date, -1, true
	}
	return items, nil
}

// ranges renders lesson numbers as "L1–L3 · L5".
func ranges(nums []int) string {
	var parts []string
	for i := 0; i < len(nums); {
		j := i
		for j+1 < len(nums) && nums[j+1] == nums[j]+1 {
			j++
		}
		if j > i {
			parts = append(parts, fmt.Sprintf("L%d–L%d", nums[i], nums[j]))
		} else {
			parts = append(parts, fmt.Sprintf("L%d", nums[i]))
		}
		i = j + 1
	}
	return strings.Join(parts, " · ")
}
