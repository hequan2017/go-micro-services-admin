package database

import (
	"math"
	"testing"
)

func TestPagination(t *testing.T) {
	cases := []struct {
		name                  string
		page, pageSize, max   int64
		wantOffset, wantLimit int
	}{
		{"正常分页", 3, 20, 100, 40, 20},
		{"page 小于 1 回到第一页", 0, 20, 100, 0, 20},
		{"pageSize 小于 1 用默认值", 2, 0, 100, 10, 10},
		{"pageSize 超过上限被截断", 2, 1000, 100, 100, 100},
		{"超过上限的页码不会溢出成小的偏移量", math.MaxInt64, 100, 100, math.MaxInt32, 100},
		{"刚好让乘法溢出的页码", math.MaxInt64/4 + 1, 4, 100, math.MaxInt32, 4},
		{"上限附近的页码仍然按实际值计算", maxOffset / 100, 100, 100, int((maxOffset/100 - 1) * 100), 100},
	}
	for _, c := range cases {
		offset, limit := Pagination(c.page, c.pageSize, c.max)
		if offset != c.wantOffset || limit != c.wantLimit {
			t.Errorf("%s: Pagination(%d, %d, %d) = (%d, %d), want (%d, %d)",
				c.name, c.page, c.pageSize, c.max, offset, limit, c.wantOffset, c.wantLimit)
		}
	}
}
