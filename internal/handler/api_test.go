package handler_test

// End-to-end tests of the HTTP API against a real PostgreSQL database.
//
//	TEST_DATABASE_URL=postgres://user@localhost:5432/tolqyn_test?sslmode=disable go test ./...
//
// The database is wiped (schema public is recreated) on every run — use a dedicated one.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tolqyn/backend/internal/cache"
	"tolqyn/backend/internal/database"
	"tolqyn/backend/internal/handler"
	"tolqyn/backend/internal/security"
	"tolqyn/backend/internal/service"
	"tolqyn/backend/internal/store"
)

const (
	adminEmail    = "admin@eventhub.kz"
	adminPassword = "Admin123!"
	kyzylorda     = "a1b2c3d4-0001-4000-8000-000000000001"
	astana        = "a1b2c3d4-0001-4000-8000-000000000002"
	catIT         = "b1b2c3d4-0002-4000-8000-000000000001"
	catConcerts   = "b1b2c3d4-0002-4000-8000-000000000006"
	tagHackathon  = "c1b2c3d4-0003-4000-8000-000000000001"
	defaultSecret = "404E635266556A586E3272357538782F413F4428472B4B6250645367566B5970"
)

func setup(t *testing.T) *httptest.Server {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	time.Local = time.UTC
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// a second run must be a no-op
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	tokens, err := security.NewTokenProvider(defaultSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	svc := service.New(store.New(pool), cache.Disabled(), tokens, 24*time.Hour)
	srv := httptest.NewServer(handler.Router(svc, handler.Uploads{Dir: t.TempDir()}))
	t.Cleanup(srv.Close)
	return srv
}

type client struct {
	t     *testing.T
	base  string
	token string
	lang  string
}

type result struct {
	Status int
	Body   map[string]any
	Raw    string
}

func (r result) data() map[string]any {
	d, _ := r.Body["data"].(map[string]any)
	return d
}

func (r result) list() []any {
	d, _ := r.Body["data"].([]any)
	return d
}

func (r result) content() []any {
	c, _ := r.data()["content"].([]any)
	return c
}

func (c *client) do(method, path string, body any) result {
	c.t.Helper()
	var reader io.Reader
	if body != nil {
		if s, ok := body.(string); ok {
			reader = strings.NewReader(s)
		} else {
			raw, _ := json.Marshal(body)
			reader = bytes.NewReader(raw)
		}
	}
	req, _ := http.NewRequest(method, c.base+path, reader)
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.lang != "" {
		req.Header.Set("Accept-Language", c.lang)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	res := result{Status: resp.StatusCode, Raw: string(raw)}
	_ = json.Unmarshal(raw, &res.Body)
	return res
}

func (c *client) expect(method, path string, body any, status int) result {
	c.t.Helper()
	r := c.do(method, path, body)
	if r.Status != status {
		c.t.Fatalf("%s %s: status %d, want %d; body: %s", method, path, r.Status, status, r.Raw)
	}
	return r
}

func login(t *testing.T, base, email, password string) *client {
	t.Helper()
	anon := &client{t: t, base: base}
	r := anon.expect("POST", "/api/v1/auth/login", map[string]string{"email": email, "password": password}, 200)
	return &client{t: t, base: base, token: r.data()["accessToken"].(string)}
}

func eq(t *testing.T, what string, got, want any) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("%s = %v, want %v", what, got, want)
	}
}

