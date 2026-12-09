# LeetCode ด้วย Go (25 ข้อ)

## รูปแบบไฟล์
ทุกข้ออยู่ใน package เดียวกัน 1 ข้อ = 2 ไฟล์ ดู `two_sum.go` กับ `two_sum_test.go` เป็นตัวอย่าง
- `ชื่อโจทย์.go`: ลิงก์โจทย์, pattern และคำตอบ
- `ชื่อโจทย์_test.go`: ตัวอย่างจากโจทย์ + edge case ที่คิดเองอย่างน้อย 1 ข้อ

รันข้อเดียว: `go test ./leetcode/ -run TestTwoSum -v`

ทำบนเว็บ LeetCode ได้เลยก็ได้ แต่ให้ copy คำตอบที่ผ่านมาเก็บที่นี่ด้วย จะได้มีประวัติไว้ทวน

## กติกา
1. ลองเองก่อน (Easy 15 นาที, Medium 30 นาที)
2. ติดให้ขอแค่ใบ้ว่าใช้ pattern อะไร ห้ามขอโค้ด
3. ข้อที่ต้องดูเฉลย ให้ติ๊ก 🔁 แล้วกลับมาทำใหม่อีก 3 วันกับ 1 สัปดาห์

## Easy (15)
| | # | โจทย์ | Pattern |
| --- | --- | --- | --- |
| [ ] | 1 | Two Sum | hashmap |
| [ ] | 217 | Contains Duplicate | hashmap / set |
| [ ] | 242 | Valid Anagram | นับตัวอักษร |
| [ ] | 125 | Valid Palindrome | two pointers |
| [ ] | 283 | Move Zeroes | two pointers |
| [ ] | 121 | Best Time to Buy and Sell Stock | sliding window |
| [ ] | 169 | Majority Element | hashmap / Boyer-Moore |
| [ ] | 20 | Valid Parentheses | stack |
| [ ] | 704 | Binary Search | binary search |
| [ ] | 70 | Climbing Stairs | DP |
| [ ] | 206 | Reverse Linked List | linked list |
| [ ] | 21 | Merge Two Sorted Lists | linked list |
| [ ] | 141 | Linked List Cycle | fast/slow pointers |
| [ ] | 104 | Maximum Depth of Binary Tree | DFS |
| [ ] | 226 | Invert Binary Tree | DFS |

## Medium (10)
| | # | โจทย์ | Pattern |
| --- | --- | --- | --- |
| [ ] | 49 | Group Anagrams | hashmap (key เป็น `[26]int`) |
| [ ] | 347 | Top K Frequent Elements | heap / bucket sort |
| [ ] | 238 | Product of Array Except Self | prefix / suffix |
| [ ] | 3 | Longest Substring Without Repeating Characters | sliding window |
| [ ] | 11 | Container With Most Water | two pointers |
| [ ] | 15 | 3Sum | sort + two pointers |
| [ ] | 56 | Merge Intervals | sort |
| [ ] | 215 | Kth Largest Element in an Array | heap |
| [ ] | 200 | Number of Islands | BFS / DFS บน grid |
| [ ] | 146 | LRU Cache | hashmap + doubly linked list |
