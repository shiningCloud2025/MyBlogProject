package handleruser

import (
	useradpb "MyBlogProject/gen/api/user/ad"
	"MyBlogProject/internal/errs"
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	srvadmin "MyBlogProject/internal/service/admin"
	"context"

	"github.com/go-playground/validator/v10"
)

type AdHandler struct {
	useradpb.UnimplementedAdServiceServer
	srv       srvadmin.AdService
	validator *validator.Validate
}

func (h *AdHandler) ListAd(ctx context.Context, req *useradpb.ListAdRequest) (*useradpb.ListAdResult, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	// 用户端只做分页，不暴露筛选条件，后面如果想加可以扩展 proto 再映射
	repoReq := &repoadmin.ListAdPageRequest{
		CommonPageRequest: modeladmin.CommonPageRequest{
			Page:     int(page),
			PageSize: int(pageSize),
		},
	}

	pageData, err := h.srv.ListAd(ctx, repoReq)
	if err != nil {
		return &useradpb.ListAdResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	list := make([]*useradpb.Ad, 0, len(pageData.Data))
	for _, m := range pageData.Data {
		list = append(list, &useradpb.Ad{
			AdId:        m.AdId,
			AdTitle:     derefString(m.AdTitle), // 复用 handleruser/article.go 里的工具函数
			AdPicture:   derefString(m.AdPicture),
			AdLink:      derefString(m.AdLink),
			AdStartTime: toTimestamp(m.AdStartTime),
			AdEndTime:   toTimestamp(m.AdEndTime),
		})
	}

	return &useradpb.ListAdResult{
		Code: 200,
		Msg:  "success",
		Data: &useradpb.AdPage{
			Data:      list,
			Total:     pageData.Total,
			PageSize:  int32(pageData.PageSize),
			TotalPage: pageData.TotalPage,
			Page:      int32(pageData.Page),
		},
	}, nil
}

func NewAdHandler(srv srvadmin.AdService) *AdHandler {
	return &AdHandler{
		srv:       srv,
		validator: validator.New(),
	}
}
