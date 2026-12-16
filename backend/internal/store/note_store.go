package store

import (
	"slices"
	"strings"
	"sync"
	"time"

	"notes-api/internal/model"
)

type NoteStore struct {
	mu     sync.Mutex
	notes  []model.Note
	lastID int
}

func New() *NoteStore {
	return &NoteStore{}
}

func (s *NoteStore) Create(in model.NoteInput) model.Note {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.lastID++
	now := time.Now().UTC()
	note := model.Note{
		ID:        s.lastID,
		Title:     in.Title,
		Content:   in.Content,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.notes = slices.Insert(s.notes, 0, note)
	return note
}

func (s *NoteStore) List(query string) []model.Note {
	s.mu.Lock()
	defer s.mu.Unlock()

	query = strings.ToLower(query)
	result := []model.Note{} // not nil, so JSON is [] instead of null

	for _, n := range s.notes {
		if strings.Contains(strings.ToLower(n.Title), query) ||
			strings.Contains(strings.ToLower(n.Content), query) {
			result = append(result, n)
		}
	}
	return result
}

func (s *NoteStore) Get(id int) (model.Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.index(id)
	if i == -1 {
		return model.Note{}, false
	}
	return s.notes[i], true
}

func (s *NoteStore) Update(id int, in model.NoteInput) (model.Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.index(id)
	if i == -1 {
		return model.Note{}, false
	}
	note := s.notes[i]
	note.Title = in.Title
	note.Content = in.Content
	note.UpdatedAt = time.Now().UTC()

	// move to the front
	s.notes = slices.Delete(s.notes, i, i+1)
	s.notes = slices.Insert(s.notes, 0, note)
	return note, true
}

func (s *NoteStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.index(id)
	if i == -1 {
		return false
	}
	s.notes = slices.Delete(s.notes, i, i+1)
	return true
}

func (s *NoteStore) index(id int) int {
	return slices.IndexFunc(s.notes, func(n model.Note) bool { return n.ID == id })
}
