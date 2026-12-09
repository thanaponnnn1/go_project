package ratelimit

import "time"

// Limiter คือ token bucket
//   - ถังจุได้สูงสุด burst token และเริ่มต้นเต็ม
//   - เติม token rate ตัวต่อวินาที (เติมเป็นเศษได้ เช่น 0.5 token)
//   - Allow ใช้ 1 token ถ้ามีพอ แล้วคืน true ถ้าไม่พอคืน false
//   - เรียกจากหลาย goroutine พร้อมกันได้
//
// now ถูกส่งเข้ามาแทนการเรียก time.Now() ตรง ๆ เพื่อให้ test ควบคุมเวลาได้
type Limiter struct {
	// TODO
}

func New(rate float64, burst int, now func() time.Time) *Limiter {
	return &Limiter{}
}

func (l *Limiter) Allow() bool {
	panic("TODO")
}
