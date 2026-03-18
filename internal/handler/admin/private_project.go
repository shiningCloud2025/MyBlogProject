package handleradmin

import (
	private_projectpb "MyBlogProject/gen/api/admin/privateproject"
	dtoadmin "MyBlogProject/internal/dto/admin"
	"MyBlogProject/internal/errs"
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	srvadmin "MyBlogProject/internal/service/admin"
	"context"
	"time"

	"github.com/go-playground/validator/v10"
)

type PrivateProjectHandler struct {
	private_projectpb.UnimplementedPrivateProjectServiceServer
	srv       srvadmin.PrivateProjectService
	validator *validator.Validate
}

func (h *PrivateProjectHandler) CreatePrivateProject(ctx context.Context, req *private_projectpb.CreatePrivateProjectRequest) (*private_projectpb.PrivateProjectResult, error) {
	dto := dtoadmin.CreatePrivateProjectDTO{
		PrivateProjectName:       req.PrivateProjectName,
		PrivateProjectImg:        req.PrivateProjectImg,
		PrivateProjectIntroduce:  req.PrivateProjectIntroduce,
		PrivateProjectLink:       req.PrivateProjectLink,
		PrivateProjectGithub:     req.PrivateProjectGithub,
		PrivateProjectIsShow:     int8(req.PrivateProjectIsShow),
		PrivateProjectIsFinished: int8(req.PrivateProjectIsFinished),
	}

	if err := h.validator.Struct(dto); err != nil {
		return &private_projectpb.PrivateProjectResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	now := time.Now()
	var deleted int8 = 0

	model := &modeladmin.PrivateProject{
		PrivateProjectName:        &dto.PrivateProjectName,
		PrivateProjectImg:         &dto.PrivateProjectImg,
		PrivateProjectIntroduce:   &dto.PrivateProjectIntroduce,
		PrivateProjectLink:        &dto.PrivateProjectLink,
		PrivateProjectGithub:      &dto.PrivateProjectGithub,
		PrivateProjectIsShow:      &dto.PrivateProjectIsShow,
		PrivateProjectIsFinished:  &dto.PrivateProjectIsFinished,
		PrivateProjectCreatedTime: &now,
		Deleted:                   &deleted,
	}

	out, err := h.srv.CreatePrivateProject(ctx, model)
	if err != nil {
		return &private_projectpb.PrivateProjectResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	resp := &private_projectpb.PrivateProjectResult{
		Code: 200,
		Msg:  "success",
		Data: &private_projectpb.PrivateProject{
			PrivateProjectId:          out.PrivateProjectId,
			PrivateProjectName:        derefString(out.PrivateProjectName),
			PrivateProjectImg:         derefString(out.PrivateProjectImg),
			PrivateProjectIntroduce:   derefString(out.PrivateProjectIntroduce),
			PrivateProjectLink:        derefString(out.PrivateProjectLink),
			PrivateProjectGithub:      derefString(out.PrivateProjectGithub),
			PrivateProjectCreatedTime: toTimestamp(out.PrivateProjectCreatedTime),
			PrivateProjectIsShow:      int32(*out.PrivateProjectIsShow),
			PrivateProjectIsFinished:  int32(*out.PrivateProjectIsFinished),
		},
	}

	return resp, nil

}

func (h *PrivateProjectHandler) UpdatePrivateProject(ctx context.Context, req *private_projectpb.UpdatePrivateProjectRequest) (*private_projectpb.PrivateProjectResult, error) {
	dto := dtoadmin.UpdatePrivateProjectDTO{
		PrivateProjectId:         req.PrivateProjectId,
		PrivateProjectName:       req.PrivateProjectName,
		PrivateProjectImg:        req.PrivateProjectImg,
		PrivateProjectIntroduce:  req.PrivateProjectIntroduce,
		PrivateProjectLink:       req.PrivateProjectLink,
		PrivateProjectGithub:     req.PrivateProjectGithub,
		PrivateProjectIsShow:     int8(req.PrivateProjectIsShow),
		PrivateProjectIsFinished: int8(req.PrivateProjectIsFinished),
	}

	if err := h.validator.Struct(dto); err != nil {
		return &private_projectpb.PrivateProjectResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	model := &modeladmin.PrivateProject{
		PrivateProjectId:         dto.PrivateProjectId,
		PrivateProjectName:       &dto.PrivateProjectName,
		PrivateProjectImg:        &dto.PrivateProjectImg,
		PrivateProjectIntroduce:  &dto.PrivateProjectIntroduce,
		PrivateProjectLink:       &dto.PrivateProjectLink,
		PrivateProjectGithub:     &dto.PrivateProjectGithub,
		PrivateProjectIsShow:     &dto.PrivateProjectIsShow,
		PrivateProjectIsFinished: &dto.PrivateProjectIsFinished,
	}

	out, err := h.srv.UpdatePrivateProject(ctx, model)
	if err != nil {
		return &private_projectpb.PrivateProjectResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	resp := &private_projectpb.PrivateProjectResult{
		Code: 200,
		Msg:  "success",
		Data: &private_projectpb.PrivateProject{
			PrivateProjectId:          out.PrivateProjectId,
			PrivateProjectName:        *out.PrivateProjectName,
			PrivateProjectImg:         *out.PrivateProjectImg,
			PrivateProjectIntroduce:   derefString(out.PrivateProjectIntroduce),
			PrivateProjectLink:        *out.PrivateProjectLink,
			PrivateProjectGithub:      *out.PrivateProjectGithub,
			PrivateProjectIsShow:      int32(*out.PrivateProjectIsShow),
			PrivateProjectIsFinished:  int32(*out.PrivateProjectIsFinished),
			PrivateProjectCreatedTime: toTimestamp(out.PrivateProjectCreatedTime),
		},
	}
	return resp, nil
}

func (h *PrivateProjectHandler) DeletePrivateProject(ctx context.Context, req *private_projectpb.DeletePrivateProjectRequest) (*private_projectpb.PrivateProjectResult, error) {
	if req.PrivateProjectId <= 0 {
		return &private_projectpb.PrivateProjectResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "privateProjectId 必须大于 0",
			Data: nil,
		}, nil
	}

	if err := h.srv.DeletePrivateProject(ctx, req.PrivateProjectId); err != nil {
		return &private_projectpb.PrivateProjectResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &private_projectpb.PrivateProjectResult{
		Code: 200,
		Msg:  "success",
		Data: nil,
	}, nil
}

func (h *PrivateProjectHandler) FindPrivateProjectById(ctx context.Context, req *private_projectpb.FindPrivateProjectByIdRequest) (*private_projectpb.PrivateProjectResult, error) {
	if req.PrivateProjectId <= 0 {
		return &private_projectpb.PrivateProjectResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "privateProjectId 必须大于 0",
			Data: nil,
		}, nil
	}

	out, err := h.srv.FindPrivateProjectById(ctx, req.PrivateProjectId)
	if err != nil {
		return &private_projectpb.PrivateProjectResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	if out == nil {
		return &private_projectpb.PrivateProjectResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "私有项目不存在",
			Data: nil,
		}, nil
	}

	resp := &private_projectpb.PrivateProjectResult{
		Code: 200,
		Msg:  "success",
		Data: &private_projectpb.PrivateProject{
			PrivateProjectId:          out.PrivateProjectId,
			PrivateProjectName:        *out.PrivateProjectName,
			PrivateProjectImg:         *out.PrivateProjectImg,
			PrivateProjectIntroduce:   derefString(out.PrivateProjectIntroduce),
			PrivateProjectLink:        *out.PrivateProjectLink,
			PrivateProjectGithub:      *out.PrivateProjectGithub,
			PrivateProjectIsShow:      int32(*out.PrivateProjectIsShow),
			PrivateProjectIsFinished:  int32(*out.PrivateProjectIsFinished),
			PrivateProjectCreatedTime: toTimestamp(out.PrivateProjectCreatedTime),
		},
	}
	return resp, nil
}

func (h *PrivateProjectHandler) ListPrivateProject(ctx context.Context, req *private_projectpb.ListPrivateProjectRequest) (*private_projectpb.ListPrivateProjectResult, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	repoReq := &repoadmin.ListPrivateProjectRequest{
		CommonPageRequest: modeladmin.CommonPageRequest{
			Page:     int(page),
			PageSize: int(pageSize),
		},
		PrivateProjectName:       req.PrivateProjectName,
		PrivateProjectIsFinished: int8(req.PrivateProjectIsFinished),
		PrivateProjectIsShow:     int8(req.PrivateProjectIsShow),
	}

	pageData, err := h.srv.ListPrivateProject(ctx, repoReq)
	if err != nil {
		return &private_projectpb.ListPrivateProjectResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	list := make([]*private_projectpb.PrivateProject, 0, len(pageData.Data))
	for _, m := range pageData.Data {
		pm := &private_projectpb.PrivateProject{
			PrivateProjectId:          m.PrivateProjectId,
			PrivateProjectName:        *m.PrivateProjectName,
			PrivateProjectImg:         *m.PrivateProjectImg,
			PrivateProjectIntroduce:   derefString(m.PrivateProjectIntroduce),
			PrivateProjectLink:        *m.PrivateProjectLink,
			PrivateProjectGithub:      *m.PrivateProjectGithub,
			PrivateProjectIsShow:      int32(*m.PrivateProjectIsShow),
			PrivateProjectIsFinished:  int32(*m.PrivateProjectIsFinished),
			PrivateProjectCreatedTime: toTimestamp(m.PrivateProjectCreatedTime),
		}
		list = append(list, pm)
	}

	return &private_projectpb.ListPrivateProjectResult{
		Code: 200,
		Msg:  "success",
		Data: &private_projectpb.PrivateProjectPage{
			Data:      list,
			Total:     pageData.Total,
			PageSize:  int32(pageData.PageSize),
			TotalPage: pageData.TotalPage,
			Page:      int32(pageData.Page),
		},
	}, nil
}

func NewPrivateProjectHandler(srv srvadmin.PrivateProjectService) *PrivateProjectHandler {
	return &PrivateProjectHandler{
		srv:       srv,
		validator: validator.New(),
	}
}
