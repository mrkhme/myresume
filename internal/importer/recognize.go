package importer

import (
	"net/mail"
	"net/url"
	"regexp"
	"strings"
)

func section(text string) string {
	// Letter spacing in PDF headings can introduce extra spaces within words.
	switch strings.TrimRight(strings.ToLower(strings.Join(strings.Fields(text), "")), ".:-–—") {
	case "contact", "personalia", "personaldetails", "personalinformation", "persoonlijkegegevens", "curriculumvitae", "cv", "résumé", "resume":
		return "contact"
	case "profiel", "profile", "overmij", "aboutme", "summary", "samenvatting", "professionalsummary":
		return "profile"
	case "werk", "ervaring", "werkervaring", "professioneleervaring", "loopbaan", "employment", "experience", "professionalexperience", "workexperience", "workhistory", "employmenthistory", "career":
		return "work"
	case "opleiding", "opleidingen", "onderwijs", "studies", "education", "academicbackground", "educationandtraining":
		return "education"
	case "skills", "technicalskills", "vaardigheden", "technischevaardigheden", "competenties", "expertise":
		return "skills"
	case "talen", "talenkennis", "taalkennis", "languages", "languageskills":
		return "languages"
	}
	return ""
}

var (
	namePattern   = regexp.MustCompile(`^\p{Lu}[\pL.'’\-]+(?: (?:\p{Lu}[\pL.'’\-]*|van|de|den|der|het|ten|ter|von)){1,6}$`)
	numberPattern = regexp.MustCompile(`^\+?[\d(][\d ().-]{5,}[\d]$`)
	separator     = regexp.MustCompile(`(?i)\s*(?:\t|\||·|:|\s+(?:[-–—]|at|bij|\x40)\s+)\s*`)
	degreePattern = regexp.MustCompile(`(?i)^(bachelor|master|certificate|certificaat|hbo|mbo|vwo|havo|bsc|msc|ba|ma|phd)\b`)
	unclearDate   = regexp.MustCompile(`(?:^|\b)[12]\d{3}\b`)
)

func contact(text string) string {
	if addr, err := mail.ParseAddress(text); err == nil && addr.Address == text {
		return "email"
	}
	if numberPattern.MatchString(text) && !unclearDate.MatchString(text) {
		return "phone"
	}
	if u, err := url.Parse(text); err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https") {
		return "url"
	}
	return ""
}

type recognition struct {
	cv      map[string]any
	basics  map[string]any
	reviews []string
}

func (r *recognition) review(b Block) {
	text := b.Text
	if b.Source != "" {
		text = b.Source + ": " + text
	}
	r.reviews = append(r.reviews, text)
}

func (r *recognition) item(key, field, value string) map[string]any {
	obj := map[string]any{field: strings.TrimSpace(value)}
	items, _ := r.cv[key].([]any)
	r.cv[key] = append(items, obj)
	return obj
}

func recognize(blocks []Block) (map[string]any, []string) {
	r := recognition{cv: map[string]any{}, basics: map[string]any{}}
	var lines []Block
	for _, b := range blocks {
		for line := range strings.SplitSeq(b.Text, "\n") {
			b.Text = strings.TrimSpace(line)
			if b.Text != "" {
				lines = append(lines, b)
			}
		}
	}
	r.read(lines, "contact")
	if len(r.basics) > 0 {
		r.cv["basics"] = r.basics
	}
	return r.cv, r.reviews
}

func (r *recognition) read(lines []Block, key string) {
	for len(lines) > 0 {
		b := lines[0]
		if b.Review {
			r.review(b)
			lines = lines[1:]
			continue
		}
		n := 1
		if b.Table != 0 {
			for n < len(lines) && lines[n].Table == b.Table {
				n++
			}
			key = r.table(lines[:n], key)
			lines = lines[n:]
			continue
		}
		if h := section(b.Text); h != "" {
			key = h
			lines = lines[1:]
			continue
		}
		if strings.HasPrefix(strings.ToLower(b.Style), "heading") || strings.EqualFold(b.Style, "section") {
			key = "unknown"
		}
		for n < len(lines) && lines[n].Table == 0 && !lines[n].Review && section(lines[n].Text) == "" && !strings.HasPrefix(strings.ToLower(lines[n].Style), "heading") && !strings.EqualFold(lines[n].Style, "section") {
			n++
		}
		r.group(lines[:n], key)
		lines = lines[n:]
	}
}

func (r *recognition) table(lines []Block, key string) string {
	headings := map[int]bool{}
	columns := map[int][]Block{}
	var order []int
	for i, b := range lines {
		lines[i].Table = 0
		if !b.Review && section(b.Text) != "" {
			headings[b.Col] = true
		}
		if columns[b.Col] == nil {
			order = append(order, b.Col)
		}
		columns[b.Col] = append(columns[b.Col], lines[i])
	}
	if len(headings) > 1 {
		for _, col := range order {
			r.read(columns[col], key)
		}
		return key
	}
	for len(lines) > 0 {
		n := 1
		for n < len(lines) && lines[n].Row == lines[0].Row {
			n++
		}
		for _, b := range lines[:n] {
			if !b.Review && section(b.Text) != "" {
				key = section(b.Text)
			}
		}
		r.read(lines[:n], key)
		lines = lines[n:]
	}
	return key
}

