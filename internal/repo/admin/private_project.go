package repoadmin

import (
	modeladmin "MyBlogProject/internal/model/admin"
	"context"

	"gorm.io/gorm"
)

type ListPrivateProjectRequest struct {
	modeladmin.CommonPageRequest
	PrivateProjectName       string `form:"privateProjectName" json:"privateProjectName"`
	PrivateProjectIsFinished int8   `form:"privateProjectIsFinished" json:"privateProjectIsFinished"`
	PrivateProjectIsShow     int8   `form:"privateProjectIsShow" json:"privateProjectIsShow"`
}

type PrivateProjectRepository interface {
	CreatePrivateProject(ctx context.Context, privateProject *modeladmin.PrivateProject) (*modeladmin.PrivateProject, error)
	UpdatePrivateProject(ctx context.Context, privateProject *modeladmin.PrivateProject) (*modeladmin.PrivateProject, error)
	DeletePrivateProject(ctx context.Context, id int64) error
	FindPrivateProjectById(ctx context.Context, id int64) (*modeladmin.PrivateProject, error)
	ListPrivateProject(ctx context.Context, request *ListPrivateProjectRequest) (*modeladmin.CommonPageResponse[modeladmin.PrivateProject], error)
}

type privateProjectRepo struct {
	db *gorm.DB
}

func (privateProjectRepo *privateProjectRepo) CreatePrivateProject(ctx context.Context, privateProject *modeladmin.PrivateProject) (*modeladmin.PrivateProject, error) {
	if err := privateProjectRepo.db.WithContext(ctx).Create(privateProject).Error; err != nil {
		return nil, err
	}
	return privateProject, nil
}

func (privateProjectRepo *privateProjectRepo) UpdatePrivateProject(ctx context.Context, privateProject *modeladmin.PrivateProject) (*modeladmin.PrivateProject, error) {
	// 仅仅修改要传的,所以用updates
	if err := privateProjectRepo.db.WithContext(ctx).Model(privateProject).Updates(privateProject).Error; err != nil {
		return nil, err
	}
	return privateProject, nil
}

func (privateProjectRepo *privateProjectRepo) DeletePrivateProject(ctx context.Context, id int64) error {
	// 逻辑删除
	return privateProjectRepo.db.WithContext(ctx).Model(&modeladmin.PrivateProject{}).Where("privateProject_id = ?", id).Update("deleted", 1).Error
}

func (privateProjectRepo *privateProjectRepo) FindPrivateProjectById(ctx context.Context, id int64) (*modeladmin.PrivateProject, error) {
	var pp modeladmin.PrivateProject
	if err := privateProjectRepo.db.WithContext(ctx).Where("deleted=?", 0).First(&pp, id).Error; err != nil {
		return nil, err
	}
	return &pp, nil
}

func (privateProjectRepo *privateProjectRepo) ListPrivateProject(ctx context.Context, request *ListPrivateProjectRequest) (*modeladmin.CommonPageResponse[modeladmin.PrivateProject], error) {
	var pp modeladmin.PrivateProject
	db := privateProjectRepo.db.WithContext(ctx).Model(&pp).Where("deleted = ?", 0)

	if request.PrivateProjectName != "" {
		db = db.Where("privateProject_name LIKE ?", request.PrivateProjectName+"%")
	}
	if request.PrivateProjectIsFinished >= 0 {
		db = db.Where("privateProject_isFinished = ?", request.PrivateProjectIsFinished)
	}

	if request.PrivateProjectIsShow >= 0 {
		db = db.Where("privateProject_isShow = ?", request.PrivateProjectIsShow)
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

	var list []modeladmin.PrivateProject
	if err := db.Scopes(modeladmin.Paginate(page, pageSize)).Order("privateProject_id DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	totalPage := (total + int64(pageSize) - 1) / int64(pageSize)

	resp := &modeladmin.CommonPageResponse[modeladmin.PrivateProject]{
		Data:      list,
		Total:     total,
		PageSize:  pageSize,
		TotalPage: totalPage,
		Page:      page,
	}
	return resp, nil
}

func NewPrivateProjectRepository(db *gorm.DB) PrivateProjectRepository {
	return &privateProjectRepo{db: db}
}
