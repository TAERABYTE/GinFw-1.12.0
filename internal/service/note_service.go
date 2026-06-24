package service

import (
	"errors"
	"fmt"

	"go-gin-clean-arch/internal/model"
	"go-gin-clean-arch/internal/repository"
)

type NoteService interface {
	CreateNote(title, content string, userID uint) (*model.Note, error)
	GetNoteByID(id uint) (*model.Note, error)
	GetAllNotes() ([]model.Note, error)
	GetNotesByUserID(userID uint) ([]model.Note, error)
	UpdateNote(id uint, title, content string, userID uint) (*model.Note, error)
	DeleteNote(id uint, userID uint) error
}

type noteService struct {
	noteRepo repository.NoteRepository
}

func NewNoteService(noteRepo repository.NoteRepository) NoteService {
	return &noteService{noteRepo: noteRepo}
}

func (s *noteService) CreateNote(title, content string, userID uint) (*model.Note, error) {
	note := &model.Note{
		Title:   title,
		Content: content,
		UserID:  userID,
	}

	if err := s.noteRepo.Create(note); err != nil {
		return nil, fmt.Errorf("failed to create note: %w", err)
	}

	return note, nil
}

func (s *noteService) GetNoteByID(id uint) (*model.Note, error) {
	note, err := s.noteRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("note not found")
	}
	return note, nil
}

func (s *noteService) GetAllNotes() ([]model.Note, error) {
	return s.noteRepo.GetAll()
}

func (s *noteService) GetNotesByUserID(userID uint) ([]model.Note, error) {
	return s.noteRepo.GetByUserID(userID)
}

func (s *noteService) UpdateNote(id uint, title, content string, userID uint) (*model.Note, error) {
	note, err := s.noteRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("note not found")
	}

	// Check ownership (admins can edit any, users can only edit their own)
	// This is handled in the handler level

	note.Title = title
	note.Content = content

	if err := s.noteRepo.Update(note); err != nil {
		return nil, fmt.Errorf("failed to update note: %w", err)
	}

	return note, nil
}

func (s *noteService) DeleteNote(id uint, userID uint) error {
	_, err := s.noteRepo.GetByID(id)
	if err != nil {
		return errors.New("note not found")
	}

	if err := s.noteRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete note: %w", err)
	}

	return nil
}
