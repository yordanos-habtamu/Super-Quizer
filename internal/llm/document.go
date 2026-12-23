package llm

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dslipak/pdf"
)

const (
	MaxDocumentBytes  = 10 << 20 // 10 MB max uploaded document size
	MaxExtractedChars = 16000    // Cap prompt context sent to LLM
)

var (
	ErrDocumentTooLarge        = errors.New("document exceeds the 10 MB size limit")
	ErrUnsupportedDocumentType = errors.New("unsupported document format: upload a PDF, DOCX, TXT, MD, or CSV file")
	ErrEmptyDocument           = errors.New("could not extract any readable text from the uploaded document")
)

// ExtractDocumentText extracts plain UTF-8 text from PDF, DOCX, TXT, MD, CSV, or JSON bytes.
func ExtractDocumentText(filename string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", ErrEmptyDocument
	}
	if len(data) > MaxDocumentBytes {
		return "", ErrDocumentTooLarge
	}

	ext := strings.ToLower(strings.TrimSpace(filepath.Ext(filename)))

	var raw string
	var err error

	switch ext {
	case ".txt", ".md", ".markdown", ".csv", ".json":
		raw = extractPlainText(data)
	case ".docx":
		raw, err = extractDOCXText(data)
	case ".pdf":
		raw, err = extractPDFText(data)
	default:
		return "", ErrUnsupportedDocumentType
	}
	if err != nil {
		return "", err
	}

	cleaned := normalizeDocumentText(raw)
	if len(cleaned) < 10 {
		return "", ErrEmptyDocument
	}

	if len([]rune(cleaned)) > MaxExtractedChars {
		runes := []rune(cleaned)
		cleaned = string(runes[:MaxExtractedChars])
	}

	return cleaned, nil
}

func extractPlainText(data []byte) string {
	// Remove UTF-8 BOM and null bytes
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	data = bytes.ReplaceAll(data, []byte{0x00}, nil)
	if !utf8.Valid(data) {
		return strings.ToValidUTF8(string(data), " ")
	}
	return string(data)
}

func extractDOCXText(data []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("invalid DOCX archive: %w", err)
	}

	var docFile *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			docFile = f
			break
		}
	}
	if docFile == nil {
		return "", errors.New("invalid DOCX file: missing word/document.xml")
	}

	rc, err := docFile.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open DOCX content: %w", err)
	}
	defer rc.Close()

	// Guard against zip bombs by capping uncompressed XML read to 20 MB
	limited := io.LimitReader(rc, 20<<20)
	decoder := xml.NewDecoder(limited)

	var sb strings.Builder
	inText := false
	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("failed to parse DOCX XML: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "t":
				inText = true
			case "tab":
				sb.WriteString(" ")
			case "br":
				sb.WriteString("\n")
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				sb.WriteString("\n")
			}
		case xml.CharData:
			if inText {
				sb.Write(t)
			}
		}
	}

	return sb.String(), nil
}

func extractPDFText(data []byte) (string, error) {
	// 1. Prefer Poppler's pdftotext when available (fast, handles complex PDFs, bounded by context timeout)
	if pdftotextPath, err := exec.LookPath("pdftotext"); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		cmd := exec.CommandContext(ctx, pdftotextPath, "-", "-")
		cmd.Stdin = bytes.NewReader(data)
		var out bytes.Buffer
		cmd.Stdout = &out
		if runErr := cmd.Run(); runErr == nil && len(strings.TrimSpace(out.String())) >= 10 {
			return out.String(), nil
		}
	}

	// 2. Pure-Go fallback guarded by a hard timeout so malformed PDFs can never hang a request
	type pdfRes struct {
		text string
		err  error
	}
	ch := make(chan pdfRes, 1)
	go func() {
		t, err := extractPDFPureGo(data)
		ch <- pdfRes{text: t, err: err}
	}()

	select {
	case res := <-ch:
		if res.err == nil && len(strings.TrimSpace(res.text)) >= 10 {
			return res.text, nil
		}
	case <-time.After(5 * time.Second):
		return "", errors.New("PDF parsing timed out; try exporting as TXT/DOCX or a simpler PDF")
	}

	return "", errors.New("could not extract readable text from this PDF (it may be scanned images or encrypted)")
}

func extractPDFPureGo(data []byte) (text string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("pdf parser panic: %v", r)
		}
	}()

	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}

	plainReader, err := reader.GetPlainText()
	if err != nil {
		return "", err
	}

	b, err := io.ReadAll(io.LimitReader(plainReader, 5<<20))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func normalizeDocumentText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return strings.Join(cleaned, "\n")
}
