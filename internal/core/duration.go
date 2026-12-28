package core

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ParseDuration parses "m:ss", "mm:ss" or "h:mm:ss" into seconds.
func ParseDuration(s string) (int, error) {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, fmt.Errorf("duración inválida %q (usar m:ss o h:mm:ss)", s)
	}
	nums := make([]int, len(parts))
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || p == "" {
			return 0, fmt.Errorf("duración inválida %q", s)
		}
		if i > 0 && (len(p) != 2 || n > 59) {
			return 0, fmt.Errorf("duración inválida %q", s)
		}
		nums[i] = n
	}
	if len(nums) == 2 {
		return nums[0]*60 + nums[1], nil
	}
	return nums[0]*3600 + nums[1]*60 + nums[2], nil
}

// FormatDuration renders seconds as "m:ss" (under one hour) or "h:mm:ss".
func FormatDuration(sec int) string {
	if sec < 0 {
		sec = 0
	}
	h, m, s := sec/3600, (sec%3600)/60, sec%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

// FormatHM renders seconds as "h:mm" rounded to the minute ("3:03", "0:45").
func FormatHM(sec int) string {
	if sec < 0 {
		sec = 0
	}
	min := roundDiv(sec, 60)
	return fmt.Sprintf("%d:%02d", min/60, min%60)
}

// ParsePosition parses a lesson position. "9:15" is elapsed time; "-3:45" is
// time left, converted with the lesson duration (dur < 0 = unknown).
// It returns the elapsed seconds.
func ParsePosition(s string, dur int) (int, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "-") {
		left, err := ParseDuration(s[1:])
		if err != nil {
			return 0, err
		}
		if dur < 0 {
			return 0, fmt.Errorf("la lección no tiene duración: no se puede usar tiempo restante %q", s)
		}
		if left > dur {
			return 0, fmt.Errorf("el restante %s es mayor que la duración %s", s[1:], FormatDuration(dur))
		}
		return dur - left, nil
	}
	pos, err := ParseDuration(s)
	if err != nil {
		return 0, err
	}
	if dur >= 0 && pos > dur {
		return 0, fmt.Errorf("la posición %s es mayor que la duración %s", s, FormatDuration(dur))
	}
	return pos, nil
}

func roundDiv(a, b int) int {
	return int(math.Round(float64(a) / float64(b)))
}
