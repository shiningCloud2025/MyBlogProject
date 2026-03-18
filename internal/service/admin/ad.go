package srvadmin

import (
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	"context"
)

type AdService interface {
	CreateAd(ctx context.Context, ad *modeladmin.Ad) (*modeladmin.Ad, error)
	UpdateAd(ctx context.Context, ad *modeladmin.Ad) (*modeladmin.Ad, error)
	FindAdByID(ctx context.Context, id int64) (*modeladmin.Ad, error)
	ListAd(ctx context.Context, request *repoadmin.ListAdPageRequest) (*modeladmin.CommonPageResponse[modeladmin.Ad], error)
}

type adService struct {
	repo repoadmin.AdRepository
}

func (adService *adService) CreateAd(ctx context.Context, ad *modeladmin.Ad) (*modeladmin.Ad, error) {
	return adService.repo.CreateAd(ctx, ad)
}

func (adService *adService) UpdateAd(ctx context.Context, ad *modeladmin.Ad) (*modeladmin.Ad, error) {
	return adService.repo.UpdateAd(ctx, ad)
}

func (adService *adService) FindAdByID(ctx context.Context, id int64) (*modeladmin.Ad, error) {
	return adService.repo.FindAdById(ctx, id)
}

func (adService *adService) ListAd(ctx context.Context, request *repoadmin.ListAdPageRequest) (*modeladmin.CommonPageResponse[modeladmin.Ad], error) {
	return adService.repo.ListAd(ctx, request)
}

func NewAdService(repo repoadmin.AdRepository) AdService {
	return &adService{repo: repo}
}
