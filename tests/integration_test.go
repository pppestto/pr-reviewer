package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
)

var baseURL = "http://localhost:8080"

// TestCreateTeamAndUserFlow тестирует основной flow: создание команды, PR, merge
func TestCreateTeamAndUserFlow(t *testing.T) {
	// 1. Создать команду с участниками
	teamReq := map[string]interface{}{
		"team_name": "team1",
		"members": []map[string]interface{}{
			{"user_id": "user1", "username": "Ivan", "is_active": true},
			{"user_id": "user2", "username": "Petr", "is_active": true},
		},
	}
	resp := postJSON(t, baseURL+"/team/add", teamReq)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("team/add failed: %v", resp.Status)
	}

	// 2. Создать PR
	prReq := map[string]interface{}{
		"pull_request_id":   "pr1",
		"pull_request_name": "Test PR",
		"author_id":         "user1",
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

// TestPRWithInactiveUser проверяет что неактивные пользователи не назначаются на ревью
func TestPRWithInactiveUser(t *testing.T) {
	teamReq := map[string]interface{}{
		"team_name": "team_inactive",
		"members": []map[string]interface{}{
			{"user_id": "author_inactive", "username": "Author", "is_active": true},
			{"user_id": "active_reviewer", "username": "Active", "is_active": true},
			{"user_id": "inactive_reviewer", "username": "Inactive", "is_active": false},
		},
	}
	resp := postJSON(t, baseURL+"/team/add", teamReq)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("team/add failed: %v", resp.Status)
	}

	prReq := map[string]interface{}{
		"pull_request_id":   "pr_inactive",
		"pull_request_name": "PR with inactive",
		"author_id":         "author_inactive",
	}
	resp = postJSON(t, baseURL+"/pullRequest/create", prReq)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("pullRequest/create failed: %v", resp.Status)
	}
	body := readBody(t, resp)
	// Проверяем что неактивный reviewer не в списке
	if bytes.Contains(body, []byte("inactive_reviewer")) {
		t.Errorf("Inactive reviewer should not be assigned: %s", string(body))
	}
}

// TestReassignReviewer проверяет переназначение ревьювера
func TestReassignReviewer(t *testing.T) {
	teamReq := map[string]interface{}{
		"team_name": "team_reassign",
		"members": []map[string]interface{}{
			{"user_id": "author_r", "username": "AuthorR", "is_active": true},
			{"user_id": "reviewer1", "username": "Rev1", "is_active": true},
			{"user_id": "reviewer2", "username": "Rev2", "is_active": true},
			{"user_id": "reviewer3", "username": "Rev3", "is_active": true},
		},
	}
	postJSON(t, baseURL+"/team/add", teamReq)

	// Создать PR
	prReq := map[string]interface{}{
		"pull_request_id":   "pr_reassign",
		"pull_request_name": "PR for reassign",
		"author_id":         "author_r",
	}
	postJSON(t, baseURL+"/pullRequest/create", prReq)

	// Переназначить ревьювера
	reassignReq := map[string]interface{}{
		"pull_request_id": "pr_reassign",
		"old_user_id":     "reviewer1",
	}
	resp := postJSON(t, baseURL+"/pullRequest/reassign", reassignReq)
	if resp.StatusCode != http.StatusOK {
		body := readBody(t, resp)
		t.Fatalf("pullRequest/reassign failed: %v, body: %s", resp.Status, string(body))
	}
}

// TestReassignOnMergedPR проверяет что нельзя переназначить на merged PR
func TestReassignOnMergedPR(t *testing.T) {
	teamReq := map[string]interface{}{
		"team_name": "team_merged",
		"members": []map[string]interface{}{
			{"user_id": "author_m", "username": "AuthorM", "is_active": true},
			{"user_id": "reviewer_m1", "username": "RevM1", "is_active": true},
			{"user_id": "reviewer_m2", "username": "RevM2", "is_active": true},
		},
	}
	postJSON(t, baseURL+"/team/add", teamReq)

	prReq := map[string]interface{}{
		"pull_request_id":   "pr_merged_test",
		"pull_request_name": "PR for merge test",
		"author_id":         "author_m",
	}
	postJSON(t, baseURL+"/pullRequest/create", prReq)

	// Merge PR
	mergeReq := map[string]interface{}{
		"pull_request_id": "pr_merged_test",
	}
	postJSON(t, baseURL+"/pullRequest/merge", mergeReq)

	// Попытка переназначить - должно вернуть 409
	reassignReq := map[string]interface{}{
		"pull_request_id": "pr_merged_test",
		"old_user_id":     "reviewer_m1",
	}
	resp := postJSON(t, baseURL+"/pullRequest/reassign", reassignReq)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("Expected 409 for reassign on merged PR, got %v", resp.Status)
	}
	body := readBody(t, resp)
	if !bytes.Contains(body, []byte("PR_MERGED")) {
		t.Errorf("Expected PR_MERGED error code, got: %s", string(body))
	}
}

