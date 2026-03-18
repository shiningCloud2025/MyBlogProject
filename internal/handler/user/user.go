package handleruser

import (
	userpb "MyBlogProject/gen/api/user/user"
	dtouser "MyBlogProject/internal/dto/user"
	"MyBlogProject/internal/errs"
	modeluser "MyBlogProject/internal/model/user"
	srvuser "MyBlogProject/internal/service/user"
	"MyBlogProject/pkg/email"
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	userpb.UnimplementedUserServiceServer
	srv       srvuser.UserService
	validator *validator.Validate
}

func (uh *UserHandler) RegisterUser(ctx context.Context, request *userpb.RegisterUserRequest) (*userpb.UserResult, error) {
	dto := dtouser.RegisterUserDTO{
		UserAccount:  request.UserAccount,
		UserName:     request.UserName,
		UserEmail:    request.UserEmail,
		UserPhone:    request.UserPhone,
		UserPassword: request.UserPassword,
		UserImg:      request.UserImg,
		PhoneCode:    request.PhoneCode,
		EmailCode:    request.EmailCode,
	}
	if err := uh.validator.Struct(dto); err != nil {
		return &userpb.UserResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	// 唯一性：账号
	if u, err := uh.srv.FindByAccount(ctx, dto.UserAccount); u != nil {
		if err != nil {
			return &userpb.UserResult{
				Code: int32(errs.SystemError.Code),
				Msg:  errs.SystemError.Msg,
				Data: nil,
			}, nil
		}
		return &userpb.UserResult{
			Code: int32(errs.AccountExitError.Code),
			Msg:  errs.AccountExitError.Msg,
			Data: nil,
		}, nil
	}

	// 邮箱
	if u, err := uh.srv.FindByEmail(ctx, dto.UserEmail); u != nil {
		if err != nil {
			return &userpb.UserResult{
				Code: int32(errs.SystemError.Code),
				Msg:  errs.SystemError.Msg,
				Data: nil,
			}, nil
		}
		return &userpb.UserResult{
			Code: int32(errs.EmialExitError.Code),
			Msg:  errs.EmialExitError.Msg,
			Data: nil,
		}, nil
	}

	// 手机号
	if u, err := uh.srv.FindByPhone(ctx, dto.UserPhone); u != nil {
		if err != nil {
			return &userpb.UserResult{
				Code: int32(errs.SystemError.Code),
				Msg:  errs.SystemError.Msg,
				Data: nil,
			}, nil
		}
		return &userpb.UserResult{
			Code: int32(errs.PhoneExitError.Code),
			Msg:  errs.PhoneExitError.Msg,
			Data: nil,
		}, nil
	}

	// 默认昵称/头像
	userName := dto.UserName
	if userName == "" {
		userName = "游客用户"
	}
	userImg := dto.UserImg
	if userImg == "" {
		userImg = "https://c-ssl.duitang.com/uploads/blog/202204/08/20220408235730_1fb62.jpeg"
	}
	ipAddr := "127.0.0.1"
	actualAddr := "广东省深圳市"
	now := time.Now()

	userIsActive := int8(0)

	model := &modeluser.User{
		UserAccount:            &dto.UserAccount,
		UserName:               &userName,
		UserEmail:              &dto.UserEmail,
		UserPhone:              &dto.UserPhone,
		UserPassword:           &dto.UserPassword,
		UserImg:                &userImg,
		UserIsActive:           &userIsActive,
		UserLoginIpAddress:     &ipAddr,
		UserLoginActualAddress: &actualAddr,
		UserLoginTime:          &now,
		UserCreatedTime:        &now,
	}
	out, err := uh.srv.CreateUser(ctx, model)
	if err != nil {
		return &userpb.UserResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	return &userpb.UserResult{
		Code: 200,
		Msg:  "success",
		Data: &userpb.User{
			UserAccount:            derefString(out.UserAccount),
			UserName:               derefString(out.UserName),
			UserEmail:              derefString(out.UserEmail),
			UserPhone:              derefString(out.UserPhone),
			UserPassword:           derefString(out.UserPassword),
			UserImg:                derefString(out.UserImg),
			UserLoginIpAddress:     derefString(out.UserLoginIpAddress),
			UserLoginActualAddress: derefString(out.UserLoginActualAddress),
			UserLoginTime:          formatTime(out.UserLoginTime),
			UserCreatedTime:        formatTime(out.UserCreatedTime),
		},
	}, nil
}

func (uh *UserHandler) UpdateUser(ctx context.Context, request *userpb.UpdateUserRequest) (*userpb.UserResult, error) {
	dto := dtouser.UpdateUserDTO{
		UserId:       request.UserId,
		UserName:     request.UserName,
		UserPassword: request.UserPassword,
		UserImg:      request.UserImg,
	}
	if err := uh.validator.Struct(dto); err != nil {
		return &userpb.UserResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}
	model := &modeluser.User{
		UserId:       dto.UserId,
		UserName:     &dto.UserName,
		UserPassword: &dto.UserPassword,
		UserImg:      &dto.UserImg,
	}
	out, err := uh.srv.UpdateUser(ctx, model)
	if err != nil {
		return &userpb.UserResult{Code: int32(errs.SystemError.Code), Msg: errs.SystemError.Msg, Data: nil}, nil
	}
	return &userpb.UserResult{
		Code: 200,
		Msg:  "success",
		Data: &userpb.User{
			UserName:     derefString(out.UserName),
			UserPassword: derefString(out.UserPassword),
			UserImg:      derefString(out.UserImg),
		},
	}, nil
}

func (uh *UserHandler) FindUserById(ctx context.Context, req *userpb.FindUserByIdRequest) (*userpb.UserResult, error) {
	userId, err := strconv.ParseInt(strings.TrimSpace(req.UserId), 10, 64)
	if err != nil || userId <= 0 {
		return &userpb.UserResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "用户ID无效",
			Data: nil,
		}, nil
	}
	out, err := uh.srv.FindById(ctx, userId)
	if err != nil {
		return &userpb.UserResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	if out == nil {
		return &userpb.UserResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "用户不存在",
			Data: nil,
		}, nil
	}
	return &userpb.UserResult{
		Code: 200,
		Msg:  "success",
		Data: &userpb.User{
			UserAccount:            derefString(out.UserAccount),
			UserName:               derefString(out.UserName),
			UserEmail:              derefString(out.UserEmail),
			UserPhone:              derefString(out.UserPhone),
			UserPassword:           derefString(out.UserPassword),
			UserImg:                derefString(out.UserImg),
			UserLoginIpAddress:     derefString(out.UserLoginIpAddress),
			UserLoginActualAddress: derefString(out.UserLoginActualAddress),
			UserLoginTime:          formatTime(out.UserLoginTime),
			UserCreatedTime:        formatTime(out.UserCreatedTime),
		},
	}, nil
}

func (uh *UserHandler) FormalLogin(ctx context.Context, request *userpb.UserFormalLoginRequest) (*userpb.UserResult, error) {
	key := strings.TrimSpace(request.Acorphoneoremail)
	if key == "" || strings.TrimSpace(request.Password) == "" {
		return &userpb.UserResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "账号和密码不能为空",
			Data: nil,
		}, nil
	}
	u, err := uh.srv.FindByAccount(ctx, key)
	if err != nil {
		return &userpb.UserResult{Code: int32(errs.SystemError.Code), Msg: errs.SystemError.Msg, Data: nil}, nil
	}
	if u == nil {
		u, err = uh.srv.FindByPhone(ctx, key)
		if err != nil {
			return &userpb.UserResult{Code: int32(errs.SystemError.Code), Msg: errs.SystemError.Msg, Data: nil}, nil
		}
	}
	if u == nil {
		u, err = uh.srv.FindByEmail(ctx, key)
		if err != nil {
			return &userpb.UserResult{Code: int32(errs.SystemError.Code), Msg: errs.SystemError.Msg, Data: nil}, nil
		}
	}
	if u == nil {
		return &userpb.UserResult{Code: int32(errs.AccountPwdError.Code), Msg: errs.AccountPwdError.Msg, Data: nil}, nil
	}
	if derefString(u.UserPassword) != request.Password {
		return &userpb.UserResult{Code: int32(errs.AccountPwdError.Code), Msg: errs.AccountPwdError.Msg, Data: nil}, nil
	}
	return &userpb.UserResult{
		Code: 200,
		Msg:  "success",
		Data: &userpb.User{
			UserAccount:            derefString(u.UserAccount),
			UserName:               derefString(u.UserName),
			UserEmail:              derefString(u.UserEmail),
			UserPhone:              derefString(u.UserPhone),
			UserPassword:           derefString(u.UserPassword),
			UserImg:                derefString(u.UserImg),
			UserLoginIpAddress:     derefString(u.UserLoginIpAddress),
			UserLoginActualAddress: derefString(u.UserLoginActualAddress),
			UserLoginTime:          formatTime(u.UserLoginTime),
			UserCreatedTime:        formatTime(u.UserCreatedTime),
		},
	}, nil
}

