package handleradmin

import (
	repoadmin "MyBlogProject/internal/repo/admin"
	"context"

	article_categorypb "MyBlogProject/gen/api/admin/articlecategory"
	dtoadmin "MyBlogProject/internal/dto/admin"
	"MyBlogProject/internal/errs"
	modeladmin "MyBlogProject/internal/model/admin"
	srvadmin "MyBlogProject/internal/service/admin"

	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ArticleCategoryHandler struct {
	article_categorypb.UnimplementedArticleCategoryServiceServer
	srv       srvadmin.ArticleCategoryService
	validator *validator.Validate
}

func (h *ArticleCategoryHandler) CreateArticleCategory(ctx context.Context, req *article_categorypb.CreateArticleCategoryRequest) (*article_categorypb.ArticleCategoryResult, error) {
	dto := dtoadmin.CreateArticleCategoryDTO{
		ArticleCategoryName:      req.ArticleCategoryName,
		ArticleCategoryIntroduce: req.ArticleCategoryIntroduce,
	}

	if err := h.validator.Struct(dto); err != nil {
		return &article_categorypb.ArticleCategoryResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	model := &modeladmin.ArticleCategory{
		ArticleCategoryName:      &dto.ArticleCategoryName,
		ArticleCategoryIntroduce: &dto.ArticleCategoryIntroduce,
	}

	out, err := h.srv.CreateArticleCategory(ctx, model)
	if err != nil {
		return &article_categorypb.ArticleCategoryResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &article_categorypb.ArticleCategoryResult{
		Code: 200,
		Msg:  "success",
		Data: &article_categorypb.ArticleCategory{
			ArticleCategoryId:        out.ArticleCategoryId.Hex(),
			ArticleCategoryName:      derefString(out.ArticleCategoryName),
			ArticleCategoryIntroduce: derefString(out.ArticleCategoryIntroduce),
		},
	}, nil
}

func (h *ArticleCategoryHandler) UpdateArticleCategory(ctx context.Context, req *article_categorypb.UpdateArticleCategoryRequest) (*article_categorypb.ArticleCategoryResult, error) {
	dto := dtoadmin.UpdateArticleCategoryDTO{
		ArticleCategoryId:        req.ArticleCategoryId,
		ArticleCategoryName:      req.ArticleCategoryName,
		ArticleCategoryIntroduce: req.ArticleCategoryIntroduce,
	}

	if err := h.validator.Struct(dto); err != nil {
		return &article_categorypb.ArticleCategoryResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	oid, err := primitive.ObjectIDFromHex(dto.ArticleCategoryId)
	if err != nil {
		return &article_categorypb.ArticleCategoryResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleCategoryId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	model := &modeladmin.ArticleCategory{
		ArticleCategoryId:        oid,
		ArticleCategoryName:      &dto.ArticleCategoryName,
		ArticleCategoryIntroduce: &dto.ArticleCategoryIntroduce,
	}

	out, err := h.srv.UpdateArticleCategory(ctx, model)
	if err != nil {
		return &article_categorypb.ArticleCategoryResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &article_categorypb.ArticleCategoryResult{
		Code: 200,
		Msg:  "success",
		Data: &article_categorypb.ArticleCategory{
			ArticleCategoryId:        out.ArticleCategoryId.Hex(),
			ArticleCategoryName:      derefString(out.ArticleCategoryName),
			ArticleCategoryIntroduce: derefString(out.ArticleCategoryIntroduce),
		},
	}, nil
}

func (h *ArticleCategoryHandler) FindArticleCategoryById(ctx context.Context, req *article_categorypb.FindArticleCategoryByIdRequest) (*article_categorypb.ArticleCategoryResult, error) {
	if req.ArticleCategoryId == "" || len(req.ArticleCategoryId) != 24 {
		return &article_categorypb.ArticleCategoryResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleCategoryId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}

	oid, err := primitive.ObjectIDFromHex(req.ArticleCategoryId)
	if err != nil {
		return &article_categorypb.ArticleCategoryResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleCategoryId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	out, err := h.srv.FindById(ctx, oid)
	if err != nil {
		return &article_categorypb.ArticleCategoryResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	if out == nil {
		return &article_categorypb.ArticleCategoryResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "文章分类不存在",
			Data: nil,
		}, nil
	}

	return &article_categorypb.ArticleCategoryResult{
		Code: 200,
		Msg:  "success",
		Data: &article_categorypb.ArticleCategory{
			ArticleCategoryId:        out.ArticleCategoryId.Hex(),
			ArticleCategoryName:      derefString(out.ArticleCategoryName),
			ArticleCategoryIntroduce: derefString(out.ArticleCategoryIntroduce),
		},
	}, nil
}

func (h *ArticleCategoryHandler) ListArticleCategory(ctx context.Context, req *article_categorypb.ListArticleCategoryRequest) (*article_categorypb.ListArticleCategoryResult, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	repoReq := &repoadmin.ListArticleCategoryRequest{
		CommonPageRequest: modeladmin.CommonPageRequest{
			Page:     int(page),
			PageSize: int(pageSize),
		},
		ArticleCategoryName:      req.ArticleCategoryName,
		ArticleCategoryIntroduce: req.ArticleCategoryIntroduce,
	}

	pageData, err := h.srv.ListArticleCategory(ctx, repoReq)
	if err != nil {
		return &article_categorypb.ListArticleCategoryResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	list := make([]*article_categorypb.ArticleCategory, 0, len(pageData.Data))
	for _, m := range pageData.Data {
		list = append(list, &article_categorypb.ArticleCategory{
			ArticleCategoryId:        m.ArticleCategoryId.Hex(),
			ArticleCategoryName:      derefString(m.ArticleCategoryName),
			ArticleCategoryIntroduce: derefString(m.ArticleCategoryIntroduce),
		})
	}

	return &article_categorypb.ListArticleCategoryResult{
		Code: 200,
		Msg:  "success",
		Data: &article_categorypb.ArticleCategoryPage{
			Data:      list,
			Total:     pageData.Total,
			PageSize:  int32(pageData.PageSize),
			TotalPage: pageData.TotalPage,
			Page:      int32(pageData.Page),
		},
	}, nil
}

func NewArticleCategoryHandler(srv srvadmin.ArticleCategoryService) *ArticleCategoryHandler {
	return &ArticleCategoryHandler{
		srv:       srv,
		validator: validator.New(),
	}
}
