package modeladmin

import "gorm.io/gorm"

// 通用分页入参
type CommonPageRequest struct {
	Page     int `form:"page" json:"page" default:"1"`          // 页码，默认1
	PageSize int `form:"pageSize" json:"pageSize" default:"10"` // 页大小，默认10
}

// 通用分页回参
type CommonPageResponse[T any] struct {
	Data      []T   `json:"data"`      // 当前页数据
	Total     int64 `json:"total"`     // 总条数
	PageSize  int   `json:"pageSize"`  // 每页条数
	TotalPage int64 `json:"totalPage"` // 总页数
	Page      int   `json:"page"`      // 当前页
}

// 通用分页函数
func Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}
