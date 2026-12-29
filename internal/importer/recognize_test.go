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
