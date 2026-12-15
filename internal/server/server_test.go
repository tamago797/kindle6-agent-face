package server

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testServer() *Server {
	return New(Config{Addr: ":0", Token: "secret", Width: 758, Height: 1024, Display: "none"})
}

func do(s *Server, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if strings.HasPrefix(body, "{") {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestAuthAndFace(t *testing.T) {
	s := testServer()
	if rec := do(s, "POST", "/face", `{"agent":"muse","state":"working"}`, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token: got %d", rec.Code)
	}
	if rec := do(s, "POST", "/face", `{"agent":"muse","state":"working","message":"hi"}`, "wrong"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token: got %d", rec.Code)
	}
	rec := do(s, "POST", "/face", `{"agent":"claude","state":"success","message":"done!"}`, "secret")
	if rec.Code != http.StatusOK {
		t.Fatalf("face: got %d %s", rec.Code, rec.Body)
	}
	var j map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &j); err != nil {
		t.Fatal(err)
	}
	if j["agent"] != "claude-code" || j["state"] != "done" {
		t.Fatalf("aliases not normalized: %v", j)
	}
	if rec := do(s, "POST", "/face", `{"agent":"muse","state":"dancing"}`, "secret"); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad state: got %d", rec.Code)
	}
	if rec := do(s, "GET", "/health", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("health: got %d", rec.Code)
	}
}

func TestPreviewAndImage(t *testing.T) {
	s := testServer()
	do(s, "POST", "/face", `{"agent":"muse","state":"thinking"}`, "secret")
	rec := do(s, "GET", "/preview.png", "", "secret")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("preview: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	img, err := png.Decode(bytes.NewReader(rec.Body.Bytes()))
	if err != nil || img.Bounds().Dx() != 758 {
		t.Fatalf("preview png: %v %v", err, img.Bounds())
	}
	// Upload a small PNG; it should be fitted to the panel.
	small := image.NewGray(image.Rect(0, 0, 10, 10))
	var buf bytes.Buffer
	_ = png.Encode(&buf, small)
	req := httptest.NewRequest("POST", "/image", &buf)
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Content-Type", "image/png")
	rec2 := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec2, req)
	if rec2.Code != http.StatusOK {
		t.Fatalf("image upload: %d %s", rec2.Code, rec2.Body)
	}
}
