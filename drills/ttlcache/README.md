# ttlcache

เขียน cache แบบมีวันหมดอายุใน `ttlcache.go` (ใช้ generics) ให้ test ผ่าน แล้ววัด benchmark

## รัน
```
go test ./drills/ttlcache/ -v -race
go test ./drills/ttlcache/ -bench . -benchmem -run ^$
```
`-run ^$` = ไม่รัน test ปกติ รันแค่ benchmark

## ใบ้
<details><summary>ใบ้ 1</summary>
เก็บ <code>map[K]entry[V]</code> โดย entry มี <code>value V</code> กับ <code>expiresAt time.Time</code> ส่วน zero value ของ V เขียนว่า <code>var zero V</code>
</details>
<details><summary>ใบ้ 2</summary>
Get อ่านอย่างเดียว ใช้ <code>sync.RWMutex</code> แล้ว <code>RLock</code> ได้ แต่ถ้าอยากลบค่าที่หมดอายุทิ้งใน Get ด้วย ต้องใช้ Lock เต็ม ลองทั้งสองแบบแล้วดู BenchmarkGetParallel ว่าต่างกันไหม
</details>

## ต่อยอด (ไม่บังคับ)
- ค่าที่หมดอายุแต่ไม่มีใคร Get จะค้างใน map ตลอดไป ทำ goroutine เก็บกวาดทุก N วินาที พร้อม `Close()` ที่หยุดมันได้โดยไม่ leak
- จด ns/op และ allocs/op ก่อนและหลังแก้แต่ละครั้งลง `NOTES.md`
