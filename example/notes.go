package main

import (
	"context"
	"sync"
	"unicode/utf8"

	"example/internal/generated/api/schema/components"
	createSchema "example/internal/generated/api/schema/notes_create_post"
	getSchema "example/internal/generated/api/schema/notes_get"
	listSchema "example/internal/generated/api/schema/notes_list"
	removeSchema "example/internal/generated/api/schema/notes_remove_delete"
)

const (
	maxTextLen   = 200
	defaultLimit = 20
	maxLimit     = 100
)

// store держит заметки в памяти процесса: после перезапуска их нет.
type store struct {
	mu    sync.Mutex
	last  int64
	notes []components.Note
}

func (s *store) add(text string) components.Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last++
	note := components.Note{Id: s.last, Text: text}
	s.notes = append(s.notes, note)
	return note
}

// list отдаёт не больше limit заметок, новые сверху.
func (s *store) list(limit int) []components.Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]components.Note, 0, min(limit, len(s.notes)))
	for i := len(s.notes) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, s.notes[i])
	}
	return out
}

func (s *store) get(id int64) (components.Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, note := range s.notes {
		if note.Id == id {
			return note, true
		}
	}
	return components.Note{}, false
}

func (s *store) remove(id int64) (components.Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, note := range s.notes {
		if note.Id == id {
			s.notes = append(s.notes[:i], s.notes[i+1:]...)
			return note, true
		}
	}
	return components.Note{}, false
}

// У каждой операции свой сгенерированный интерфейс Handler, поэтому на ручку — свой тип.

type createNote struct{ notes *store }

func (h createNote) Handle(_ context.Context, req createSchema.JsonRequest, resp createSchema.Response) error {
	dto, err := req.DTO()
	if err != nil {
		resp.BadRequest(jsendError("Invalid request"))
		return nil
	}
	// Схема проверяет только тип и обязательность поля, длину проверяем сами.
	if n := utf8.RuneCountInString(dto.Text); n < 1 || n > maxTextLen {
		resp.BadRequest(jsendError("Текст: от 1 до 200 знаков"))
		return nil
	}
	resp.OK(h.notes.add(dto.Text))
	return nil
}

type listNotes struct{ notes *store }

func (h listNotes) Handle(_ context.Context, params listSchema.Parameters, resp listSchema.Response) error {
	query, err := params.Query()
	if err != nil {
		resp.BadRequest(jsendError("Invalid request"))
		return nil
	}
	limit := int64(defaultLimit)
	if query.Limit != nil {
		limit = *query.Limit
	}
	if limit < 1 || limit > maxLimit {
		resp.BadRequest(jsendError("limit: от 1 до 100"))
		return nil
	}
	resp.OK(components.NoteList{Items: h.notes.list(int(limit))})
	return nil
}

type getNote struct{ notes *store }

func (h getNote) Handle(_ context.Context, params getSchema.Parameters, resp getSchema.Response) error {
	query, err := params.Query()
	if err != nil {
		resp.BadRequest(jsendError("Invalid request"))
		return nil
	}
	// Генератор не отклоняет запрос без обязательного query-параметра: в поле приходит ноль.
	if query.Id < 1 {
		resp.BadRequest(jsendError("id: нужен номер заметки"))
		return nil
	}
	note, ok := h.notes.get(query.Id)
	if !ok {
		resp.NotFound(jsendError("Заметки нет"))
		return nil
	}
	resp.OK(note)
	return nil
}

type removeNote struct{ notes *store }

func (h removeNote) Handle(_ context.Context, params removeSchema.Parameters, resp removeSchema.Response) error {
	query, err := params.Query()
	if err != nil {
		resp.BadRequest(jsendError("Invalid request"))
		return nil
	}
	if query.Id < 1 {
		resp.BadRequest(jsendError("id: нужен номер заметки"))
		return nil
	}
	note, ok := h.notes.remove(query.Id)
	if !ok {
		resp.NotFound(jsendError("Заметки нет"))
		return nil
	}
	resp.OK(note)
	return nil
}

func jsendError(msg string) components.JSendError {
	return components.JSendError{
		Status:  components.EnumJSendErrorStatus_Error().Value(),
		Message: msg,
	}
}