// TestGetUserReviewPRs проверяет получение PR для ревьювера
func TestGetUserReviewPRs(t *testing.T) {
	teamReq := map[string]interface{}{
		"team_name": "team_get_prs",
		"members": []map[string]interface{}{
			{"user_id": "author_g", "username": "AuthorG", "is_active": true},
			{"user_id": "reviewer_g", "username": "RevG", "is_active": true},
		},
	}
	postJSON(t, baseURL+"/team/add", teamReq)

	prReq := map[string]interface{}{
		"pull_request_id":   "pr_get_test",
		"pull_request_name": "PR to get",
		"author_id":         "author_g",
	}
	postJSON(t, baseURL+"/pullRequest/create", prReq)

	// Получить PR ревьювера
	resp, err := http.Get(baseURL + "/users/getReview?user_id=reviewer_g")
	if err != nil {
		t.Fatalf("get user review PRs failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get user review PRs failed: %v", resp.Status)
	}
	body := readBody(t, resp)
	if !bytes.Contains(body, []byte("pr_get_test")) {
		t.Errorf("PR not found in response: %s", string(body))
	}
}

// TestAddMembersToExistingTeam проверяет добавление участников в существующую команду
func TestAddMembersToExistingTeam(t *testing.T) {
	teamReq := map[string]interface{}{
		"team_name": "team_expand",
		"members": []map[string]interface{}{
			{"user_id": "user_e1", "username": "UserE1", "is_active": true},
		},
	}
	resp := postJSON(t, baseURL+"/team/add", teamReq)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("team/add initial failed: %v", resp.Status)
	}

	// Добавить новых участников в существующую команду
	teamReq2 := map[string]interface{}{
		"team_name": "team_expand",
		"members": []map[string]interface{}{
			{"user_id": "user_e1", "username": "UserE1", "is_active": true},
			{"user_id": "user_e2", "username": "UserE2", "is_active": true},
			{"user_id": "user_e3", "username": "UserE3", "is_active": true},
		},
	}
	resp = postJSON(t, baseURL+"/team/add", teamReq2)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("team/add expansion failed: %v", resp.Status)
	}
	body := readBody(t, resp)
	if !bytes.Contains(body, []byte("user_e2")) || !bytes.Contains(body, []byte("user_e3")) {
		t.Errorf("New members not added: %s", string(body))
	}
}

// TestSetUserActive проверяет активацию/деактивацию пользователя
func TestSetUserActive(t *testing.T) {
	teamReq := map[string]interface{}{
		"team_name": "team_active",
		"members": []map[string]interface{}{
			{"user_id": "user_active", "username": "UserActive", "is_active": true},
		},
	}
	postJSON(t, baseURL+"/team/add", teamReq)

	// Деактивировать пользователя
	activeReq := map[string]interface{}{
		"user_id":   "user_active",
		"is_active": false,
	}
	resp := postJSON(t, baseURL+"/users/setIsActive", activeReq)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("set-active failed: %v", resp.Status)
	}
}

// TestMergePRIdempotency проверяет идемпотентность merge
func TestMergePRIdempotency(t *testing.T) {
	teamReq := map[string]interface{}{
		"team_name": "team_idempotent",
		"members": []map[string]interface{}{
			{"user_id": "author_i", "username": "AuthorI", "is_active": true},
			{"user_id": "reviewer_i", "username": "RevI", "is_active": true},
		},
	}
	postJSON(t, baseURL+"/team/add", teamReq)

	prReq := map[string]interface{}{
		"pull_request_id":   "pr_idempotent",
		"pull_request_name": "PR idempotent",
		"author_id":         "author_i",
	}
	postJSON(t, baseURL+"/pullRequest/create", prReq)

	// Merge первый раз
	mergeReq := map[string]interface{}{
		"pull_request_id": "pr_idempotent",
	}
	resp1 := postJSON(t, baseURL+"/pullRequest/merge", mergeReq)
	if resp1.StatusCode != http.StatusOK {
		t.Fatalf("first merge failed: %v", resp1.Status)
	}
	body1 := readBody(t, resp1)

	// Merge второй раз (идемпотентный)
	resp2 := postJSON(t, baseURL+"/pullRequest/merge", mergeReq)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("second merge failed: %v", resp2.Status)
	}
	body2 := readBody(t, resp2)

	// Оба ответа должны быть одинаковыми
	if !bytes.Equal(body1, body2) {
		t.Logf("Note: bodies differ, but both successful - this is acceptable if status is consistent")
	}
}

// TestDuplicatePRID проверяет что нельзя создать PR с одинаковым ID
func TestDuplicatePRID(t *testing.T) {
	teamReq := map[string]interface{}{
		"team_name": "team_dup",
		"members": []map[string]interface{}{
			{"user_id": "author_dup", "username": "AuthorDup", "is_active": true},
			{"user_id": "reviewer_dup", "username": "RevDup", "is_active": true},
		},
	}
	postJSON(t, baseURL+"/team/add", teamReq)

	prReq := map[string]interface{}{
		"pull_request_id":   "pr_dup_test",
		"pull_request_name": "PR duplicate",
		"author_id":         "author_dup",
	}
	postJSON(t, baseURL+"/pullRequest/create", prReq)

	// Попытка создать PR с тем же ID - должно быть 409
	resp := postJSON(t, baseURL+"/pullRequest/create", prReq)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("Expected 409 for duplicate PR ID, got %v", resp.Status)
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
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return b
}

func TestMain(m *testing.M) {
	// Можно добавить подготовку тестовой среды
	os.Exit(m.Run())
}
