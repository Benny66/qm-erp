package utils

import (
	"fmt"
	"time"
)

// BuildSerialNo 生成单据号：前缀 + 日期 + 4 位当日序号，例如 OD202612080001。
//
// 全项目只此一份格式化实现：三端（PC/H5/小程序）不生成单据号，后端所有单据
// （订单、充值、次卡、积分、导入）都通过 services.Next 走这里，避免各 service
// 各写一遍 `fmt.Sprintf("%s%s%04d", ...)` 之后格式悄悄分叉。
func BuildSerialNo(prefix string, at time.Time, seq int64) string {
	return BuildSerialNoWidth(prefix, at, seq, 4)
}

// BuildSerialNoWidth 生成指定位宽的单据号。
//
// 单据号默认 4 位；批次号按 PRD 7.2 为 3 位（如 XG20260512001）。位宽只影响
// 序号段，前缀与日期格式与 4 位完全一致，故同一前缀不会因位宽分叉出两种格式。
func BuildSerialNoWidth(prefix string, at time.Time, seq int64, width int) string {
	if width < 1 {
		width = 4
	}
	return fmt.Sprintf("%s%s%0*d", prefix, at.Format("20060102"), width, seq)
}
