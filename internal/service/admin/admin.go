package srvadmin

import (
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	"context"
)

type AdminService interface {
	CreateAdmin(ctx context.Context, admin *modeladmin.Admin) (*modeladmin.Admin, error)
	UpdateAdmin(ctx context.Context, admin *modeladmin.Admin) (*modeladmin.Admin, error)
	FindAdminByID(ctx context.Context, id int64) (*modeladmin.Admin, error)
	FindAdminByAccount(ctx context.Context, account string) (*modeladmin.Admin, error)
	FindAdminByEmail(ctx context.Context, email string) (*modeladmin.Admin, error)
	FindAdminByPhone(ctx context.Context, phone string) (*modeladmin.Admin, error)
}

type adminService struct {
	repo repoadmin.AdminRepository
}

func (adminService *adminService) CreateAdmin(ctx context.Context, admin *modeladmin.Admin) (*modeladmin.Admin, error) {
	return adminService.repo.CreateUser(ctx, admin)
}

func (adminService *adminService) UpdateAdmin(ctx context.Context, admin *modeladmin.Admin) (*modeladmin.Admin, error) {
	return adminService.repo.UpdateUser(ctx, admin)
}

func (adminService *adminService) FindAdminByID(ctx context.Context, id int64) (*modeladmin.Admin, error) {
	return adminService.repo.FindAdminById(ctx, id)
}

func (adminService *adminService) FindAdminByAccount(ctx context.Context, account string) (*modeladmin.Admin, error) {
	return adminService.repo.FindAdminByAccount(ctx, account)
}

func (adminService *adminService) FindAdminByEmail(ctx context.Context, email string) (*modeladmin.Admin, error) {
	return adminService.repo.FindAdminByEmail(ctx, email)
}

func (adminService *adminService) FindAdminByPhone(ctx context.Context, phone string) (*modeladmin.Admin, error) {
	return adminService.repo.FindAdminByPhone(ctx, phone)
}

func NewAdminService(repo repoadmin.AdminRepository) AdminService {
	return &adminService{repo: repo}
}
