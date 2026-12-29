package importer

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var monthNames = []string{
	"jan januari january", "feb februari february", "mrt maart mar march",
	"apr april", "mei may", "jun juni june", "jul juli july", "aug augustus august",
	"sep sept september", "okt oktober oct october", "nov november", "dec december",
}

var dateToken = `(?:[12]\d{3}(?:-\d\d(?:-\d\d)?)?|(?:` + strings.ReplaceAll(strings.Join(monthNames, " "), " ", "|") + `)\.?\s+[12]\d{3})`

var periodPattern = regexp.MustCompile(`(?i)(?:^|[\s|,;(]+)(` + dateToken + `)(?:(?:\s*(?:[-–—]|\btot\b|\bto\b)\s*|\t+)(` + dateToken + `|heden|present|current|nu))?\)?$`)

func isoDate(s string) string {
	if parts := strings.Fields(s); len(parts) == 2 {
		month := strings.TrimSuffix(strings.ToLower(parts[0]), ".")
		for i, names := range monthNames {
			if strings.Contains(" "+names+" ", " "+month+" ") {
				return fmt.Sprintf("%s-%02d", parts[1], i+1)
			}
		}
		return ""
	}
	for _, layout := range []string{"2006", "2006-01", "2006-01-02"} {
		if _, err := time.Parse(layout, s); err == nil {
			return s
		}
	}
	return ""
}

func period(text string) (title, start, end string) {
	m := periodPattern.FindStringSubmatchIndex(text)
	if m == nil {
		return text, "", ""
	}
	start = isoDate(text[m[2]:m[3]])
	if m[4] >= 0 {
		value := text[m[4]:m[5]]
		switch strings.ToLower(value) {
		case "heden", "present", "current", "nu":
		default:
			end = isoDate(value)
			if end == "" || end < start && !strings.HasPrefix(start, end) {
				return text, "", ""
			}
		}
	}
	if start == "" {
		return text, "", ""
	}
	return strings.TrimSpace(strings.TrimRight(text[:m[0]], " -–—|\t,")), start, end
}
