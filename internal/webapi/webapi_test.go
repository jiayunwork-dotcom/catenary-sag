package webapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// testServer builds a Server backed by in-memory file systems.
func testServer(t *testing.T) *Server {
	t.Helper()
	web := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html>catenary</html>")},
		"app.js":     &fstest.MapFile{Data: []byte("console.log(1)")},
		"style.css":  &fstest.MapFile{Data: []byte("body{}")},
	}
	ex := fstest.MapFS{
		"level-span.json": &fstest.MapFile{Data: []byte(
			`{"name":"level-span","span":300,"tension":50000,"weight":50,"height_diff":0}`)},
	}
	return NewServer(web, ex)
}

// postJSON sends a JSON POST to the given path.
func postJSON(t *testing.T, s *Server, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

// TestSagEndpointValid checks POST /api/sag returns the level-span sag.
func TestSagEndpointValid(t *testing.T) {
	s := testServer(t)
	rec := postJSON(t, s, "/api/sag",
		`{"span":300,"tension":50000,"weight":50,"height_diff":0}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Ok     bool `json:"ok"`
		Result struct {
			Sag float64 `json:"sag"`
			Len float64 `json:"cable_length"`
			Low float64 `json:"low_point_x"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.Ok {
		t.Errorf("ok = false, want true")
	}
	if diff := resp.Result.Sag - 11.271109576670435; diff > 1e-6 || diff < -1e-6 {
		t.Errorf("sag = %v, want about 11.2711", resp.Result.Sag)
	}
	if diff := resp.Result.Low - 150; diff > 1e-9 || diff < -1e-9 {
		t.Errorf("low_point_x = %v, want 150", resp.Result.Low)
	}
}

// TestSagEndpointInvalidBody checks invalid input returns an error JSON
// with status 400 instead of a silent value.
func TestSagEndpointInvalidBody(t *testing.T) {
	s := testServer(t)
	cases := []string{
		`{"span":0,"tension":50000,"weight":50}`,
		`{"span":300,"tension":0,"weight":50}`,
		`{"span":300,"tension":50000,"weight":0}`,
		`{"span":-100,"tension":50000,"weight":50}`,
	}
	for i, body := range cases {
		rec := postJSON(t, s, "/api/sag", body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("case %d: status = %d, want 400", i, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `"error"`) {
			t.Errorf("case %d: body %q missing error field", i, rec.Body.String())
		}
	}
}

// TestSagEndpointMalformedJSON checks a non-JSON body is rejected.
func TestSagEndpointMalformedJSON(t *testing.T) {
	s := testServer(t)
	rec := postJSON(t, s, "/api/sag", `not json {`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "invalid JSON body") {
		t.Errorf("body %q missing JSON parse message", rec.Body.String())
	}
}

// TestProfileEndpointPoints checks the profile points match the catenary
// and the endpoints sit on the supports.
func TestProfileEndpointPoints(t *testing.T) {
	s := testServer(t)
	rec := postJSON(t, s, "/api/profile",
		`{"span":300,"tension":50000,"weight":50,"height_diff":10,"points":11}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Ok      bool `json:"ok"`
		Profile struct {
			Points []struct {
				X float64 `json:"x"`
				Y float64 `json:"y"`
			} `json:"points"`
			Sag float64 `json:"sag"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp.Profile.Points) != 11 {
		t.Fatalf("points = %d, want 11", len(resp.Profile.Points))
	}
	first, last := resp.Profile.Points[0], resp.Profile.Points[10]
	if abs(first.X) > 1e-12 || abs(first.Y) > 1e-6 {
		t.Errorf("first point = %+v, want (0,0) within tolerance", first)
	}
	if abs(last.X-300) > 1e-12 || abs(last.Y-10) > 1e-6 {
		t.Errorf("last point = %+v, want (300,10) within tolerance", last)
	}
}

// abs returns the absolute value of a float64.
func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// TestTensionEndpointRecovers checks the tension endpoint recovers the
// tension that produced a known cable length.
func TestTensionEndpointRecovers(t *testing.T) {
	s := testServer(t)
	rec := postJSON(t, s, "/api/tension",
		`{"span":300,"weight":50,"height_diff":0,"target_length":301.1262663032253}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Ok       bool `json:"ok"`
		Solution struct {
			Tension float64 `json:"tension"`
		} `json:"solution"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if diff := (resp.Solution.Tension - 50000) / 50000; diff > 1e-5 || diff < -1e-5 {
		t.Errorf("tension = %v, want about 50000", resp.Solution.Tension)
	}
}

// TestTensionEndpointNonConvergence checks a tiny iteration limit yields
// a 422 error JSON with the not-converged message.
func TestTensionEndpointNonConvergence(t *testing.T) {
	s := testServer(t)
	rec := postJSON(t, s, "/api/tension",
		`{"span":300,"weight":50,"height_diff":0,"target_length":301.13,"max_iterations":2}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422; body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "did not converge") {
		t.Errorf("body %q missing not-converged message", rec.Body.String())
	}
}

// TestTensionEndpointShortLength checks a target not exceeding the chord
// is rejected with 400.
func TestTensionEndpointShortLength(t *testing.T) {
	s := testServer(t)
	rec := postJSON(t, s, "/api/tension",
		`{"span":300,"weight":50,"height_diff":0,"target_length":300}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "chord length") {
		t.Errorf("body %q missing chord length message", rec.Body.String())
	}
}

// TestExampleEndpoint checks the level-span example is served.
func TestExampleEndpoint(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/example", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var doc map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode example: %v", err)
	}
	if v, ok := doc["span"].(float64); !ok || v != 300 {
		t.Errorf("example span = %v, want 300", doc["span"])
	}
}

// TestVersionEndpoint checks /api/version returns the service name.
func TestVersionEndpoint(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/version", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "catenary-sag") {
		t.Errorf("body %q missing service name", rec.Body.String())
	}
}

// TestUnknownEndpoint checks unknown paths return 404.
func TestUnknownEndpoint(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/nope", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

// TestMethodNotAllowed checks GET on a POST-only endpoint returns 405.
func TestMethodNotAllowed(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/sag", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

// TestTableEndpoint checks the tension sweep returns decreasing sag.
func TestTableEndpoint(t *testing.T) {
	s := testServer(t)
	rec := postJSON(t, s, "/api/table",
		`{"span":300,"weight":50,"height_diff":0,"h_min":25000,"h_max":120000,"steps":5}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Ok    bool `json:"ok"`
		Table struct {
			Rows []struct {
				Tension float64 `json:"tension"`
				Sag     float64 `json:"sag"`
			} `json:"rows"`
		} `json:"table"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp.Table.Rows) != 5 {
		t.Fatalf("rows = %d, want 5", len(resp.Table.Rows))
	}
	for i := 1; i < len(resp.Table.Rows); i++ {
		if resp.Table.Rows[i].Sag >= resp.Table.Rows[i-1].Sag {
			t.Errorf("row %d sag = %v, want < previous %v",
				i, resp.Table.Rows[i].Sag, resp.Table.Rows[i-1].Sag)
		}
	}
}

// TestTableEndpointInvalidRange checks h_max <= h_min returns an error JSON.
func TestTableEndpointInvalidRange(t *testing.T) {
	s := testServer(t)
	rec := postJSON(t, s, "/api/table",
		`{"span":300,"weight":50,"height_diff":0,"h_min":120000,"h_max":25000}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "h_max") {
		t.Errorf("body %q missing h_max message", rec.Body.String())
	}
}

// TestCheckEndpoint checks the cross-rule self-check endpoint.
func TestCheckEndpoint(t *testing.T) {
	s := testServer(t)
	rec := postJSON(t, s, "/api/check",
		`{"span":300,"tension":50000,"weight":50,"height_diff":0}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"pass":true`) {
		t.Errorf("body %q missing passing rules", rec.Body.String())
	}
}

// TestIndexServed checks the frontend page is served at the root.
func TestIndexServed(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "catenary") {
		t.Errorf("body %q missing page content", rec.Body.String())
	}
}
