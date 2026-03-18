package dtouser

type RegisterUserDTO struct {
	UserAccount  string `validate:"required,min=5,max=11"`   // 账号
	UserName     string `validate:"omitempty,max=35"`        // 昵称
	UserEmail    string `validate:"required,email"`          // 邮箱
	UserPhone    string `validate:"required,len=11,numeric"` // 手机
	UserPassword string `validate:"required,min=6,max=20"`   // 密码
	UserImg      string `validate:"omitempty,url,max=2048"`  // 头像
	PhoneCode    string `validate:"required,len=6"`
	EmailCode    string `validate:"required,len=6"`
}

// 更新用户 DTO（对应 UpdateUserRequest）
type UpdateUserDTO struct {
	UserId       int64  `validate:"required,gt=0"` // 因为 proto 里没 userId，如果你打算加，可以在 proto 里补上再用
	UserName     string `validate:"required,max=35"`
	UserPassword string `validate:"required,min=6,max=20"`
	UserImg      string `validate:"required,url,max=2048"`
}
