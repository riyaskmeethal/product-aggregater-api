package repository

import (
	"context"
	"errors"
	"log"
	"sync"

	"github.com/riyaskmeethal/product-aggregater-api/internal/dto"
)

type Repository struct {
	history sync.Map
}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) GetHistory(ctx context.Context) ([]dto.SearchHistory, error) {

	history := []dto.SearchHistory{}

	r.history.Range(
		func(key, value any) bool {
			switch v := value.(type) {
			case dto.SearchHistory:
				history = append(history, v)
			default:
				log.Println("product conversion failed")
			}
			if len(history) == 10 {
				return false
			}
			return true
		},
	)
	if len(history) == 0 {
		return nil, errors.New("no recent searchs found")
	}
	return history, nil

}

func (r *Repository) GetHistoryById(ctx context.Context, id string) (*dto.SearchHistory, error) {

	if product, ok := r.history.Load(id); ok {
		switch v := product.(type) {
		case dto.SearchHistory:
			return &v, nil
		default:
			return nil, errors.New("history conversion failed")
		}

	}
	return nil, errors.New("history couldn't find")
}

func (s *Repository) InsertHistory(ctx context.Context, history dto.SearchHistory) {

	s.history.Store(history.SearchID, history)

}
