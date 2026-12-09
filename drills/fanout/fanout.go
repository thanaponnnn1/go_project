package fanout

import (
	"context"
	"net/http"
	"time"
)

// FetchAll ยิง GET ไปทุก url พร้อมกัน แล้วคืน status code เรียงตามลำดับ urls
//
// สัญญา:
//   - ทั้งหมดต้องเสร็จภายใน timeout ไม่งั้นคืน error ที่ errors.Is(err, context.DeadlineExceeded)
//   - ถ้า request ไหนส่งไม่สำเร็จ (เช่นต่อ server ไม่ได้) ให้ยกเลิกตัวที่เหลือทันทีแล้วคืน error
//   - status 4xx/5xx ไม่ใช่ error ให้คืน code ตามจริง
//   - ต้องปิด resp.Body ทุกครั้ง
func FetchAll(ctx context.Context, client *http.Client, urls []string, timeout time.Duration) ([]int, error) {
	panic("TODO")
}
