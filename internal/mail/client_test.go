package mail

import (
	"encoding/base64"
	"net/mail"
	"strings"
	"testing"
)

func parseTestMessage(t *testing.T, raw string) *mail.Message {
	t.Helper()
	msg, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("mail.ReadMessage() error = %v", err)
	}
	return msg
}

func TestReadHTMLBodyKeepsMarkupWhilePlainPreviewRemovesStyles(t *testing.T) {
	raw := "Content-Type: text/html; charset=utf-8\r\n\r\n" +
		"<style>.secret { display:none }</style><p>Hello <strong>world</strong></p>"

	html, err := readHTMLBody(parseTestMessage(t, raw))
	if err != nil {
		t.Fatalf("readHTMLBody() error = %v", err)
	}
	if !strings.Contains(html, "<strong>world</strong>") || !strings.Contains(html, "<style>") {
		t.Fatalf("readHTMLBody() = %q, expected original HTML markup", html)
	}

	plain, err := readBody(parseTestMessage(t, raw))
	if err != nil {
		t.Fatalf("readBody() error = %v", err)
	}
	if plain != "Hello world" {
		t.Fatalf("readBody() = %q, want %q", plain, "Hello world")
	}
}

func TestReadHTMLBodySelectsHTMLFromMultipartAlternative(t *testing.T) {
	raw := "Content-Type: multipart/alternative; boundary=mail-boundary\r\n\r\n" +
		"--mail-boundary\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n\r\n" +
		"Plain version\r\n" +
		"--mail-boundary\r\n" +
		"Content-Type: text/html; charset=utf-8\r\n\r\n" +
		"<p>HTML version</p>\r\n" +
		"--mail-boundary--\r\n"

	html, err := readHTMLBody(parseTestMessage(t, raw))
	if err != nil {
		t.Fatalf("readHTMLBody() error = %v", err)
	}
	if html != "<p>HTML version</p>" {
		t.Fatalf("readHTMLBody() = %q, want HTML alternative", html)
	}

	plain, err := readBody(parseTestMessage(t, raw))
	if err != nil {
		t.Fatalf("readBody() error = %v", err)
	}
	if plain != "Plain version" {
		t.Fatalf("readBody() = %q, want existing plain-text selection", plain)
	}
}

func TestReadTextPartRawDecodesBase64ForHTMLDisplay(t *testing.T) {
	want := "<p>Encoded HTML</p>"
	raw := base64.StdEncoding.EncodeToString([]byte(want))
	got, err := readTextPartRaw("text/html; charset=utf-8", "base64", strings.NewReader(raw))
	if err != nil {
		t.Fatalf("readTextPartRaw() error = %v", err)
	}
	if got != want {
		t.Fatalf("readTextPartRaw() = %q, want decoded HTML", got)
	}
}
