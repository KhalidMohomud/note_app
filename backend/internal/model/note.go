package model

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxTitle   = 100
	maxContent = 10000
)

type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NoteInput struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (in *NoteInput) Validate() error {
	in.Title = strings.TrimSpace(in.Title)

	if in.Title == "" {
		return errors.New("title is required")
	}
	if utf8.RuneCountInString(in.Title) > maxTitle {
		return errors.New("title is too long")
	}
	if utf8.RuneCountInString(in.Content) > maxContent {
		return errors.New("content is too long")
	}
	return nil
}
