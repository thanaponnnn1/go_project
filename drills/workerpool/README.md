# workerpool

เขียน `Process` ใน `workerpool.go` ให้ test ทุกตัวผ่าน สัญญาของฟังก์ชันอยู่ใน doc comment

## รัน
```
go test ./drills/workerpool/ -v -race
```

## ใบ้ (เปิดอ่านเมื่อติดเกิน 30 นาที)
<details><summary>ใบ้ 1</summary>
ใช้ channel ส่ง index ของงาน (ไม่ใช่ค่า) ให้ worker แล้วเขียนผลลง <code>results[i]</code> ตรง ๆ ลำดับจะถูกเอง และไม่ต้องใช้ mutex เพราะแต่ละ worker เขียนคนละช่อง
</details>
<details><summary>ใบ้ 2</summary>
<code>context.WithCancel(ctx)</code> สร้าง ctx ลูกไว้ยกเลิกเมื่อเจอ error ตัวแรก ใช้ <code>sync.Once</code> เก็บ error ตัวแรกตัวเดียว
</details>
<details><summary>ใบ้ 3</summary>
ฝั่งที่ส่งงานเข้า channel ต้อง <code>select</code> กับ <code>ctx.Done()</code> ด้วย ไม่งั้นจะค้างตอน worker หยุดรับงาน
</details>

## ต่อยอด (ไม่บังคับ)
- ทำเวอร์ชันเดียวกันด้วย `golang.org/x/sync/errgroup` + `SetLimit` แล้วเทียบว่าโค้ดสั้นลงแค่ไหน
- เปลี่ยนเป็น generics: `Process[In, Out any](...)`
