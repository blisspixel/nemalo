package app

import (
	"context"

	"github.com/blisspixel/nemalo/internal/library"
)

func (s Service) ImportNotes(ctx context.Context, req library.NotesImportRequest) (library.NotesImportResult, error) {
	return library.ImportNotes(ctx, req)
}

func (s Service) ListNotes(ctx context.Context, notesPath, libraryDir string) (library.NotesListResult, error) {
	return library.ListNotes(ctx, notesPath, libraryDir)
}

func (s Service) RemoveNotesBatch(ctx context.Context, notesPath, libraryDir, batchID string) (library.NotesRemoveResult, error) {
	return library.RemoveNotesBatch(ctx, notesPath, libraryDir, batchID)
}
