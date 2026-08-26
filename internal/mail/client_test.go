package mail

import (
	"encoding/base64"
	"net/mail"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap"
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

func TestLatestUIDsReturnsNewestSortedWindow(t *testing.T) {
	got := latestUIDs([]uint32{9, 2, 12, 5}, 2)
	want := []uint32{9, 12}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("latestUIDs() = %v, want %v", got, want)
	}
}

func TestAliasSummaryFetchItemsOnlyRequestMetadata(t *testing.T) {
	items := aliasSummaryFetchItems()
	if len(items) != 3 {
		t.Fatalf("aliasSummaryFetchItems() returned %d items, want 3", len(items))
	}
	for _, item := range items {
		if item == imap.FetchBody || strings.HasPrefix(string(item), "BODY") || item == imap.FetchRFC822 {
			t.Fatalf("alias summary unexpectedly requests body item %q", item)
		}
	}
}

func TestLatestMessageIndexUsesMessageDate(t *testing.T) {
	messages := []Message{
		{ID: "9", Date: "2026-08-26T10:00:00Z"},
		{ID: "2", Date: "2026-08-26T11:00:00Z"},
	}
	if got := latestMessageIndex(messages); got != 1 {
		t.Fatalf("latestMessageIndex() = %d, want 1", got)
	}
}

func TestPreviewFromFullMessagePrefersPlainBody(t *testing.T) {
	full := &FullMessage{Body: "  code 654321  ", HTMLBody: "<p>different</p>"}
	if got := previewFromFullMessage(full); got != "code 654321" {
		t.Fatalf("previewFromFullMessage() = %q, want plain body", got)
	}
}

func TestIsWithinDaysParsesRFC3339MessageDate(t *testing.T) {
	now := time.Date(2026, 8, 26, 12, 0, 0, 0, time.UTC)
	if !isWithinDays("2026-08-26T11:59:00Z", 1, now) {
		t.Fatal("a message from today should be included")
	}
	if isWithinDays("2026-08-24T11:59:00Z", 1, now) {
		t.Fatal("a message older than one day should be excluded")
	}
}
