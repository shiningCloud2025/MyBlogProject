package repouser

import (
	modeladmin "MyBlogProject/internal/model/admin"
	modeluser "MyBlogProject/internal/model/user"
	"context"

	"gorm.io/gorm"
)

type ListUser struct {
	modeladmin.CommonPageRequest
	UserPhone string `form:"userPhone" json:"userPhone"`
	UserEmail string `form:"userEmail" json:"userEmail"`
}

type UserRepository interface {
	CreateUser(ctx context.Context, user *modeluser.User) (*modeluser.User, error)
	UpdateUser(ctx context.Context, user *modeluser.User) (*modeluser.User, error)
	DeleteUser(ctx context.Context, id int64) error
	FindById(ctx context.Context, id int64) (*modeluser.User, error)
	FindByAccount(ctx context.Context, account string) (*modeluser.User, error)
	FindByEmail(ctx context.Context, email string) (*modeluser.User, error)
	FindByPhone(ctx context.Context, phone string) (*modeluser.User, error)
	ListUser(ctx context.Context, listUser *ListUser) (*modeladmin.CommonPageResponse[modeluser.User], error)
}

type userRepo struct {
	db *gorm.DB
}

func (userRepo *userRepo) CreateUser(ctx context.Context, user *modeluser.User) (*modeluser.User, error) {
	if err := userRepo.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (userRepo *userRepo) UpdateUser(ctx context.Context, user *modeluser.User) (*modeluser.User, error) {
	if err := userRepo.db.WithContext(ctx).Model(user).Updates(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (userRepo *userRepo) DeleteUser(ctx context.Context, id int64) error {
	return userRepo.db.WithContext(ctx).Model(&modeluser.User{}).Where("user_id = ?", id).Update("user_isActive", 1).Error
}

func (userRepo *userRepo) FindById(ctx context.Context, id int64) (*modeluser.User, error) {
	var u modeluser.User
	if err := userRepo.db.WithContext(ctx).First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (userRepo *userRepo) FindByAccount(ctx context.Context, account string) (*modeluser.User, error) {
	var u modeluser.User
	condition := modeluser.User{UserAccount: &account}
	if err := userRepo.db.WithContext(ctx).First(&u, condition).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (userRepo *userRepo) FindByEmail(ctx context.Context, email string) (*modeluser.User, error) {
	var u modeluser.User
	condition := modeluser.User{UserEmail: &email}
	if err := userRepo.db.WithContext(ctx).First(&u, condition).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (userRepo *userRepo) FindByPhone(ctx context.Context, phone string) (*modeluser.User, error) {
	var u modeluser.User
	condition := modeluser.User{UserPhone: &phone}
	if err := userRepo.db.WithContext(ctx).First(&u, condition).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (userRepo *userRepo) ListUser(ctx context.Context, request *ListUser) (*modeladmin.CommonPageResponse[modeluser.User], error) {
	var u modeluser.User
	db := userRepo.db.WithContext(ctx).Model(&u)

	// 这个分页查询主要针对管理端,因此不需要按是否禁用查询
	if request.UserPhone != "" {
		db = db.Where("user_phone LIKE ?", request.UserPhone+"%")
	}
	if request.UserEmail != "" {
		db = db.Where("user_email LIKE ?", request.UserEmail+"%")
	}
	// 统计总条数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	// 给 service 层做兜底，不要写到 Paginate 里，下面计算会用到 pageSize
	page := request.Page
	if page <= 0 {
		page = 1
	}
	pageSize := request.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	var list []modeluser.User
	if err := db.Scopes(modeladmin.Paginate(page, pageSize)).Order("user_id DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	totalPage := (total + int64(pageSize) - 1) / int64(pageSize)

	resp := &modeladmin.CommonPageResponse[modeluser.User]{
		Data:      list,
		Total:     total,
		PageSize:  pageSize,
		TotalPage: totalPage,
		Page:      page,
	}
	return resp, nil
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepo{db: db}
}
