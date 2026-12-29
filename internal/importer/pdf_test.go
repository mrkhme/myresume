package importer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Write real PDF objects so page order, font encoding and images pass through PDFium.
func fixturePDF(t *testing.T, encrypted bool, contents ...string) string {
	t.Helper()
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	var offsets []int
	object := func(body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}
	object("<< /Type /Catalog /Pages 2 0 R >>")
	var kids string
	for i := range contents {
		kids += fmt.Sprintf("%d 0 R ", 4+2*i)
	}
	object(fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(contents), kids))
	object("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	for i, content := range contents {
		object(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Resources << /Font << /F 3 0 R >> >> /Contents %d 0 R >>", 5+2*i))
		object(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))
	}
	var extra string
	if encrypted {
		object("<< /Filter /Standard /V 1 /R 2 /P -4 /O (00000000000000000000000000000000) /U (00000000000000000000000000000000) >>")
		extra = fmt.Sprintf("/Encrypt %d 0 R /ID [<1234> <1234>]", len(offsets))
	}
	pos := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R %s >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, extra, pos)
	path := filepath.Join(t.TempDir(), "cv.pdf")
	if err := os.WriteFile(path, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

const pdfWork = "BT /F 12 Tf 40 740 Td (Experience) Tj 0 -30 Td (Engineer at Caf\351) Tj 0 -60 Td (Consultant at Beta) Tj ET"

func TestPDFEmail(t *testing.T) {
	path := fixturePDF(t, false, "BT /F 20 Tf 20 700 Td (first@example.net) Tj ET")
	blocks, err := readPDF(t.Context(), path, false)
	if err != nil || len(blocks) != 1 || blocks[0].Text != "first@example.net" {
		t.Fatal(blocks, err)
	}
}

func TestPDFRoles(t *testing.T) {
	path := fixturePDF(t, false,
		pdfWork+" BT /F 11 Tf 420 650 Td (2018 - 2020) Tj 0 60 Td (2021 - present) Tj ET",
		"",
		"BT /F 12 Tf 40 740 Td (Education) Tj 0 -30 Td (Master) Tj 0 -15 Td (University One) Tj 0 -45 Td (Bachelor) Tj 0 -15 Td (University Two) Tj ET BT /F 11 Tf 420 710 Td (2016 - 2018) Tj 0 -60 Td (2012 - 2016) Tj ET")
	blocks, err := readPDF(t.Context(), path, false)
	if err != nil {
		t.Fatal(err)
	}
	cv, _ := recognize(blocks)
	for key, periods := range map[string][][2]string{"work": {{"2021", ""}, {"2018", "2020"}}, "education": {{"2016", "2018"}, {"2012", "2016"}}} {
		items, _ := cv[key].([]any)
		if len(items) != 2 {
			t.Fatalf("%v: %#v %#v", key, blocks, cv)
		}
		for i, want := range periods {
			item := items[i].(map[string]any)
			end, _ := item["endDate"].(string)
			if item["startDate"] != want[0] || end != want[1] {
				t.Fatalf("%v", cv)
			}
		}
	}
	if !strings.Contains(blocks[1].Text, "Café") {
		t.Fatalf("accent missing: %v", blocks)
	}
}

func TestPDFAmbiguous(t *testing.T) {
	path := fixturePDF(t, false, pdfWork+" BT /F 11 Tf 420 680 Td (2020 - 2021) Tj ET")
	blocks, err := readPDF(t.Context(), path, false)
	if err != nil {
		t.Fatal(err)
	}
	cv, notes := recognize(blocks)
	if len(notes) != 1 || !strings.Contains(notes[0], "page 1: 2020 - 2021") || strings.Contains(fmt.Sprint(cv), "2020") {
		t.Fatalf("%v %v", cv, notes)
	}
}

const pdfScan = "q 50 0 0 50 10 10 cm BI /W 1 /H 1 /BPC 8 /CS /G ID \x00 EI Q"

func TestPDFReject(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{fixturePDF(t, false, pdfWork, pdfScan, pdfWork), "page 2 requires OCR"},
		{fixturePDF(t, true, pdfWork), "encrypted"},
		{fixturePDF(t, false, make([]string, 51)...), "limit"},
	} {
		target := filepath.Join(t.TempDir(), "new.yaml")
		_, err := Import(t.Context(), tc.path, target, Options{})
		if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "Engineer") {
			t.Fatalf("%s: %v", tc.want, err)
		}
		if _, err = os.Stat(target); !os.IsNotExist(err) {
			t.Fatal("partial output")
		}
	}
	path := fixturePDF(t, false, pdfWork)
	for _, size := range []int64{50, 21 << 20} {
		if err := os.Truncate(path, size); err != nil {
			t.Fatal(err)
		}
		if _, err := readPDF(t.Context(), path, false); err == nil {
			t.Fatal("accepted invalid file")
		}
	}
}
