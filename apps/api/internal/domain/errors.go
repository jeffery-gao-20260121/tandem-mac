package domain

import "errors"

var (
	ErrMissing   = errors.New("不存在")
	ErrForbidden = errors.New("没有权限")
	ErrInvalid   = errors.New("无效")
)
