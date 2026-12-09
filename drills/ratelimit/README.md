# ratelimit

เขียน token bucket ใน `ratelimit.go` ให้ test ผ่าน

## รัน
```
go test ./drills/ratelimit/ -v -race
```

## ใบ้
<details><summary>ใบ้ 1</summary>
ไม่ต้องมี goroutine คอยเติม token เก็บแค่ <code>tokens float64</code> กับ <code>last time.Time</code> ทุกครั้งที่เรียก Allow ให้คำนวณว่าผ่านไปกี่วินาทีตั้งแต่ last แล้วเติม <code>elapsed * rate</code> (แต่ไม่เกิน burst)
</details>
<details><summary>ใบ้ 2</summary>
ทั้งการเติมและการหัก token ต้องอยู่ใต้ <code>sync.Mutex</code> เดียวกัน ไม่งั้น test 200 goroutine จะได้มากกว่า 50
</details>

## ต่อยอด (ไม่บังคับ)
- `go get golang.org/x/time/rate` แล้วเขียน benchmark เทียบ `Allow()` ของคุณกับ `rate.Limiter.Allow()` ดู ns/op และ allocs/op
- อ่านโค้ดของ `x/time/rate` ว่าเขาทำ `Reserve` และ `Wait` อย่างไร
