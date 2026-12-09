package leetcode

import (
	"slices"
	"testing"
)

func TestTwoSum(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   []int
	}{
		{[]int{2, 7, 11, 15}, 9, []int{0, 1}},
		{[]int{3, 2, 4}, 6, []int{1, 2}},
		{[]int{3, 3}, 6, []int{0, 1}},
		{[]int{-1, -2, -3, -4, -5}, -8, []int{2, 4}},
	}
	for _, tc := range tests {
		got := twoSum(tc.nums, tc.target)
		slices.Sort(got)
		if !slices.Equal(got, tc.want) {
			t.Errorf("twoSum(%v, %d) = %v, want %v", tc.nums, tc.target, got, tc.want)
		}
	}
}
