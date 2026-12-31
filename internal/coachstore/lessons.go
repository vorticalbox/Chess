package coachstore

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// GetLessonProgress returns the lesson_progress row for lessonID. A missing
// row is an error that db.IsNotFound matches. LessonProgress.ID is the
// lesson_id primary key.
func (s *Store) GetLessonProgress(ctx context.Context, lessonID string) (*LessonProgress, error) {
	ctx = s.Context(ctx)

	progress, err := model.Find[LessonProgress](ctx, lessonID)
	if err != nil {
		return nil, err
	}
	return &progress, nil
}

// SaveLessonProgress upserts progress by lesson_id. An insert leaves empty
// status and detail_json at the schema defaults. An update writes the
// supplied status, attempts, completed_at, and detail_json.
func (s *Store) SaveLessonProgress(ctx context.Context, progress *LessonProgress) error {
	if progress == nil {
		return errors.New("coachstore: lesson progress is nil")
	}
	if progress.ID == "" {
		return errors.New("coachstore: lesson_id is required")
	}

	ctx = s.Context(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := model.Find[LessonProgress](ctx, progress.ID)
		if db.IsNotFound(err) {
			return model.Create(ctx, progress)
		}
		if err != nil {
			return err
		}
		return model.Save(ctx, progress)
	})
}

// ListLessonProgress returns every lesson_progress row ordered by lesson_id.
func (s *Store) ListLessonProgress(ctx context.Context) ([]LessonProgress, error) {
	ctx = s.Context(ctx)

	return model.Query[LessonProgress]().OrderBy("lesson_id").Get(ctx)
}
