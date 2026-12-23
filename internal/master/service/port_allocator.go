package service

import (
	"errors"
	"strconv"
	"strings"

	"happyrelay/internal/master/model"

	"gorm.io/gorm"
)

// ParsePortRanges 解析本机监听端口，如 "10443,12000-12999"。
// nil 表示未设限制。已有配置格式无效时返回空切片，禁止监听或自动分配端口。
func ParsePortRanges(rangeStr string) [][2]int {
	if strings.TrimSpace(rangeStr) == "" {
		return nil
	}
	var intervals [][2]int
	for _, part := range strings.Split(rangeStr, ",") {
		left, right, isRange := strings.Cut(part, "-")
		start, err := strconv.Atoi(strings.TrimSpace(left))
		if err != nil || start < 1 || start > 65535 {
			return [][2]int{}
		}
		end := start
		if isRange {
			end, err = strconv.Atoi(strings.TrimSpace(right))
			if err != nil || end < start || end > 65535 {
				return [][2]int{}
			}
		}
		intervals = append(intervals, [2]int{start, end})
	}
	return intervals
}

func ValidatePortRange(rangeStr string) error {
	if intervals := ParsePortRanges(rangeStr); intervals != nil && len(intervals) == 0 {
		return errors.New("允许端口范围无效，请填写 1 至 65535 的本机端口或区间，如 10443,12000-12999")
	}
	return nil
}

// IsPortAllowed 检查指定端口是否在允许的区间列表中
func IsPortAllowed(port int, intervals [][2]int) bool {
	if port < 1 || port > 65535 {
		return false
	}
	if intervals == nil {
		return true
	}
	for _, inv := range intervals {
		if port >= inv[0] && port <= inv[1] {
			return true
		}
	}
	return false
}

// AllocatePort 为指定入口设备组自动分配一个未被占用的可用端口
func AllocatePort(dgID int64, portRange string) int {
	return allocatePortTx(model.DB, dgID, portRange)
}

func allocatePortTx(db *gorm.DB, dgID int64, portRange string) int {
	intervals := ParsePortRanges(portRange)
	if intervals == nil {
		intervals = [][2]int{{19020, 19080}}
	} else if len(intervals) == 0 {
		return 0
	}
	var occupied []int
	db.Model(&model.ForwardRule{}).Where("device_group_in = ?", dgID).Pluck("listen_port", &occupied)
	occupiedMap := make(map[int]bool, len(occupied))
	for _, p := range occupied {
		occupiedMap[p] = true
	}

	for _, inv := range intervals {
		for p := inv[0]; p <= inv[1] && p <= 65535; p++ {
			if p >= 1 && !occupiedMap[p] {
				return p
			}
		}
	}
	return 0
}
