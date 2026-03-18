package srvuser

import (
	modeladmin "MyBlogProject/internal/model/admin"
	modeluser "MyBlogProject/internal/model/user"
	repouser "MyBlogProject/internal/repo/user"
	"context"
)

type UserLoginRecordService interface {
	CreateUserLoginRecord(ctx context.Context, record *modeluser.UserLoginRecord) (*modeluser.UserLoginRecord, error)
	FindById(ctx context.Context, id int64) (*modeluser.UserLoginRecord, error)
	ListUserLoginRecord(ctx context.Context, request repouser.ListUserLoginRecordRequest) (*modeladmin.CommonPageResponse[modeluser.UserLoginRecord], error)
}

type userLoginRecordService struct {
	repo repouser.UserLoginRecordRepository
}

func (userLoginRecordService *userLoginRecordService) CreateUserLoginRecord(ctx context.Context, record *modeluser.UserLoginRecord) (*modeluser.UserLoginRecord, error) {
	return userLoginRecordService.repo.CreateUserLoginRecord(ctx, record)
}

func (userLoginRecordService *userLoginRecordService) FindById(ctx context.Context, id int64) (*modeluser.UserLoginRecord, error) {
	return userLoginRecordService.repo.FindById(ctx, id)
}

func (userLoginRecordService *userLoginRecordService) ListUserLoginRecord(ctx context.Context, request repouser.ListUserLoginRecordRequest) (*modeladmin.CommonPageResponse[modeluser.UserLoginRecord], error) {
	return userLoginRecordService.repo.ListUserLoginRecord(ctx, request)
}

func NewUserLoginRecordService(repo repouser.UserLoginRecordRepository) UserLoginRecordService {
	return &userLoginRecordService{repo: repo}
}
