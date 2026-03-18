package dtoadmin

import "time"

type CreateAdDTO struct {
	AdTitle     string    `validate:"required,min=3,max=35"` // 标题
	AdPicture   string    `validate:"required,url,max=2048"` // 图片地址（先按 URL 校验，后面你爱怎么改怎么改）
	AdLink      string    `validate:"required,url,max=2048"` // 跳转链接
	AdStartTime time.Time `validate:"required"`              // 生效时间
	AdEndTime   time.Time `validate:"required"`              // 失效时间
}

type UpdateAdDTO struct {
	AdId        int64     `validate:"required,gt=0"`
	AdTitle     string    `validate:"required,min=3,max=35"` // 标题
	AdPicture   string    `validate:"required,url,max=2048"` // 图片地址（先按 URL 校验，后面你爱怎么改怎么改）
	AdLink      string    `validate:"required,url,max=2048"` // 跳转链接
	AdStartTime time.Time `validate:"required"`              // 生效时间
	AdEndTime   time.Time `validate:"required"`              // 失效时间
}
