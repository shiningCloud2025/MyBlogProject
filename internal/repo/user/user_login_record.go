package repouser

import (
	modeladmin "MyBlogProject/internal/model/admin"
	modeluser "MyBlogProject/internal/model/user"
	"context"
	"time"

	"gorm.io/gorm"
)

type ListUserLoginRecordRequest struct {
	modeladmin.CommonPageRequest
	UserLoginRecordUserId             int64      `form:"userLoginRecordUserId" json:"userLoginRecordUserId"`
	UserLoginRecordLoginTime          *time.Time `form:"userLoginRecordLoginTime" json:"userLoginRecordLoginTime"`
	UserLoginRecordLoginActualAddress string     `form:"userLoginRecordLoginActualAddress" json:"userLoginRecordLoginActualAddress"`
}

type UserLoginRecordRepository interface {
	CreateUserLoginRecord(ctx context.Context, userLoginRecord *modeluser.UserLoginRecord) (*modeluser.UserLoginRecord, error)
	FindById(ctx context.Context, id int64) (*modeluser.UserLoginRecord, error)
	ListUserLoginRecord(ctx context.Context, request ListUserLoginRecordRequest) (*modeladmin.CommonPageResponse[modeluser.UserLoginRecord], error)
}

type userLoginRecordRepo struct {
	db *gorm.DB
}

func (userLoginRecordRepo *userLoginRecordRepo) CreateUserLoginRecord(ctx context.Context, userLoginRecord *modeluser.UserLoginRecord) (*modeluser.UserLoginRecord, error) {
	if err := userLoginRecordRepo.db.WithContext(ctx).Create(userLoginRecord).Error; err != nil {
		return nil, err
	}
	return userLoginRecord, nil
}

func (userLoginRecordRepo *userLoginRecordRepo) FindById(ctx context.Context, id int64) (*modeluser.UserLoginRecord, error) {
	var record modeluser.UserLoginRecord
	if err := userLoginRecordRepo.db.WithContext(ctx).First(&record, id).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

func (userLoginRecordRepo *userLoginRecordRepo) ListUserLoginRecord(ctx context.Context, request ListUserLoginRecordRequest) (*modeladmin.CommonPageResponse[modeluser.UserLoginRecord], error) {
	var record modeluser.UserLoginRecord
	db := userLoginRecordRepo.db.WithContext(ctx).Model(&record)

	if request.UserLoginRecordUserId > 0 {
		db = db.Where("userLoginRecord_userId = ?", request.UserLoginRecordUserId)
	}
	if request.UserLoginRecordLoginTime != nil {
		db = db.Where("userLoginRecord_loginTime >= ?", *request.UserLoginRecordLoginTime)
	}
	if request.UserLoginRecordLoginActualAddress != "" {
		db = db.Where("userLoginRecord_loginActualAddress LIKE ?", request.UserLoginRecordLoginActualAddress+"%")
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	page := request.Page
	if page <= 0 {
		page = 1
	}
	pageSize := request.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	var list []modeluser.UserLoginRecord
	if err := db.Scopes(modeladmin.Paginate(page, pageSize)).Order("userLoginRecord_id DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	totalPage := (total + int64(pageSize) - 1) / int64(pageSize)

	resp := &modeladmin.CommonPageResponse[modeluser.UserLoginRecord]{
		Data:      list,
		Total:     total,
		PageSize:  pageSize,
		TotalPage: totalPage,
		Page:      page,
	}
	return resp, nil
}

func NewUserLoginRecordRepository(db *gorm.DB) UserLoginRecordRepository {
	return &userLoginRecordRepo{db: db}
}
