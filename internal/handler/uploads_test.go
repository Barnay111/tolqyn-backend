package handler_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

// upload sends data as multipart field "file" and returns the status and decoded body.
func upload(t *testing.T, c *client, data []byte) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "poster.bin")
	_, _ = fw.Write(data)
	_ = mw.Close()
	req, _ := http.NewRequest("POST", c.base+"/api/v1/organizer/uploads", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	return resp.StatusCode, body
}

// tinyPNG is a valid 1×1 PNG.
var tinyPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

func TestPostersAndUploads(t *testing.T) {
	srv := setup(t)
	anon := &client{t: t, base: srv.URL}
	admin := login(t, srv.URL, adminEmail, adminPassword)

	// the cinema category exists
	var cinema bool
	for _, c := range anon.expect("GET", "/api/v1/categories", nil, 200).list() {
		if c.(map[string]any)["code"] == "cinema" {
			cinema = c.(map[string]any)["name"] == "Кино"
		}
	}
	eq(t, "cinema category", cinema, true)

	// uploads: only organizers, only pictures
	if status, _ := upload(t, anon, tinyPNG); status != 401 {
		t.Fatalf("anonymous upload: status %d, want 401", status)
	}
	if status, _ := upload(t, admin, []byte("just some text, not a picture")); status != 400 {
		t.Fatalf("text upload: status %d, want 400", status)
	}
	if status, _ := upload(t, admin, bytes.Repeat([]byte{0xff}, 5<<20+10)); status != 413 {
		t.Fatalf("big upload: status %d, want 413", status)
	}
	status, body := upload(t, admin, tinyPNG)
	if status != 200 {
		t.Fatalf("png upload: status %d, body %v", status, body)
	}
	url := body["data"].(map[string]any)["url"].(string)
	if !strings.HasPrefix(url, srv.URL+"/uploads/") || !strings.HasSuffix(url, ".png") {
		t.Fatalf("upload url = %s", url)
	}
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	eq(t, "served status", resp.StatusCode, 200)
	eq(t, "served type", resp.Header.Get("Content-Type"), "image/png")
	eq(t, "served bytes", bytes.Equal(got, tinyPNG), true)
	anon.expect("GET", "/uploads/../../etc/passwd", nil, 404)
	anon.expect("GET", "/uploads/00000000-0000-0000-0000-000000000000.png", nil, 404)

	// the poster travels with the event
	event := map[string]any{
		"title": "Фильм", "description": "Описание", "startAt": "2030-01-10T10:00:00Z", "endAt": "2030-01-10T12:00:00Z",
		"cityId": kyzylorda, "format": "OFFLINE", "imageUrl": "ftp://example.kz/a.jpg",
	}
	bad := admin.expect("POST", "/api/v1/organizer/events", event, 400)
	eq(t, "imageUrl error", bad.Body["validationErrors"].(map[string]any)["imageUrl"], "Ссылка на постер должна начинаться с https://")

	event["imageUrl"] = url
	created := admin.expect("POST", "/api/v1/organizer/events", event, 200).data()
	id := created["id"].(string)
	eq(t, "created imageUrl", created["imageUrl"], url)
	eq(t, "list imageUrl", admin.expect("GET", "/api/v1/organizer/events", nil, 200).list()[0].(map[string]any)["imageUrl"], url)

	// PATCH without imageUrl keeps it, "" removes it
	eq(t, "kept imageUrl", admin.expect("PATCH", "/api/v1/organizer/events/"+id, map[string]any{"title": "Фильм 2"}, 200).data()["imageUrl"], url)
	eq(t, "removed imageUrl", admin.expect("PATCH", "/api/v1/organizer/events/"+id, map[string]any{"imageUrl": ""}, 200).data()["imageUrl"], nil)
}
