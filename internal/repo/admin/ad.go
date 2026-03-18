package repoadmin

import (
	modeladmin "MyBlogProject/internal/model/admin"
	"context"
	"time"

	"gorm.io/gorm"
)

type ListAdPageRequest struct {
	modeladmin.CommonPageRequest
	AdTitle     string     `form:"adTitle" json:"adTitle"`
	AdStartTime *time.Time `form:"adStartTime" json:"adStartTime"`
	AdEndTime   *time.Time `form:"adEndTime" json:"adEndTime"`
}

type AdRepository interface {
	CreateAd(ctx context.Context, ad *modeladmin.Ad) (*modeladmin.Ad, error)
	UpdateAd(ctx context.Context, ad *modeladmin.Ad) (*modeladmin.Ad, error)
	FindAdById(ctx context.Context, id int64) (*modeladmin.Ad, error)
	ListAd(ctx context.Context, request *ListAdPageRequest) (*modeladmin.CommonPageResponse[modeladmin.Ad], error)
}

type adRepo struct {
	db *gorm.DB
}

func (adRepo *adRepo) CreateAd(ctx context.Context, ad *modeladmin.Ad) (*modeladmin.Ad, error) {
	if err := adRepo.db.WithContext(ctx).Create(ad).Error; err != nil {
		return nil, err
	}
	return ad, nil
}

func (adRepo *adRepo) UpdateAd(ctx context.Context, ad *modeladmin.Ad) (*modeladmin.Ad, error) {
	// 仅仅修改要传的,所以用updates
	if err := adRepo.db.WithContext(ctx).Model(ad).Updates(ad).Error; err != nil {
		return nil, err
	}
	return ad, nil
}

func (adRepo *adRepo) FindAdById(ctx context.Context, id int64) (*modeladmin.Ad, error) {
	var ad modeladmin.Ad
	if err := adRepo.db.WithContext(ctx).Where("deleted=?", 0).First(&ad, id).Error; err != nil {
		return nil, err
	}
	return &ad, nil
}

func (adRepo *adRepo) ListAd(ctx context.Context, request *ListAdPageRequest) (*modeladmin.CommonPageResponse[modeladmin.Ad], error) {
	var ad modeladmin.Ad
	db := adRepo.db.WithContext(ctx).Model(&ad).Where("deleted = ?", 0)

	// 条件过滤
	if request.AdTitle != "" {
		// 为了利用我的索引,我用的前缀匹配,全匹配和后匹配会导致索引失效!!!
		db = db.Where("ad_title LIKE ?", request.AdTitle+"%")
	}

	if request.AdStartTime != nil {
		db = db.Where("ad_startTime >= ?", *request.AdStartTime)
	}

	if request.AdEndTime != nil {
		db = db.Where("ad_endTime <= ?", *request.AdEndTime)
	}

	// 统计总条数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	// 给service层做兜底,另外要注意 不要写到Paginate!! 会有脏数据问题,因为下面计算会用到pageSize
	page := request.Page
	if page <= 0 {
		page = 1
	}
	pageSize := request.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	var ads []modeladmin.Ad
	if err := db.Scopes(modeladmin.Paginate(page, pageSize)).Order("ad_startTime DESC").Find(&ads).Error; err != nil {
		return nil, err
	}
	totalPage := (total + int64(pageSize) - 1) / int64(pageSize)

	resp := &modeladmin.CommonPageResponse[modeladmin.Ad]{
		Data:      ads,
		Total:     total,
		PageSize:  pageSize,
		TotalPage: totalPage,
		Page:      page,
	}

	return resp, nil

}

func NewAdRepository(db *gorm.DB) AdRepository {
	return &adRepo{db: db}
}
