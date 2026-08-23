package httptransport

import (
	"bytes"
	"encoding/json"
	"github.com/wyw14/cry-085/internal/repository/memory"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBranchHTTPFlow(t *testing.T) {
	store := memory.New()
	store.Seed()
	server := httptest.NewServer(NewHandler(store).Router())
	defer server.Close()
	body, _ := json.Marshal(map[string]any{"actor": "user-reviewer", "repository": "repo-demo", "template": "tpl-github", "name": "feature/http", "source": "main"})
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/branches", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Request-ID") == "" {
		t.Fatal("request id missing")
	}
}
func TestBranchHTTPRejectsUnauthorizedActor(t *testing.T) {
	store := memory.New()
	store.Seed()
	server := httptest.NewServer(NewHandler(store).Router())
	defer server.Close()
	body := bytes.NewBufferString(`{"actor":"outsider","repository":"repo-demo","template":"tpl-github","name":"feature/http2","source":"main"}`)
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/branches", body)
	req.Header.Set("Content-Type", "application/json")
	resp, _ := http.DefaultClient.Do(req)
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatal(resp.StatusCode)
	}
}