func (uh *UserHandler) SendSms(ctx context.Context, request *userpb.SendSmsRequest) (*userpb.SendSmsRes, error) {
	_ = request
	return &userpb.SendSmsRes{Code: 501, Msg: "SendSms 暂未实现"}, nil
}

func (uh *UserHandler) PhoneLogin(ctx context.Context, request *userpb.PhoneLoginRequest) (*userpb.PhoneLoginRes, error) {
	_ = request
	return &userpb.PhoneLoginRes{Code: 501, Msg: "PhoneLogin 暂未实现"}, nil
}

func (uh *UserHandler) SendEmail(ctx context.Context, request *userpb.SnedEmailRequest) (*userpb.SendEmailRes, error) {
	if strings.TrimSpace(request.Email) == "" {
		return &userpb.SendEmailRes{Code: int32(errs.ParamError.Code), Msg: "邮箱不能为空"}, nil
	}
	if err := email.SendVerifyCode(ctx, request.Email, email.NewCfgUserConfig(), "unc (uh *UserHandler) SendEmail(ctx context.Context, request *userpb.SnedEmailRequest) (*userpb.SendEmailRes, error) "); err != nil {
		return &userpb.SendEmailRes{Code: int32(errs.SystemError.Code), Msg: errs.SystemError.Msg}, nil
	}
	return &userpb.SendEmailRes{Code: 200, Msg: "success"}, nil
}