func (r *recognition) group(lines []Block, key string) {
	if key == "work" || key == "education" {
		r.history(lines, key)
		return
	}
	var skill map[string]any
	for i, b := range lines {
		text := strings.TrimSpace(strings.TrimPrefix(b.Text, "•"))
		if text == "" {
			continue
		}
		parts := separator.Split(text, 2)
		switch key {
		case "contact":
			field := contact(text)
			if len(parts) == 2 && field == "" {
				switch strings.ToLower(parts[0]) {
				case "naam", "name":
					field = "name"
				case "email", "e-mail", "phone", "telefoon", "tel", "url", "website":
					field = contact(parts[1])
				}
				if field != "" {
					text = parts[1]
				}
			}
			if field == "" {
				switch {
				case strings.EqualFold(b.Style, "name") || namePattern.MatchString(text) && (r.basics["email"] != nil || i == 0 && (len(r.basics) > 0 || hasContact(lines[1:]))):
					field = "name"
				case strings.EqualFold(b.Style, "label"):
					field = "label"
				}
			}
			if field != "" && r.basics[field] == nil {
				r.basics[field] = text
			} else {
				r.review(b)
			}
		case "profile":
			addSummary(r.basics, text)
		case "skills":
			if skill != nil && (strings.EqualFold(b.Style, "item") || strings.Contains(text, "\t")) {
				for keyword := range strings.SplitSeq(text, "\t") {
					addText(skill, "keywords", keyword)
				}
			} else if len(parts) == 2 {
				skill = r.item(key, "name", parts[0])
				for _, word := range list(parts[1]) {
					addText(skill, "keywords", word)
				}
			} else {
				for _, name := range list(text) {
					skill = r.item(key, "name", name)
				}
			}
		case "languages":
			if len(parts) == 1 {
				parts = strings.SplitN(text, " ", 2)
			}
			lang := r.item(key, "language", parts[0])
			if len(parts) > 1 {
				lang["fluency"] = parts[1]
			}
		default:
			r.review(b)
		}
	}
}

func list(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ';' })
}

func hasContact(lines []Block) bool {
	for _, b := range lines {
		if contact(b.Text) != "" {
			return true
		}
	}
	return false
}

func addText(item map[string]any, key, text string) {
	values, _ := item[key].([]any)
	item[key] = append(values, strings.TrimSpace(text))
}

func addSummary(item map[string]any, text string) {
	if previous, ok := item["summary"].(string); ok {
		text = previous + "\n" + text
	}
	item["summary"] = text
}

func (r *recognition) history(lines []Block, key string) {
	var entry map[string]any
	var pending *Block
	var ambiguous bool
	for _, b := range lines {
		title, start, end := period(b.Text)
		if title == "" {
			switch {
			case entry == nil && pending == nil:
				pending = &b
			case entry != nil && entry["startDate"] == nil && !ambiguous:
				dates(entry, start, end)
			default:
				r.review(b)
			}
			continue
		}
		if unclearDate.MatchString(title) || strings.EqualFold(b.Style, "date") {
			r.review(b)
			continue
		}
		if strings.EqualFold(b.Style, "item") || strings.HasPrefix(title, "•") || strings.HasPrefix(title, "- ") {
			if entry == nil || start != "" {
				r.review(b)
			} else {
				addText(entry, "highlights", strings.TrimLeft(title, "•- "))
			}
			continue
		}
		parts := separator.Split(title, 2)
		degree := degreePattern.FindString(title)
		if key == "education" && entry != nil && entry["studyType"] == nil && (degree != "" || len(parts) == 2) && start == "" && b.Style != "Role" {
			study(entry, title)
			continue
		}
		newRecord := entry == nil || start != "" || len(parts) == 2 || strings.EqualFold(b.Style, "role")
		if !newRecord && len(title) > 0 && entry["startDate"] != nil && !strings.HasSuffix(title, ".") && !strings.EqualFold(b.Style, "normal") && len(lines) > 1 {
			newRecord = entry["name"] != nil || key == "education" && entry["institution"] != nil
		}
		if newRecord {
			ambiguous = entry != nil && entry["startDate"] == nil
			if key == "work" {
				entry = r.item(key, "position", parts[0])
				if len(parts) == 2 {
					entry["name"] = parts[1]
				}
			} else if degree != "" {
				entry = r.item(key, "studyType", degree)
				study(entry, parts[0])
				if len(parts) == 2 {
					if parts[0] == degree {
						entry["area"] = parts[1]
					} else {
						entry["institution"] = parts[1]
					}
				}
			} else {
				entry = r.item(key, "institution", parts[0])
				if len(parts) == 2 {
					study(entry, parts[1])
				}
			}
			if pending != nil {
				if start != "" {
					r.review(*pending)
				} else {
					_, start, end = period(pending.Text)
				}
				pending = nil
			}
			if start != "" {
				dates(entry, start, end)
			}
		} else if key == "work" && entry["name"] == nil && !strings.HasSuffix(title, ".") {
			entry["name"] = title
		} else if key == "education" && entry["institution"] == nil {
			entry["institution"] = title
		} else if strings.HasSuffix(title, ".") || b.Style == "Normal" {
			addSummary(entry, title)
		} else {
			r.review(b)
		}
	}
	if pending != nil {
		r.review(*pending)
	}
}

func study(item map[string]any, title string) {
	degree := degreePattern.FindString(title)
	if degree != "" {
		item["studyType"] = degree
		title = strings.TrimLeft(title[len(degree):], " \t-–—:|·")
	}
	if title != "" {
		item["area"] = title
	}
}

func dates(item map[string]any, start, end string) {
	item["startDate"] = start
	if end != "" {
		item["endDate"] = end
	}
}
