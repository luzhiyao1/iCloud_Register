package mail

import (
	"encoding/json"
	"testing"
)

func TestListFolderPayloadUsesSmallDefaultWindow(t *testing.T) {
	var payload struct {
		MaxResults     int `json:"maxResults"`
		SessionHeaders struct {
			Folder string `json:"folder"`
		} `json:"sessionHeaders"`
	}
	if err := json.Unmarshal([]byte(listFolderPayload("Junk", 0)), &payload); err != nil {
		t.Fatalf("listFolderPayload() returned invalid JSON: %v", err)
	}
	if payload.MaxResults != 10 {
		t.Fatalf("default maxResults = %d, want 10", payload.MaxResults)
	}
	if payload.SessionHeaders.Folder != "Junk" {
		t.Fatalf("folder = %q, want Junk", payload.SessionHeaders.Folder)
	}
}

func TestListFolderPayloadPreservesRequestedWindow(t *testing.T) {
	var payload struct {
		MaxResults int `json:"maxResults"`
	}
	if err := json.Unmarshal([]byte(listFolderPayload("INBOX", 3)), &payload); err != nil {
		t.Fatalf("listFolderPayload() returned invalid JSON: %v", err)
	}
	if payload.MaxResults != 3 {
		t.Fatalf("maxResults = %d, want 3", payload.MaxResults)
	}
}
