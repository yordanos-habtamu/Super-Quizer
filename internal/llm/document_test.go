package llm

import (
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"
)

func buildTestDOCX(t *testing.T, paragraphs []string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatalf("failed to create zip entry: %v", err)
	}
	var xmlBody strings.Builder
	xmlBody.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	xmlBody.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	for _, p := range paragraphs {
		xmlBody.WriteString(`<w:p><w:r><w:t>` + p + `</w:t></w:r></w:p>`)
	}
	xmlBody.WriteString(`</w:body></w:document>`)
	if _, err := w.Write([]byte(xmlBody.String())); err != nil {
		t.Fatalf("failed to write xml: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("failed to close zip: %v", err)
	}
	return buf.Bytes()
}

func TestExtractDocumentText_PlainAndMarkdown(t *testing.T) {
	content := []byte("# Solar System Notes\n\nMercury is the closest planet to the Sun.\nJupiter is the largest planet.")
	got, err := ExtractDocumentText("notes.md", content)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(got, "Mercury is the closest planet") || !strings.Contains(got, "Jupiter") {
		t.Fatalf("unexpected extracted text: %q", got)
	}
}

func TestExtractDocumentText_DOCX(t *testing.T) {
	docx := buildTestDOCX(t, []string{
		"Ancient Rome Study Guide",
		"Julius Caesar crossed the Rubicon in 49 BC.",
		"The Colosseum was completed in 80 AD.",
	})
	got, err := ExtractDocumentText("rome.docx", docx)
	if err != nil {
		t.Fatalf("expected no error extracting DOCX, got %v", err)
	}
	if !strings.Contains(got, "Julius Caesar crossed the Rubicon") || !strings.Contains(got, "Colosseum") {
		t.Fatalf("unexpected DOCX text: %q", got)
	}
}

func TestExtractDocumentText_Errors(t *testing.T) {
	if _, err := ExtractDocumentText("malware.exe", []byte("some content here")); !errors.Is(err, ErrUnsupportedDocumentType) {
		t.Fatalf("expected ErrUnsupportedDocumentType, got %v", err)
	}
	if _, err := ExtractDocumentText("empty.txt", []byte("   ")); !errors.Is(err, ErrEmptyDocument) {
		t.Fatalf("expected ErrEmptyDocument, got %v", err)
	}
}
