package editor

import (
	"crypto/rand"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Tag candidate lines on a copy so the YAML parser can distinguish comments
// from identical text inside multiline scalars.
func reviewLines(text string) []int {
	const prefix = "# REVIEW: "
	if !strings.Contains(text, prefix) {
		return nil
	}
	marker := "#" + rand.Text()
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		body := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(body, prefix) {
			lines[i] = line[:len(line)-len(body)] + marker + strconv.Itoa(i+1) + " " + body
		}
	}
	var doc yaml.Node
	if yaml.Load([]byte(strings.Join(lines, "\n")), &doc) != nil {
		return nil
	}
	var result []int
	var walk func(*yaml.Node)
	walk = func(n *yaml.Node) {
		for _, comment := range []string{n.HeadComment, n.LineComment, n.FootComment} {
			for line := range strings.SplitSeq(comment, "\n") {
				if rest, ok := strings.CutPrefix(line, marker); ok {
					id, _, _ := strings.Cut(rest, " ")
					if number, err := strconv.Atoi(id); err == nil {
						result = append(result, number)
					}
				}
			}
		}
		for _, child := range n.Content {
			walk(child)
		}
	}
	walk(&doc)
	slices.Sort(result)
	return slices.Compact(result)
}
