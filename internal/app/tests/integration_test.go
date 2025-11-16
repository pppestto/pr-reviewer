package tests

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"os"
	"testing"
)

var baseURL = "http://localhost:8080"

func TestCreateTeamAndUserFlow(t *testing.T) {
	// 1. Создать команду с участниками
	teamReq := map[string]interface{}{
		"team_name": "team1",
		"members": []map[string]interface{}{
			{"id": "user1", "username": "Ivan", "is_active": true},
			{"id": "user2", "username": "Petr", "is_active": true},
		},
	}
	resp := postJSON(t, baseURL+"/team/add", teamReq)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("team/add failed: %v", resp.Status)
	}

	// 2. Создать PR
	prReq := map[string]interface{}{
		"pr_id":     "pr1",
		"pr_name":   "Test PR",
		"author_id": "user1",
	}
	resp = postJSON(t, baseURL+"/pullRequest/create", prReq)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("pullRequest/create failed: %v", resp.Status)
	}
	body := readBody(t, resp)
	if !bytes.Contains(body, []byte("pr")) {
		t.Errorf("PR response missing: %s", string(body))
	}

	// 3. Merge PR
	mergeReq := map[string]interface{}{
		"pull_request_id": "pr1",
	}
	resp = postJSON(t, baseURL+"/pullRequest/merge", mergeReq)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("pullRequest/merge failed: %v", resp.Status)
	}
	body = readBody(t, resp)
	if !bytes.Contains(body, []byte("MERGED")) {
		t.Errorf("PR not merged: %s", string(body))
	}
}

func postJSON(t *testing.T, url string, payload interface{}) *http.Response {
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("json marshal: %v", err)
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("http post: %v", err)
	}
	return resp
}

func readBody(t *testing.T, resp *http.Response) []byte {
	defer resp.Body.Close()
	b, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return b
}

func TestMain(m *testing.M) {
	// Можно добавить подготовку тестовой среды
	os.Exit(m.Run())
}
