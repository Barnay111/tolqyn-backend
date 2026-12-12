package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"tolqyn/backend/internal/apperr"
)

const maxBodyBytes = 1 << 20

// DecodeJSON reads the request body into dst. Unknown fields are ignored, as Jackson did.
func DecodeJSON(r *http.Request, dst any) error {
	body := http.MaxBytesReader(nil, r.Body, maxBodyBytes)
	dec := json.NewDecoder(body)
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return apperr.BadRequest("Тело запроса отсутствует")
		}
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field != "" {
			return apperr.BadRequest(fmt.Sprintf("Некорректное значение поля %s", typeErr.Field))
		}
		return apperr.BadRequest("Некорректный JSON в теле запроса")
	}
	return nil
}

// PathUUID parses a UUID path parameter.
func PathUUID(r *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	if err != nil {
		return uuid.Nil, apperr.BadRequest(fmt.Sprintf("Некорректный идентификатор: %s", chi.URLParam(r, name)))
	}
	return id, nil
}

// Query reads typed query parameters, remembering the first parse error.
type Query struct {
	r   *http.Request
	err error
}

func NewQuery(r *http.Request) *Query { return &Query{r: r} }

func (q *Query) Err() error { return q.err }

func (q *Query) fail(name, value string) {
	if q.err == nil {
		q.err = apperr.BadRequest(fmt.Sprintf("Некорректное значение параметра %s: %s", name, value))
	}
}

func (q *Query) raw(name string) (string, bool) {
	v := q.r.URL.Query().Get(name)
	return v, v != ""
}

func (q *Query) String(name string) *string {
	if v, ok := q.raw(name); ok {
		return &v
	}
	return nil
}

func (q *Query) UUID(name string) *uuid.UUID {
	v, ok := q.raw(name)
	if !ok {
		return nil
	}
	id, err := uuid.Parse(v)
	if err != nil {
		q.fail(name, v)
		return nil
	}
	return &id
}

func (q *Query) Bool(name string) *bool {
	v, ok := q.raw(name)
	if !ok {
		return nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		q.fail(name, v)
		return nil
	}
	return &b
}

func (q *Query) Int(name string, def int) int {
	v, ok := q.raw(name)
	if !ok {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		q.fail(name, v)
		return def
	}
	return n
}

// Time accepts ISO-8601 instants such as 2026-12-11T00:00:00Z or 2026-12-11T00:00:00.000Z.
func (q *Query) Time(name string) *time.Time {
	v, ok := q.raw(name)
	if !ok {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, v)
	if err != nil {
		q.fail(name, v)
		return nil
	}
	return &t
}

// Enum accepts one of allowed (case-sensitive, as Spring's enum conversion).
func (q *Query) Enum(name string, allowed ...string) *string {
	v, ok := q.raw(name)
	if !ok {
		return nil
	}
	for _, a := range allowed {
		if v == a {
			return &v
		}
	}
	q.fail(name, v)
	return nil
}

// RequiredBool reads a mandatory boolean parameter.
func (q *Query) RequiredBool(name string) bool {
	_, ok := q.raw(name)
	if !ok {
		if q.err == nil {
			q.err = apperr.BadRequest(fmt.Sprintf("Обязательный параметр %s отсутствует", name))
		}
		return false
	}
	b := q.Bool(name)
	return b != nil && *b
}

// PageParams is page/size with the former limits: size capped at 100.
type PageParams struct {
	Page int
	Size int
}

func (q *Query) Page(defaultSize int) PageParams {
	p := PageParams{Page: q.Int("page", 0), Size: q.Int("size", defaultSize)}
	if p.Page < 0 {
		q.fail("page", strconv.Itoa(p.Page))
	}
	if p.Size < 1 {
		q.fail("size", strconv.Itoa(p.Size))
	}
	if p.Size > 100 {
		p.Size = 100
	}
	return p
}

// Sort parses "property,asc|desc".
func (q *Query) Sort(def string) (property string, desc bool) {
	v, ok := q.raw("sort")
	if !ok {
		v = def
	}
	property, dir, _ := strings.Cut(v, ",")
	return strings.TrimSpace(property), strings.EqualFold(strings.TrimSpace(dir), "desc")
}

// Page is the former PageResponse<T>.
type Page[T any] struct {
	Content       []T   `json:"content"`
	PageNumber    int   `json:"pageNumber"`
	PageSize      int   `json:"pageSize"`
	TotalElements int64 `json:"totalElements"`
	TotalPages    int   `json:"totalPages"`
	First         bool  `json:"first"`
	Last          bool  `json:"last"`
}

func NewPage[T any](content []T, p PageParams, total int64) Page[T] {
	if content == nil {
		content = []T{}
	}
	totalPages := int((total + int64(p.Size) - 1) / int64(p.Size))
	return Page[T]{
		Content:       content,
		PageNumber:    p.Page,
		PageSize:      p.Size,
		TotalElements: total,
		TotalPages:    totalPages,
		First:         p.Page == 0,
		Last:          p.Page+1 >= totalPages,
	}
}