func (uh *UserHandler) EmailLogin(ctx context.Context, request *userpb.EmailLoginRequest) (*userpb.EmailLoginRes, error) {
	if strings.TrimSpace(request.Email) == "" || strings.TrimSpace(request.Code) == "" {
		return &userpb.EmailLoginRes{Code: int32(errs.ParamError.Code), Msg: "邮箱和验证码不能为空"}, nil
	}
	if err := email.VerifyCode(ctx, request.Email, request.Code, email.NewCfgUserConfig(), "EmailLogin"); err != nil {
		return &userpb.EmailLoginRes{Code: int32(errs.SystemError.Code), Msg: err.Error()}, nil
	}
	u, err := uh.srv.FindByEmail(ctx, request.Email)
	if err != nil {
		return &userpb.EmailLoginRes{Code: int32(errs.SystemError.Code), Msg: errs.SystemError.Msg}, nil
	}
	if u == nil {
		return &userpb.EmailLoginRes{Code: int32(errs.ParamError.Code), Msg: "用户不存在"}, nil
	}
	return &userpb.EmailLoginRes{Code: 200, Msg: "success"}, nil
}

func formatTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

func NewUserHandler(service srvuser.UserService) *UserHandler {
	return &UserHandler{srv: service, validator: validator.New()}
}
