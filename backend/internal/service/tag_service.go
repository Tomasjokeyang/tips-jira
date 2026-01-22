package service

import (
	"tips-jira/internal/model"
	"tips-jira/internal/repository"
)

type TagService struct {
	repo *repository.TagRepository
}

func NewTagService(repo *repository.TagRepository) *TagService {
	return &TagService{repo: repo}
}

func (s *TagService) CreateTag(tag *model.Tag) error {
	return s.repo.Create(tag)
}

func (s *TagService) GetTags() ([]model.Tag, error) {
	return s.repo.FindAll()
}

func (s *TagService) DeleteTag(id uint) error {
	return s.repo.Delete(id)
}
