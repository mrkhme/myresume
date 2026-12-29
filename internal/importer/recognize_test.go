package importer

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/mrkhme/myresume/internal/resume"
)

func checkRecognition(t *testing.T, blocks []Block, want string, reviews ...string) {
	t.Helper()
	got, notes := recognize(blocks)
	var expected map[string]any
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, expected) || !reflect.DeepEqual(notes, reviews) {
		t.Fatalf("got %#v; reviews %#v, want %s; reviews %#v", got, notes, want, reviews)
	}
	if err := resume.Validate(got); err != nil {
		t.Fatal(err)
	}
}

func TestSimpleRecognition(t *testing.T) {
	const expected = `{
 "basics":{"name":"Jane Doe","email":"j@example.org","summary":"Research."},
 "work":[{"position":"Analyst","name":"Studio","startDate":"2020-03"},{"position":"Tester","name":"Lab","startDate":"2017","endDate":"2019-11"}],
 "education":[{"institution":"College","studyType":"Bachelor","area":"Science","startDate":"2010-09","endDate":"2015"}],
 "skills":[{"name":"Go"},{"name":"SQL"}],"languages":[{"language":"English","fluency":"Native"},{"language":"Dutch"}]}`
	for _, lines := range []string{
		"Jane Doe\nj@example.org\nProfile\nResearch.\nWork Experience\nAnalyst at Studio\nMarch 2020 - present\nTester | Lab\n2017 - November 2019\nEducation\nBachelor Science - College\nSeptember 2010 - 2015\nSkills\nGo, SQL\nLanguages\nEnglish: Native\nDutch",
		"Jane Doe\nj@example.org\nProfiel\nResearch.\nWerkervaring\nAnalyst\nStudio\nmaart 2020 - heden\nTester bij Lab\n2017 tot nov. 2019\nOpleidingen\nCollege\nBachelor Science\nsep 2010 - 2015\nVaardigheden\nGo\nSQL\nTalen\nEnglish Native\nDutch",
	} {
		var body strings.Builder
		for line := range strings.SplitSeq(lines, "\n") {
			body.WriteString("<w:p><w:r><w:t>" + line + "</w:t></w:r></w:p>")
		}
		blocks, err := readDOCX(createDOCX(t, body.String()))
		if err != nil {
			t.Fatal(err)
		}
		checkRecognition(t, blocks, expected)
	}
}

func TestMixedRecognition(t *testing.T) {
	checkRecognition(t, []Block{{Text: "LOOPBAAN: \nWriter bij Press\nmrt. 2020 – present\nAcademic background\nSchool\nSeptember 2015 – 2019"}},
		`{"work":[{"position":"Writer","name":"Press","startDate":"2020-03"}],"education":[{"institution":"School","startDate":"2015-09","endDate":"2019"}]}`)
	checkRecognition(t, []Block{{Text: "Experience\nAnalyst\tStudio\t2022-03\nDeveloper\tLab\t2018 – 2020\nEducation\nBachelor Science\t2010-09 – 2015\nCollege"}},
		`{"work":[{"position":"Analyst","name":"Studio","startDate":"2022-03"},{"position":"Developer","name":"Lab","startDate":"2018","endDate":"2020"}],"education":[{"institution":"College","studyType":"Bachelor","area":"Science","startDate":"2010-09","endDate":"2015"}]}`)
}

func TestHeaderAndStudyArea(t *testing.T) {
	checkRecognition(t, []Block{
		{Text: "j@example.org", Source: "word/header1.xml:1"},
		{Text: "Jane Doe\nEducation\nCollege\nBachelor - History\n2017 – 2020"},
	}, `{"basics":{"name":"Jane Doe","email":"j@example.org"},"education":[{"institution":"College","studyType":"Bachelor","area":"History","startDate":"2017","endDate":"2020"}]}`)
	checkRecognition(t, []Block{{Text: "Education\nBachelor - History\nCollege"}},
		`{"education":[{"institution":"College","studyType":"Bachelor","area":"History"}]}`)
}

func TestRecognitionUncertain(t *testing.T) {
	checkRecognition(t, []Block{{Text: "Unreadable Document"}}, "{}", "Unreadable Document")
	checkRecognition(t, []Block{{Text: "Experience\nWriter at Press\nEditor at News"}, {Text: "2010 – 2012", Source: "page 2"}},
		`{"work":[{"position":"Writer","name":"Press"},{"position":"Editor","name":"News"}]}`, "page 2: 2010 – 2012")
	checkRecognition(t, []Block{{Text: "Experience\nWriter at Press\n04/05/2020 - 2024\n2020-13\n2022-02-29\n2024 - 2020"}, {Text: "2020", Review: true}},
		`{"work":[{"position":"Writer","name":"Press"}]}`, "04/05/2020 - 2024", "2020-13", "2022-02-29", "2024 - 2020", "2020")
}

func TestRecognitionTable(t *testing.T) {
	const jobs = `[{"position":"Writer","name":"Press","startDate":"2012","endDate":"2018"},{"position":"Editor","name":"News","startDate":"2020"}]`
	checkRecognition(t, []Block{
		{Text: "Experience"},
		{Text: "Writer at Press", Table: 1, Row: 1, Col: 1}, {Text: "2012 – 2018", Table: 1, Row: 1, Col: 2},
		{Text: "2020", Table: 1, Row: 2, Col: 1}, {Text: "Editor at News", Table: 1, Row: 2, Col: 2},
	}, `{"work":`+jobs+"}")
	checkRecognition(t, []Block{
		{Text: "Skills", Table: 1, Row: 1, Col: 1}, {Text: "Werkervaring", Table: 1, Row: 1, Col: 2},
		{Text: "SQL", Table: 1, Row: 2, Col: 1}, {Text: "Writer at Press\n2012 – 2018", Table: 1, Row: 2, Col: 2},
		{Text: "Go", Table: 1, Row: 3, Col: 1}, {Text: "Editor at News\n2020", Table: 1, Row: 3, Col: 2},
	}, `{"skills":[{"name":"SQL"},{"name":"Go"}],"work":`+jobs+"}")
}
