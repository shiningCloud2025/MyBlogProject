package handleradmin

import (
	adpb "MyBlogProject/gen/api/admin/ad"
	dtoadmin "MyBlogProject/internal/dto/admin"
	"MyBlogProject/internal/errs"
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	srvadmin "MyBlogProject/internal/service/admin"
	"context"
	"time"

	"github.com/go-playground/validator/v10"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AdHandler struct {
	adpb.UnimplementedAdServiceServer
	Srv       srvadmin.AdService
	Validator *validator.Validate
}

func (ah *AdHandler) CreateAd(ctx context.Context, req *adpb.CreateAdRequest) (*adpb.AdResult, error) {
	// todo:这里一定要注意,主要是因为会有一个类型转换问题,会有空指针
	if req.AdStartTime == nil || req.AdEndTime == nil {
		return &adpb.AdResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "广告开始时间和结束时间必填",
			Data: nil,
		}, nil
	}
	dto := dtoadmin.CreateAdDTO{
		AdTitle:     req.AdTitle,
		AdPicture:   req.AdPicture,
		AdLink:      req.AdLink,
		AdStartTime: req.AdStartTime.AsTime(),
		AdEndTime:   req.AdEndTime.AsTime(),
	}
	// DTO 校验
	if err := ah.Validator.Struct(dto); err != nil {
		return &adpb.AdResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	if dto.AdEndTime.Before(dto.AdStartTime) {
		return &adpb.AdResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "广告结束时间不能早于开始时间",
			Data: nil,
		}, nil
	}

	deletedZero := int8(0)
	adModel := &modeladmin.Ad{
		AdTitle:     &dto.AdTitle,
		AdPicture:   &dto.AdPicture,
		AdLink:      &dto.AdLink,
		AdStartTime: &dto.AdStartTime,
		AdEndTime:   &dto.AdEndTime,
		Deleted:     &deletedZero, // 新增广告未删除
	}
	out, err := ah.Srv.CreateAd(ctx, adModel)
	if err != nil {
		return &adpb.AdResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	resp := &adpb.AdResult{
		Code: 200,
		Msg:  "success",
		Data: &adpb.Ad{
			AdId:        out.AdId,
			AdTitle:     derefString(out.AdTitle),
			AdPicture:   derefString(out.AdPicture),
			AdLink:      derefString(out.AdLink),
			AdStartTime: toTimestamp(out.AdStartTime),
			AdEndTime:   toTimestamp(out.AdEndTime),
		},
	}
	return resp, nil

}

func (ah *AdHandler) UpdateAd(ctx context.Context, req *adpb.UpdateAdRequest) (*adpb.AdResult, error) {
	if req.AdStartTime == nil || req.AdEndTime == nil {
		return &adpb.AdResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "广告开始时间和结束时间必填",
			Data: nil,
		}, nil
	}
	dto := dtoadmin.UpdateAdDTO{
		AdId:        req.AdId,
		AdTitle:     req.AdTitle,
		AdPicture:   req.AdPicture,
		AdLink:      req.AdLink,
		AdStartTime: req.AdStartTime.AsTime(),
		AdEndTime:   req.AdEndTime.AsTime(),
	}

	if err := ah.Validator.Struct(dto); err != nil {
		return &adpb.AdResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	if dto.AdEndTime.Before(dto.AdStartTime) {
		return &adpb.AdResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "广告结束时间不能早于开始时间",
			Data: nil,
		}, nil
	}

	adModel := &modeladmin.Ad{
		AdId:        req.AdId,
		AdTitle:     &dto.AdTitle,
		AdPicture:   &dto.AdPicture,
		AdLink:      &dto.AdLink,
		AdStartTime: &dto.AdStartTime,
		AdEndTime:   &dto.AdEndTime,
	}
	out, err := ah.Srv.UpdateAd(ctx, adModel)
	if err != nil {
		return &adpb.AdResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	resp := &adpb.AdResult{
		Code: 200,
		Msg:  "success",
		Data: &adpb.Ad{
			AdId:        out.AdId,
			AdTitle:     derefString(out.AdTitle),
			AdPicture:   derefString(out.AdPicture),
			AdLink:      derefString(out.AdLink),
			AdStartTime: toTimestamp(out.AdStartTime),
			AdEndTime:   toTimestamp(out.AdEndTime),
		},
	}
	return resp, nil

}

func (ah *AdHandler) DeleteAd(ctx context.Context, req *adpb.DeleteAdRequest) (*adpb.AdResult, error) {
	if req.AdId <= 0 {
		return &adpb.AdResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "adId 必须大于 0",
			Data: nil,
		}, nil
	}

	var deleted int8 = 1
	adModel := &modeladmin.Ad{
		AdId:    req.AdId,
		Deleted: &deleted,
	}

	_, err := ah.Srv.UpdateAd(ctx, adModel)
	if err != nil {
		return &adpb.AdResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &adpb.AdResult{
		Code: 200,
		Msg:  "success",
		Data: &adpb.Ad{
			AdId: req.AdId,
		},
	}, nil
}

func (ah *AdHandler) FindAdById(ctx context.Context, req *adpb.FindAdByIdRequest) (*adpb.AdResult, error) {
	if req.AdId <= 0 {
		return &adpb.AdResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "adId 必须大于 0",
			Data: nil,
		}, nil
	}

	out, err := ah.Srv.FindAdByID(ctx, req.AdId)
	if err != nil {
		return &adpb.AdResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	if out == nil {
		return &adpb.AdResult{
			Code: int32(errs.ParamError.Code),
			Msg:  errs.ParamError.Msg,
			Data: nil,
		}, nil
	}
	resp := &adpb.AdResult{
		Code: 200,
		Msg:  "success",
		Data: &adpb.Ad{
			AdId:        out.AdId,
			AdTitle:     derefString(out.AdTitle),
			AdPicture:   derefString(out.AdPicture),
			AdLink:      derefString(out.AdLink),
			AdStartTime: toTimestamp(out.AdStartTime),
			AdEndTime:   toTimestamp(out.AdEndTime),
		},
	}
	return resp, nil
}

func (ah *AdHandler) ListAd(ctx context.Context, req *adpb.ListAdRequest) (*adpb.ListAdResult, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	var startPtr, endPtr *time.Time
	if req.AdStartTime != nil {
		t := req.AdStartTime.AsTime()
		startPtr = &t
	}
	if req.AdEndTime != nil {
		t := req.AdEndTime.AsTime()
		endPtr = &t
	}

	// 直接把标题原样传给 repo，repo 里已经有 AdTitle 为空就不加 where 的判断
	repoReq := &repoadmin.ListAdPageRequest{
		CommonPageRequest: modeladmin.CommonPageRequest{
			Page:     int(page),
			PageSize: int(pageSize),
		},
		AdTitle:     req.AdTitle,
		AdStartTime: startPtr,
		AdEndTime:   endPtr,
	}

	pageData, err := ah.Srv.ListAd(ctx, repoReq)
	if err != nil {
		return &adpb.ListAdResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	ads := make([]*adpb.Ad, 0, len(pageData.Data))
	for _, m := range pageData.Data {
		ads = append(ads, &adpb.Ad{
			AdId:        m.AdId,
			AdTitle:     derefString(m.AdTitle),
			AdPicture:   derefString(m.AdPicture),
			AdLink:      derefString(m.AdLink),
			AdStartTime: toTimestamp(m.AdStartTime),
			AdEndTime:   toTimestamp(m.AdEndTime),
		})
	}

	return &adpb.ListAdResult{
		Code: 200,
		Msg:  "success",
		Data: &adpb.AdPage{
			Data:      ads,
			Total:     pageData.Total,
			PageSize:  int32(pageData.PageSize),
			TotalPage: pageData.TotalPage,
			Page:      int32(pageData.Page),
		},
	}, nil
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func toTimestamp(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

func NewAdHandler(srv srvadmin.AdService) *AdHandler {
	return &AdHandler{
		Srv:       srv,
		Validator: validator.New(),
	}
}
