package repoadmin

import (
	modeladmin "MyBlogProject/internal/model/admin"
	"context"

	"gorm.io/gorm"
)

type AdminRepository interface {
	CreateUser(ctx context.Context, admin *modeladmin.Admin) (*modeladmin.Admin, error)
	UpdateUser(ctx context.Context, admin *modeladmin.Admin) (*modeladmin.Admin, error)
	FindAdminById(ctx context.Context, id int64) (*modeladmin.Admin, error)
	FindAdminByAccount(ctx context.Context, account string) (*modeladmin.Admin, error)
	FindAdminByEmail(ctx context.Context, email string) (*modeladmin.Admin, error)
	FindAdminByPhone(ctx context.Context, phone string) (*modeladmin.Admin, error)
}

type adminRepo struct {
	db *gorm.DB
}

func (adminRepo *adminRepo) CreateUser(ctx context.Context, admin *modeladmin.Admin) (*modeladmin.Admin, error) {
	if err := adminRepo.db.WithContext(ctx).Create(admin).Error; err != nil {
		return nil, err
	}
	return admin, nil
}

func (adminRepo *adminRepo) UpdateUser(ctx context.Context, admin *modeladmin.Admin) (*modeladmin.Admin, error) {
	// 仅仅修改要传的,所以用updates
	if err := adminRepo.db.WithContext(ctx).Model(admin).Updates(admin).Error; err != nil {
		return nil, err
	}
	return admin, nil

}

func (adminRepo *adminRepo) FindAdminById(ctx context.Context, id int64) (*modeladmin.Admin, error) {
	var admin modeladmin.Admin
	if err := adminRepo.db.WithContext(ctx).First(&admin, id).Error; err != nil {
		return nil, err
	}
	return &admin, nil
}

func (adminRepo *adminRepo) FindAdminByEmail(ctx context.Context, email string) (*modeladmin.Admin, error) {
	var admin modeladmin.Admin
	condition := modeladmin.Admin{AdminEmail: &email}
	if err := adminRepo.db.WithContext(ctx).Where(&condition).First(&admin).Error; err != nil {
		return nil, err
	}
	return &admin, nil

}

func (adminRepo *adminRepo) FindAdminByPhone(ctx context.Context, phone string) (*modeladmin.Admin, error) {
	var admin modeladmin.Admin
	condition := modeladmin.Admin{AdminPhone: &phone}
	if err := adminRepo.db.WithContext(ctx).Where(&condition).First(&admin).Error; err != nil {
		return nil, err
	}
	return &admin, nil

}

func (adminRepo *adminRepo) FindAdminByAccount(ctx context.Context, account string) (*modeladmin.Admin, error) {
	var admin modeladmin.Admin
	condition := modeladmin.Admin{AdminAccount: &account}
	if err := adminRepo.db.WithContext(ctx).Where(&condition).First(&admin).Error; err != nil {
		return nil, err
	}
	return &admin, nil
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepo{db: db}
}
