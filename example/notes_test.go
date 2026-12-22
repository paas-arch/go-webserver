package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/paas-arch/go-webserver/response"
	"github.com/stretchr/testify/assert"

	"example/internal/generated/api/schema/components"
	createSchema "example/internal/generated/api/schema/notes_create_post"
	getSchema "example/internal/generated/api/schema/notes_get"
	listSchema "example/internal/generated/api/schema/notes_list"
	removeSchema "example/internal/generated/api/schema/notes_remove_delete"
)

// Ручка проверяется без сервера: запрос — заглушка сгенерированного интерфейса, ответ пишется в ResponseBuilder.

type createReq struct {
	createSchema.JsonRequest
	text string
	err  error
}

func (r createReq) DTO() (components.NoteCreateRequest, error) {
	return components.NoteCreateRequest{Text: r.text}, r.err
}

type listReq struct{ limit *int64 }

func (r listReq) Query() (listSchema.Query, error) { return listSchema.Query{Limit: r.limit}, nil }

type getReq struct{ id int64 }

func (r getReq) Query() (getSchema.Query, error) { return getSchema.Query{Id: r.id}, nil }

type removeReq struct{ id int64 }

func (r removeReq) Query() (removeSchema.Query, error) { return removeSchema.Query{Id: r.id}, nil }

func TestNotes(t *testing.T) {
	notes := &store{}
	ctx := context.Background()
	limit := func(n int64) *int64 { return &n }

	steps := []struct {
		name     string
		call     func(rb response.ResponseBuilder) error
		wantCode int
		wantBody string
	}{
		{
			name: "первая заметка",
			call: func(rb response.ResponseBuilder) error {
				return createNote{notes}.Handle(ctx, createReq{text: "молоко"}, createSchema.NewResponse(rb))
			},
			wantCode: http.StatusOK,
			wantBody: `{"id":1,"text":"молоко"}`,
		},
		{
			name: "вторая заметка",
			call: func(rb response.ResponseBuilder) error {
				return createNote{notes}.Handle(ctx, createReq{text: "хлеб"}, createSchema.NewResponse(rb))
			},
			wantCode: http.StatusOK,
			wantBody: `{"id":2,"text":"хлеб"}`,
		},
		{
			name: "пустой текст",
			call: func(rb response.ResponseBuilder) error {
				return createNote{notes}.Handle(ctx, createReq{}, createSchema.NewResponse(rb))
			},
			wantCode: http.StatusBadRequest,
			wantBody: `{"status":"error","message":"Текст: от 1 до 200 знаков"}`,
		},
		{
			name: "текст длиннее 200 знаков",
			call: func(rb response.ResponseBuilder) error {
				return createNote{notes}.Handle(ctx, createReq{text: strings.Repeat("я", 201)}, createSchema.NewResponse(rb))
			},
			wantCode: http.StatusBadRequest,
			wantBody: `{"status":"error","message":"Текст: от 1 до 200 знаков"}`,
		},
		{
			name: "тело не разобрано",
			call: func(rb response.ResponseBuilder) error {
				return createNote{notes}.Handle(ctx, createReq{err: errors.New("bad json")}, createSchema.NewResponse(rb))
			},
			wantCode: http.StatusBadRequest,
			wantBody: `{"status":"error","message":"Invalid request"}`,
		},
		{
			name: "список — новые сверху",
			call: func(rb response.ResponseBuilder) error {
				return listNotes{notes}.Handle(ctx, listReq{}, listSchema.NewResponse(rb))
			},
			wantCode: http.StatusOK,
			wantBody: `{"items":[{"id":2,"text":"хлеб"},{"id":1,"text":"молоко"}]}`,
		},
		{
			name: "список с пределом",
			call: func(rb response.ResponseBuilder) error {
				return listNotes{notes}.Handle(ctx, listReq{limit: limit(1)}, listSchema.NewResponse(rb))
			},
			wantCode: http.StatusOK,
			wantBody: `{"items":[{"id":2,"text":"хлеб"}]}`,
		},
		{
			name: "предел вне границ",
			call: func(rb response.ResponseBuilder) error {
				return listNotes{notes}.Handle(ctx, listReq{limit: limit(101)}, listSchema.NewResponse(rb))
			},
			wantCode: http.StatusBadRequest,
			wantBody: `{"status":"error","message":"limit: от 1 до 100"}`,
		},
		{
			name: "заметка по номеру",
			call: func(rb response.ResponseBuilder) error {
				return getNote{notes}.Handle(ctx, getReq{id: 1}, getSchema.NewResponse(rb))
			},
			wantCode: http.StatusOK,
			wantBody: `{"id":1,"text":"молоко"}`,
		},
		{
			name: "запрос без номера",
			call: func(rb response.ResponseBuilder) error {
				return getNote{notes}.Handle(ctx, getReq{}, getSchema.NewResponse(rb))
			},
			wantCode: http.StatusBadRequest,
			wantBody: `{"status":"error","message":"id: нужен номер заметки"}`,
		},
		{
			name: "удаление без номера",
			call: func(rb response.ResponseBuilder) error {
				return removeNote{notes}.Handle(ctx, removeReq{}, removeSchema.NewResponse(rb))
			},
			wantCode: http.StatusBadRequest,
			wantBody: `{"status":"error","message":"id: нужен номер заметки"}`,
		},
		{
			name: "удаление",
			call: func(rb response.ResponseBuilder) error {
				return removeNote{notes}.Handle(ctx, removeReq{id: 1}, removeSchema.NewResponse(rb))
			},
			wantCode: http.StatusOK,
			wantBody: `{"id":1,"text":"молоко"}`,
		},
		{
			name: "удалённой заметки нет",
			call: func(rb response.ResponseBuilder) error {
				return getNote{notes}.Handle(ctx, getReq{id: 1}, getSchema.NewResponse(rb))
			},
			wantCode: http.StatusNotFound,
			wantBody: `{"status":"error","message":"Заметки нет"}`,
		},
		{
			name: "повторное удаление",
			call: func(rb response.ResponseBuilder) error {
				return removeNote{notes}.Handle(ctx, removeReq{id: 1}, removeSchema.NewResponse(rb))
			},
			wantCode: http.StatusNotFound,
			wantBody: `{"status":"error","message":"Заметки нет"}`,
		},
	}

	// Шаги идут по порядку и делят одно хранилище.
	for _, step := range steps {
		rb := response.NewHandlerResponse()
		err := step.call(rb)
		rec := httptest.NewRecorder()
		_ = rb.Send(rec)

		assert.NoError(t, err, step.name)
		assert.Equal(t, step.wantCode, rec.Code, step.name)
		assert.JSONEq(t, step.wantBody, rec.Body.String(), step.name)
	}
}

func TestRequireAPIKey(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	call := func(key string) int {
		req := httptest.NewRequest(http.MethodDelete, "/", nil)
		if key != "" {
			req.Header.Set("X-Api-Key", key)
		}
		rec := httptest.NewRecorder()
		requireAPIKey("secret", next).ServeHTTP(rec, req)
		return rec.Code
	}

	assert.Equal(t, http.StatusNoContent, call("secret"))
	assert.Equal(t, http.StatusUnauthorized, call("wrong"))
	assert.Equal(t, http.StatusUnauthorized, call(""))
}
