package handler_test

import "testing"

func feedHas(c *client, id string) bool {
	for _, e := range c.expect("GET", "/api/v1/events?size=100", nil, 200).content() {
		if e.(map[string]any)["id"] == id {
			return true
		}
	}
	return false
}

func TestAdminEvents(t *testing.T) {
	srv := setup(t)
	anon := &client{t: t, base: srv.URL}
	admin := login(t, srv.URL, adminEmail, adminPassword)

	// only the admin may use the admin event endpoints
	anon.expect("GET", "/api/v1/admin/events", nil, 401)
	anon.expect("POST", "/api/v1/auth/register", map[string]any{"email": "u@example.kz", "password": "secret1", "fullName": "U"}, 200)
	user := login(t, srv.URL, "u@example.kz", "secret1")
	user.expect("GET", "/api/v1/admin/events", nil, 403)

	// an event without an organization, published at once
	id := admin.expect("POST", "/api/v1/organizer/events", map[string]any{
		"title": "Фильм без организации", "description": "Сеансы в 10:00", "startAt": "2030-01-10T10:00:00Z",
		"endAt": "2030-01-10T12:00:00Z", "cityId": kyzylorda, "format": "OFFLINE",
	}, 200).data()["id"].(string)
	eq(t, "draft not in feed", feedHas(anon, id), false)
	user.expect("POST", "/api/v1/admin/events/"+id+"/publish", nil, 403)

	pub := admin.expect("POST", "/api/v1/admin/events/"+id+"/publish", nil, 200).data()
	eq(t, "published", pub["publicationStatus"], "PUBLISHED")
	if pub["publishedAt"] == nil {
		t.Fatal("publishedAt not set")
	}
	eq(t, "in feed", feedHas(anon, id), true)
	admin.expect("POST", "/api/v1/admin/events/"+id+"/publish", nil, 400)

	// the admin list shows every event and filters by status
	all := admin.expect("GET", "/api/v1/admin/events", nil, 200)
	eq(t, "admin list", all.content()[0].(map[string]any)["id"], id)
	eq(t, "status filter", len(admin.expect("GET", "/api/v1/admin/events?status=DRAFT", nil, 200).content()), 0)
	eq(t, "keyword", len(admin.expect("GET", "/api/v1/admin/events?q=без+организации", nil, 200).content()), 1)
	admin.expect("GET", "/api/v1/admin/events?status=NOPE", nil, 400)

	// a published event can still be edited by the admin
	eq(t, "edited", admin.expect("PATCH", "/api/v1/organizer/events/"+id, map[string]any{"title": "Фильм 2"}, 200).data()["title"], "Фильм 2")

	// take down, publish again, delete
	eq(t, "archived", admin.expect("POST", "/api/v1/admin/events/"+id+"/unpublish", nil, 200).data()["publicationStatus"], "ARCHIVED")
	eq(t, "not in feed", feedHas(anon, id), false)
	admin.expect("POST", "/api/v1/admin/events/"+id+"/unpublish", nil, 400)
	admin.expect("POST", "/api/v1/admin/events/"+id+"/publish", nil, 200)

	user.expect("DELETE", "/api/v1/admin/events/"+id, nil, 403)
	admin.expect("DELETE", "/api/v1/admin/events/"+id, nil, 200)
	admin.expect("DELETE", "/api/v1/admin/events/"+id, nil, 404)
	eq(t, "deleted", feedHas(anon, id), false)
	eq(t, "empty list", len(admin.expect("GET", "/api/v1/admin/events", nil, 200).content()), 0)
}
