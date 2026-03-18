package srvuser

import (
	modeladmin "MyBlogProject/internal/model/admin"
	modeluser "MyBlogProject/internal/model/user"
	repouser "MyBlogProject/internal/repo/user"
	"context"
)

type UserService interface {
	CreateUser(ctx context.Context, user *modeluser.User) (*modeluser.User, error)
	UpdateUser(ctx context.Context, user *modeluser.User) (*modeluser.User, error)
	DeleteUser(ctx context.Context, id int64) error
	FindById(ctx context.Context, id int64) (*modeluser.User, error)
	FindByAccount(ctx context.Context, account string) (*modeluser.User, error)
	FindByEmail(ctx context.Context, email string) (*modeluser.User, error)
	FindByPhone(ctx context.Context, phone string) (*modeluser.User, error)
	ListUser(ctx context.Context, listUser *repouser.ListUser) (*modeladmin.CommonPageResponse[modeluser.User], error)
}

type userService struct {
	repo repouser.UserRepository
}

func (userService *userService) CreateUser(ctx context.Context, user *modeluser.User) (*modeluser.User, error) {
	return userService.repo.CreateUser(ctx, user)
}

func (userService *userService) UpdateUser(ctx context.Context, user *modeluser.User) (*modeluser.User, error) {
	return userService.repo.UpdateUser(ctx, user)
}

func (userService *userService) DeleteUser(ctx context.Context, id int64) error {
	return userService.repo.DeleteUser(ctx, id)
}

func (userService *userService) FindById(ctx context.Context, id int64) (*modeluser.User, error) {
	return userService.repo.FindById(ctx, id)
}

func (userService *userService) FindByAccount(ctx context.Context, account string) (*modeluser.User, error) {
	return userService.repo.FindByAccount(ctx, account)
}

func (userService *userService) FindByEmail(ctx context.Context, email string) (*modeluser.User, error) {
	return userService.repo.FindByEmail(ctx, email)
}

func (userService *userService) FindByPhone(ctx context.Context, phone string) (*modeluser.User, error) {
	return userService.repo.FindByPhone(ctx, phone)
}

func (userService *userService) ListUser(ctx context.Context, listUser *repouser.ListUser) (*modeladmin.CommonPageResponse[modeluser.User], error) {
	return userService.repo.ListUser(ctx, listUser)
}

func NewUserService(repo repouser.UserRepository) UserService {
	return &userService{repo: repo}
}
