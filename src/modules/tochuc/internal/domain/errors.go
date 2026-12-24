package domain

import "errors"

var (
	// ErrTuTroCha — nút tự trỏ chính nó làm cha.
	ErrTuTroCha = errors.New("nut tu tro cha")
	// ErrVongToChuc — cha mới là con cháu của nút (tạo vòng).
	ErrVongToChuc = errors.New("vong to chuc")
)
