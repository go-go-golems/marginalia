package project

import (
	"regexp"
	"slices"
	"strings"
)

// front is the block between two --- lines at the top of a document. It is read line
// by line and not as YAML, because people write titles such as "Lab 1: Boot" there,
// which YAML refuses.
type front struct {
	values  map[string]string
	lists   map[string][]string            // lists of words
	records map[string][]map[string]string // lists of small records
}

var (
	frontKey  = regexp.MustCompile(`^(\w+):\s*(.*)$`)
	frontItem = regexp.MustCompile(`^\s+(-\s+)?(?:(\w+):\s+)?(.*)$`)
)

// unquote takes away the quotes of YAML. In single ones, a quote is written twice.
func unquote(s string) string {
	s = strings.TrimSpace(s)
	if in, ok := strings.CutPrefix(s, "'"); ok && len(in) > 0 && strings.HasSuffix(in, "'") {
		return strings.ReplaceAll(in[:len(in)-1], "''", "'")
	}
	if in, ok := strings.CutPrefix(s, `"`); ok && len(in) > 0 && strings.HasSuffix(in, `"`) {
		return strings.ReplaceAll(in[:len(in)-1], `\"`, `"`)
	}
	return strings.Trim(s, `'"`)
}

func readFront(text string) front {
	f := front{map[string]string{}, map[string][]string{}, map[string][]map[string]string{}}
	lines := strings.Split(text, "\n")
	if lines[0] != "---" {
		return f
	}
	end := slices.Index(lines[1:], "---")
	if end < 0 {
		return f
	}
	list := ""
	for _, s := range lines[1 : end+1] {
		if m := frontKey.FindStringSubmatch(s); m != nil {
			list = ""
			if m[2] == "" || m[2] == "[]" {
				list = m[1]
				continue
			}
			f.values[m[1]] = unquote(m[2])
			if in, ok := strings.CutPrefix(m[2], "["); ok && strings.HasSuffix(in, "]") { // Topics: [a, b]
				for _, x := range strings.Split(strings.TrimSuffix(in, "]"), ",") {
					f.lists[m[1]] = append(f.lists[m[1]], unquote(x))
				}
			}
			continue
		}
		m := frontItem.FindStringSubmatch(s)
		if list == "" || m == nil || strings.HasPrefix(m[3], "//") {
			continue
		}
		if m[2] == "" {
			if m[1] != "" && m[3] != "" {
				f.lists[list] = append(f.lists[list], unquote(m[3]))
			}
			continue
		}
		if m[1] != "" || f.records[list] == nil {
			f.records[list] = append(f.records[list], map[string]string{})
		}
		f.records[list][len(f.records[list])-1][m[2]] = unquote(m[3])
	}
	return f
}

var h1 = regexp.MustCompile(`(?m)^# (.+)$`)

func heading(text string) string {
	if m := h1.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

// body is a document without the block at its top.
func body(text string) string {
	if !strings.HasPrefix(text, "---\n") {
		return text
	}
	if _, rest, ok := strings.Cut(text, "\n---"); ok {
		return rest
	}
	return text
}

var (
	gap   = regexp.MustCompile(`\n\s*\n`)
	prose = regexp.MustCompile("^\\s*[A-Za-z*`]")
)

func firstParagraph(text string) string {
	for _, x := range gap.Split(body(text), -1) {
		if prose.MatchString(x) {
			return strings.Join(strings.Fields(x), " ")
		}
	}
	return ""
}

func first(all ...string) string {
	for _, s := range all {
		if s != "" {
			return s
		}
	}
	return ""
}
