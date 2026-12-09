# fanout

เขียน `FetchAll` ใน `fanout.go` ให้ test ผ่าน test ใช้ `httptest` สร้าง server ปลอมในเครื่อง ไม่ต้องต่อเน็ต

## รัน
```
go test ./drills/fanout/ -v -race
```

## ใบ้
<details><summary>ใบ้ 1</summary>
<code>context.WithTimeout(ctx, timeout)</code> ครอบทั้งฟังก์ชัน แล้วสร้าง request ด้วย <code>http.NewRequestWithContext</code> ทุกตัวใช้ ctx เดียวกัน พอหมดเวลา request ทุกตัวจะถูกยกเลิกพร้อมกัน
</details>
<details><summary>ใบ้ 2</summary>
<code>golang.org/x/sync/errgroup</code> ทำเรื่อง "error ตัวแรกยกเลิกที่เหลือ" ให้แล้ว ติดตั้งด้วย <code>go get golang.org/x/sync</code> แล้วใช้ <code>errgroup.WithContext</code>
</details>
<details><summary>ใบ้ 3</summary>
ถ้า test TimeoutCoversTheWholeCall ได้ error ที่ไม่ใช่ DeadlineExceeded ให้เช็กว่าห่อ error ด้วย <code>%w</code> หรือยัง (<code>fmt.Errorf("get %s: %w", url, err)</code>)
</details>

## ต่อยอด (ไม่บังคับ)
- ทำแบบไม่ใช้ errgroup (ใช้ WaitGroup + channel เอง) แล้วเทียบความยาวโค้ด
- จำกัดให้ยิงพร้อมกันไม่เกิน N ตัว (`g.SetLimit(n)`)
