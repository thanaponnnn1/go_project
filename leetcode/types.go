package leetcode

// โครงสร้างเดียวกับที่ LeetCode ให้มาในโจทย์ linked list และ tree

type ListNode struct {
	Val  int
	Next *ListNode
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}
