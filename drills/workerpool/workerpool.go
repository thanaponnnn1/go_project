package workerpool

import "context"

// Process เรียก fn กับทุกค่าใน inputs โดยมี goroutine ทำงานพร้อมกันไม่เกิน workers ตัว
//
// สัญญา:
//   - ผลลัพธ์เรียงตามลำดับของ inputs (results[i] มาจาก inputs[i])
//   - ถ้า fn คืน error ให้ยกเลิก ctx ที่ส่งให้ fn ตัวอื่น หยุดหยิบงานใหม่ แล้วคืน error นั้น
//   - ถ้า ctx ของผู้เรียกถูกยกเลิก ให้หยุดและคืน error ที่ errors.Is(err, context.Canceled)
//   - ตอน return ต้องไม่มี goroutine ค้าง
func Process(ctx context.Context, workers int, inputs []int, fn func(ctx context.Context, n int) (int, error)) ([]int, error) {
	panic("TODO")
}
