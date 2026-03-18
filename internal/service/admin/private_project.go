package srvadmin

import (
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	"context"
)

type PrivateProjectService interface {
	CreatePrivateProject(ctx context.Context, privateProject *modeladmin.PrivateProject) (*modeladmin.PrivateProject, error)
	UpdatePrivateProject(ctx context.Context, privateProject *modeladmin.PrivateProject) (*modeladmin.PrivateProject, error)
	DeletePrivateProject(ctx context.Context, id int64) error
	FindPrivateProjectById(ctx context.Context, id int64) (*modeladmin.PrivateProject, error)
	ListPrivateProject(ctx context.Context, request *repoadmin.ListPrivateProjectRequest) (*modeladmin.CommonPageResponse[modeladmin.PrivateProject], error)
}

type privateProjectService struct {
	repo repoadmin.PrivateProjectRepository
}

func (privateProjectService *privateProjectService) CreatePrivateProject(ctx context.Context, privateProject *modeladmin.PrivateProject) (*modeladmin.PrivateProject, error) {
	return privateProjectService.repo.CreatePrivateProject(ctx, privateProject)
}

func (privateProjectService *privateProjectService) UpdatePrivateProject(ctx context.Context, privateProject *modeladmin.PrivateProject) (*modeladmin.PrivateProject, error) {
	return privateProjectService.repo.UpdatePrivateProject(ctx, privateProject)
}

func (privateProjectService *privateProjectService) DeletePrivateProject(ctx context.Context, id int64) error {
	return privateProjectService.repo.DeletePrivateProject(ctx, id)
}

func (privateProjectService *privateProjectService) FindPrivateProjectById(ctx context.Context, id int64) (*modeladmin.PrivateProject, error) {
	return privateProjectService.repo.FindPrivateProjectById(ctx, id)
}

func (privateProjectService *privateProjectService) ListPrivateProject(ctx context.Context, request *repoadmin.ListPrivateProjectRequest) (*modeladmin.CommonPageResponse[modeladmin.PrivateProject], error) {
	return privateProjectService.repo.ListPrivateProject(ctx, request)
}

func NewPrivateProjectService(repo repoadmin.PrivateProjectRepository) PrivateProjectService {
	return &privateProjectService{repo: repo}
}
