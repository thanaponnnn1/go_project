# transfer

ระบบโอนเงินในหน่วยความจำที่ไม่ race และไม่ deadlock เป็นโจทย์ที่ใกล้กับงานธนาคารที่สุดในชุดนี้ เขียนใน `transfer.go`

## รัน
```
go test ./drills/transfer/ -v -race
go test ./drills/transfer/ -race -count=20
```
`-count=20` = รันซ้ำ 20 รอบ บั๊ก concurrency บางตัวโผล่แค่บางรอบ

## ลำดับที่แนะนำ
1. ทำให้ test ที่ไม่มีคำว่า Concurrent/Deadlock ผ่านก่อน โดยใช้ `sync.Mutex` ตัวเดียวล็อกทั้งธนาคาร
2. รันทั้งหมด ควรผ่าน แต่ทุกการโอนต้องรอกันหมด
3. เปลี่ยนเป็น mutex ต่อบัญชี ให้คนละคู่บัญชีโอนพร้อมกันได้ แล้วดูว่า `TestOppositeTransfersDoNotDeadlock` พังไหม
4. แก้ให้ผ่าน แล้วเขียน `NOTES.md` อธิบายเป็นภาษาอังกฤษว่าทำไมแบบแรก deadlock และแก้ด้วยอะไร

## ใบ้
<details><summary>ใบ้ 1</summary>
deadlock เกิดเมื่อ goroutine A ถือ lock บัญชี 1 รอบัญชี 2 ขณะที่ B ถือบัญชี 2 รอบัญชี 1 แก้โดยให้ทุกคน lock ตามลำดับเลขบัญชีจากน้อยไปมากเสมอ
</details>
<details><summary>ใบ้ 2</summary>
Total ต้อง lock ทุกบัญชีก่อนรวม (ตามลำดับเลขบัญชีเหมือนกัน) ไม่งั้นอาจนับเงินที่ถูกหักจากบัญชีหนึ่งแล้วแต่ยังไม่เข้าอีกบัญชี
</details>

## เชื่อมกับงานจริง
ในระบบจริง ยอดเงินอยู่ใน database ไม่ใช่ใน memory หลักการเดียวกันใช้กับ `SELECT ... FOR UPDATE` คือ lock แถวตามลำดับ id เพื่อกัน deadlock ใน Postgres