func TestAPI(t *testing.T) {
	srv := setup(t)
	anon := &client{t: t, base: srv.URL}

	// --- service endpoints and reference data ---
	eq(t, "health", anon.expect("GET", "/actuator/health", nil, 200).Body["status"], "UP")
	cities := anon.expect("GET", "/api/v1/cities", nil, 200).list()
	eq(t, "first city", cities[0].(map[string]any)["name"], "Кызылорда")
	eq(t, "all cities of Kazakhstan", len(cities), 88)
	eq(t, "then from А to Я", cities[4].(map[string]any)["name"], "Абай")
	eq(t, "categories", len(anon.expect("GET", "/api/v1/categories", nil, 200).list()), 7)
	eq(t, "tags", len(anon.expect("GET", "/api/v1/tags", nil, 200).list()), 5)

	nf := anon.expect("GET", "/api/v1/nope", nil, 404)
	eq(t, "404 path", nf.Body["path"], "/api/v1/nope")
	eq(t, "404 success", nf.Body["success"], false)

	// --- registration and validation ---
	bad := anon.expect("POST", "/api/v1/auth/register", map[string]string{"email": "not-an-email", "password": "123"}, 400)
	errs := bad.Body["validationErrors"].(map[string]any)
	eq(t, "email error", errs["email"], "Некорректный формат email")
	eq(t, "password error", errs["password"], "Длина пароля должна быть от 6 до 100 символов")
	eq(t, "fullName error", errs["fullName"], "Полное имя не должно быть пустым")
	eq(t, "general message ru", bad.Body["message"], "Ошибка валидации входных данных")

	en := &client{t: t, base: srv.URL, lang: "en-US,en;q=0.9"}
	eq(t, "general message en", en.expect("POST", "/api/v1/auth/register", map[string]string{}, 400).Body["message"], "Input validation error")
	anon.expect("POST", "/api/v1/auth/register", "{not json", 400)

	reg := anon.expect("POST", "/api/v1/auth/register", map[string]any{
		"email": "Alua@Example.KZ", "password": "secret1", "fullName": " Алуа ", "cityId": kyzylorda,
	}, 200)
	eq(t, "register message", reg.Body["message"], "Пользователь успешно зарегистрирован")
	eq(t, "email normalized", reg.data()["email"], "alua@example.kz")
	eq(t, "token type", reg.data()["tokenType"], "Bearer")
	eq(t, "roles", reg.data()["roles"], []any{"ROLE_USER"})
	anon.expect("POST", "/api/v1/auth/register", map[string]any{"email": "ALUA@example.kz", "password": "secret1", "fullName": "X"}, 409)
	anon.expect("POST", "/api/v1/auth/register", map[string]any{
		"email": "x@example.kz", "password": "secret1", "fullName": "X", "cityId": "00000000-0000-0000-0000-000000000000",
	}, 404)

	// --- login, profile, tokens ---
	eq(t, "bad password", anon.expect("POST", "/api/v1/auth/login", map[string]string{"email": "alua@example.kz", "password": "wrong!"}, 401).Body["message"], "Неверный email или пароль")
	anon.expect("POST", "/api/v1/auth/login", map[string]string{"email": "nobody@example.kz", "password": "whatever"}, 401)
	loginRes := anon.expect("POST", "/api/v1/auth/login", map[string]string{"email": "ALUA@example.kz", "password": "secret1"}, 200)
	alua := &client{t: t, base: srv.URL, token: loginRes.data()["accessToken"].(string)}

	eq(t, "anon profile", anon.expect("GET", "/api/v1/users/me", nil, 401).Body["message"], "Требуется авторизация")
	(&client{t: t, base: srv.URL, token: "garbage"}).expect("GET", "/api/v1/users/me", nil, 401)
	me := alua.expect("GET", "/api/v1/users/me", nil, 200).data()
	eq(t, "profile name", me["fullName"], "Алуа")
	eq(t, "profile city", me["city"].(map[string]any)["code"], "kyzylorda")
	eq(t, "profile status", me["status"], "ACTIVE")
	upd := alua.expect("PATCH", "/api/v1/users/me", map[string]any{"fullName": "Алуа Серік", "cityId": astana, "preferredLanguage": "KK"}, 200)
	eq(t, "updated city", upd.data()["city"].(map[string]any)["code"], "astana")
	eq(t, "updated lang", upd.data()["preferredLanguage"], "KK")

	refresh1 := loginRes.data()["refreshToken"].(string)
	ref := anon.expect("POST", "/api/v1/auth/refresh", map[string]string{"refreshToken": refresh1}, 200)
	refresh2 := ref.data()["refreshToken"].(string)
	if refresh2 == refresh1 {
		t.Fatal("refresh token was not rotated")
	}
	anon.expect("POST", "/api/v1/auth/refresh", map[string]string{"refreshToken": refresh1}, 401)
	anon.expect("POST", "/api/v1/auth/logout", map[string]string{"refreshToken": refresh2}, 200)
	eq(t, "revoked", anon.expect("POST", "/api/v1/auth/refresh", map[string]string{"refreshToken": refresh2}, 401).Body["message"], "Срок действия refresh токена истёк или он отозван")

	// --- roles ---
	alua.expect("GET", "/api/v1/organizer/events", nil, 403)
	alua.expect("GET", "/api/v1/admin/organizations/pending", nil, 403)
	anon.expect("GET", "/api/v1/admin/organizations/pending", nil, 401)

	// --- organization application and verification ---
	alua.expect("POST", "/api/v1/organizations", map[string]string{"name": " "}, 400)
	org := alua.expect("POST", "/api/v1/organizations", map[string]string{"name": " JasTech ", "description": "IT-сообщество", "contacts": "@jastech"}, 200).data()
	orgID := org["id"].(string)
	eq(t, "org status", org["verificationStatus"], "PENDING")
	eq(t, "org name trimmed", org["name"], "JasTech")
	eq(t, "my orgs", len(alua.expect("GET", "/api/v1/organizations/me", nil, 200).list()), 1)
	anon.expect("GET", "/api/v1/organizations/"+orgID, nil, 404) // not verified yet
	anon.expect("GET", "/api/v1/organizations/me", nil, 401)

	admin := login(t, srv.URL, adminEmail, adminPassword) // bcrypt hash created by the Java backend
	pending := admin.expect("GET", "/api/v1/admin/organizations/pending", nil, 200).list()
	eq(t, "pending orgs", len(pending), 1)
	admin.expect("PATCH", "/api/v1/admin/organizations/"+orgID+"/verify", nil, 400) // approve is required
	eq(t, "verify msg", admin.expect("PATCH", "/api/v1/admin/organizations/"+orgID+"/verify?approve=true", nil, 200).Body["message"], "Организация верифицирована")

	// the organizer role is read from the database on every request — the old token works
	alua.expect("GET", "/api/v1/organizer/events", nil, 200)

	// --- event creation ---
	kk := &client{t: t, base: srv.URL, token: alua.token, lang: "kk"}
	invalid := kk.expect("POST", "/api/v1/organizer/events", map[string]any{"price": -5, "performers": []map[string]any{{"name": ""}}}, 400)
	ierr := invalid.Body["validationErrors"].(map[string]any)
	eq(t, "kk title", ierr["title"], "Іс-шараның атауы міндетті")
	eq(t, "kk price", ierr["price"], "Бағасы теріс сан болмауы керек")
	eq(t, "kk performer", ierr["performers[0].name"], "Қатысушының атын көрсетіңіз")
	eq(t, "kk general", invalid.Body["message"], "Енгізілген деректерді тексеру қатесі")

	start := time.Now().UTC().Add(72 * time.Hour).Truncate(time.Second)
	end := start.Add(4 * time.Hour)
	payload := map[string]any{
		"title": "  Хакатон Smart City  ", "description": "Две дня кода", "startAt": start, "endAt": end,
		"registrationDeadline": start.Add(-24 * time.Hour), "cityId": kyzylorda, "organizationId": orgID,
		"location": "IT Park", "format": "OFFLINE", "price": 3500, "currency": "KZT", "isFree": false,
		"hasPrizes": true, "categoryIds": []string{catIT, catIT, "00000000-0000-0000-0000-000000000000"},
		"tagIds": []string{tagHackathon}, "targetAudiences": []string{"STUDENT", "SPECIALIST"},
		"performers": []map[string]any{{"name": "Айдар", "role": "Спикер", "description": " "}, {"name": "Дана"}},
	}
	bad = alua.expect("POST", "/api/v1/organizer/events", merge(payload, map[string]any{"endAt": start.Add(-time.Hour)}), 400)
	eq(t, "dates", bad.Body["message"], "Дата начала не может быть позже даты окончания")

	created := alua.expect("POST", "/api/v1/organizer/events", payload, 200)
	eq(t, "create msg", created.Body["message"], "Мероприятие успешно создано (черновик)")
	ev := created.data()
	eventID := ev["id"].(string)
	eq(t, "title trimmed", ev["title"], "Хакатон Smart City")
	eq(t, "status", ev["publicationStatus"], "DRAFT")
	eq(t, "event status", ev["eventStatus"], "SCHEDULED")
	eq(t, "price", ev["price"], 3500)
	eq(t, "isFree", ev["isFree"], false)
	eq(t, "categories deduped, unknown skipped", len(ev["categories"].([]any)), 1)
	eq(t, "tags", ev["tags"].([]any)[0].(map[string]any)["name"], "хакатон")
	eq(t, "audiences", ev["targetAudiences"], []any{"SPECIALIST", "STUDENT"})
	perf := ev["performers"].([]any)
	eq(t, "performers", len(perf), 2)
	eq(t, "performer order", perf[1].(map[string]any)["name"], "Дана")
	eq(t, "blank performer description", perf[0].(map[string]any)["description"], nil)
	eq(t, "organization", ev["organization"].(map[string]any)["name"], "JasTech")
	eq(t, "startAt utc", ev["startAt"], start.Format(time.RFC3339))
	if !strings.Contains(created.Raw, `"price":3500.00`) {
		t.Fatalf("price must be a JSON number with scale 2: %s", created.Raw)
	}

	// a free event with no price
	freeEv := alua.expect("POST", "/api/v1/organizer/events", map[string]any{
		"title": "Концерт во дворе", "description": "Живая музыка", "startAt": start.Add(48 * time.Hour),
		"endAt": start.Add(50 * time.Hour), "cityId": astana, "format": "OFFLINE", "categoryIds": []string{catConcerts},
	}, 200).data()
	eq(t, "free event", freeEv["isFree"], true)
	eq(t, "free price", freeEv["price"], 0)
	eq(t, "no org", freeEv["organization"], nil)
	freeID := freeEv["id"].(string)

	// --- draft visibility ---
	eq(t, "anon draft", anon.expect("GET", "/api/v1/events/"+eventID, nil, 401).Body["message"], "Пользователь не авторизован")
	reg2 := anon.expect("POST", "/api/v1/auth/register", map[string]any{"email": "bek@example.kz", "password": "secret2", "fullName": "Бек"}, 200)
	bek := &client{t: t, base: srv.URL, token: reg2.data()["accessToken"].(string)}
	bek.expect("GET", "/api/v1/events/"+eventID, nil, 403)
	alua.expect("GET", "/api/v1/events/"+eventID, nil, 200)
	admin.expect("GET", "/api/v1/events/"+eventID, nil, 200)
	anon.expect("GET", "/api/v1/events/not-a-uuid", nil, 400)
	anon.expect("GET", "/api/v1/events/00000000-0000-0000-0000-000000000000", nil, 404)

	// --- update ---
	patched := alua.expect("PATCH", "/api/v1/organizer/events/"+eventID, map[string]any{
		"title": "Хакатон Smart City 2.0", "price": 0, "performers": []map[string]any{{"name": "Ерлан", "role": "Ментор"}},
		"tagIds": []string{},
	}, 200).data()
	eq(t, "patched title", patched["title"], "Хакатон Smart City 2.0")
	eq(t, "patched free", patched["isFree"], true)
	eq(t, "patched performers", len(patched["performers"].([]any)), 1)
	eq(t, "tags cleared", len(patched["tags"].([]any)), 0)
	eq(t, "categories kept", len(patched["categories"].([]any)), 1)
	eq(t, "description kept", patched["description"], "Две дня кода")
	alua.expect("PATCH", "/api/v1/organizer/events/"+eventID, map[string]any{"registrationDeadline": end.Add(time.Hour)}, 400)

	// --- moderation ---
	alua.expect("POST", "/api/v1/organizer/events/"+eventID+"/submit", nil, 200)
	alua.expect("POST", "/api/v1/organizer/events/"+eventID+"/submit", nil, 400)
	alua.expect("POST", "/api/v1/organizer/events/"+freeID+"/submit", nil, 200)
	eq(t, "pending events", admin.expect("GET", "/api/v1/admin/events/pending", nil, 200).data()["totalElements"], 2)
	admin.expect("POST", "/api/v1/admin/events/"+freeID+"/reject", map[string]string{"reason": ""}, 400)
	rejected := admin.expect("POST", "/api/v1/admin/events/"+freeID+"/reject", map[string]string{"reason": "Нет афиши"}, 200).data()
	eq(t, "rejected", rejected["publicationStatus"], "REJECTED")
	eq(t, "reason", rejected["rejectionReason"], "Нет афиши")
	approved := admin.expect("POST", "/api/v1/admin/events/"+eventID+"/approve", nil, 200).data()
	eq(t, "published", approved["publicationStatus"], "PUBLISHED")
	if approved["publishedAt"] == nil {
		t.Fatal("publishedAt not set")
	}
	admin.expect("POST", "/api/v1/admin/events/"+eventID+"/approve", nil, 400)

	// --- organizer lists ---
	eq(t, "my events", len(alua.expect("GET", "/api/v1/organizer/events", nil, 200).list()), 2)
	eq(t, "org events", len(alua.expect("GET", "/api/v1/organizer/events?organizationId="+orgID, nil, 200).list()), 1)
	alua.expect("GET", "/api/v1/organizer/events?organizationId=00000000-0000-0000-0000-000000000000", nil, 404)

	// --- public feed ---
	feed := anon.expect("GET", "/api/v1/events", nil, 200)
	eq(t, "feed total", feed.data()["totalElements"], 1)
	item := feed.content()[0].(map[string]any)
	eq(t, "summary org", item["organizationName"], "JasTech")
	eq(t, "summary org id", item["organizationId"], orgID)
	eq(t, "page first", feed.data()["first"], true)
	eq(t, "page last", feed.data()["last"], true)

	count := func(query string) any {
		return anon.expect("GET", "/api/v1/events?"+query, nil, 200).data()["totalElements"]
	}
	eq(t, "city", count("cityId="+kyzylorda), 1)
	eq(t, "other city", count("cityId="+astana), 0)
	eq(t, "category", count("categoryId="+catIT), 1)
	eq(t, "keyword cyrillic", count("keyword=ХАКАТОН"), 1)
	eq(t, "keyword miss", count("keyword=футбол"), 0)
	eq(t, "audience", count("audience=STUDENT"), 1)
	eq(t, "audience miss", count("audience=SCHOOL"), 0)
	eq(t, "free", count("free=true"), 1)
	eq(t, "prizes", count("hasPrizes=true"), 1)
	eq(t, "certificate", count("hasCertificate=true"), 0)
	eq(t, "format", count("format=ONLINE"), 0)
	eq(t, "organization", count("organizationId="+orgID), 1)
	eq(t, "open registration", count("openRegistrationOnly=true"), 1)
	from := start.Add(time.Hour).Format("2006-01-02T15:04:05.000Z")
	eq(t, "active range overlaps", count("activeFrom="+from+"&activeTo="+end.Add(time.Hour).Format(time.RFC3339)), 1)
	eq(t, "active range after", count("activeFrom="+end.Add(time.Hour).Format(time.RFC3339)), 0)
	eq(t, "start range", count("startDateFrom="+start.Add(time.Minute).Format(time.RFC3339)), 0)
	anon.expect("GET", "/api/v1/events?cityId=abc", nil, 400)
	anon.expect("GET", "/api/v1/events?format=PARTY", nil, 400)
	anon.expect("GET", "/api/v1/events?sort=password,asc", nil, 400)
	anon.expect("GET", "/api/v1/events?sort=startAt,desc&page=0&size=500", nil, 200)
	eq(t, "size capped", anon.expect("GET", "/api/v1/events?size=500", nil, 200).data()["pageSize"], 100)
	eq(t, "published detail", anon.expect("GET", "/api/v1/events/"+eventID, nil, 200).data()["id"], eventID)

	// --- public organization profile ---
	profile := anon.expect("GET", "/api/v1/organizations/"+orgID, nil, 200).data()
	eq(t, "published count", profile["publishedEventsCount"], 1)
	eq(t, "contacts", profile["contacts"], "@jastech")

	// --- favorites ---
	bek.expect("POST", "/api/v1/users/me/favorites/"+eventID, nil, 200)
	eq(t, "dup favorite", bek.expect("POST", "/api/v1/users/me/favorites/"+eventID, nil, 409).Body["message"], "Мероприятие уже добавлено в избранное")
	bek.expect("POST", "/api/v1/users/me/favorites/"+freeID, nil, 404) // not published
	favs := bek.expect("GET", "/api/v1/users/me/favorites", nil, 200)
	eq(t, "favorites", favs.data()["totalElements"], 1)
	eq(t, "favorite item", favs.content()[0].(map[string]any)["id"], eventID)
	bek.expect("DELETE", "/api/v1/users/me/favorites/"+eventID, nil, 200)
	bek.expect("DELETE", "/api/v1/users/me/favorites/"+eventID, nil, 404)
	bek.expect("POST", "/api/v1/users/me/favorites/"+eventID, nil, 200) // removed by account deletion below

	// --- account deletion ---
	eq(t, "delete msg", bek.expect("DELETE", "/api/v1/users/me", nil, 200).Body["message"], "Аккаунт удалён")
	bek.expect("GET", "/api/v1/users/me", nil, 401) // the access token stops working at once
	anon.expect("POST", "/api/v1/auth/login", map[string]string{"email": "bek@example.kz", "password": "secret2"}, 401)
	anon.expect("POST", "/api/v1/auth/register", map[string]any{"email": "bek@example.kz", "password": "secret3", "fullName": "Бек"}, 200)

	// --- CORS ---
	req, _ := http.NewRequest("OPTIONS", srv.URL+"/api/v1/events", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	eq(t, "preflight", resp.StatusCode, 200)
	eq(t, "allow origin", resp.Header.Get("Access-Control-Allow-Origin"), "http://localhost:5173")
	eq(t, "allow credentials", resp.Header.Get("Access-Control-Allow-Credentials"), "true")

	// --- legal pages ---
	page, err := http.Get(srv.URL + "/legal/privacy.html")
	if err != nil {
		t.Fatal(err)
	}
	html, _ := io.ReadAll(page.Body)
	page.Body.Close()
	eq(t, "privacy status", page.StatusCode, 200)
	if !strings.Contains(string(html), "Tolqyn") || !strings.HasPrefix(page.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("privacy page not served as HTML: %s", page.Header.Get("Content-Type"))
	}
	anon.expect("GET", "/legal/", nil, 404)
	anon.expect("GET", "/legal/missing.html", nil, 404)
}

func merge(base, over map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range over {
		out[k] = v
	}
	return out
}
