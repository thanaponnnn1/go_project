package transfer

import "errors"

var (
	ErrAccountNotFound   = errors.New("account not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidAmount     = errors.New("amount must be positive")
	ErrSameAccount       = errors.New("cannot transfer to the same account")
)

// Bank เก็บยอดเงินของแต่ละบัญชีไว้ในหน่วยความจำ เป็นหน่วยสตางค์ (int64 ห้ามใช้ float)
//
// สัญญา:
//   - เรียกทุกเมธอดจากหลาย goroutine พร้อมกันได้ ไม่มี data race และไม่ deadlock
//   - Transfer ที่ล้มเหลวต้องไม่เปลี่ยนยอดของบัญชีไหนเลย
//   - ยอดรวมทั้งธนาคารไม่เปลี่ยน ไม่ว่าจะโอนกันกี่ครั้ง
//   - Total คืนยอดที่ถูกต้อง แม้เรียกระหว่างที่มีการโอนอยู่
//   - error ห่อด้วย %w ได้ แต่ต้องเช็กด้วย errors.Is กับตัวแปรข้างบนได้
type Bank struct {
	// TODO
}

// NewBank รับ เลขบัญชี → ยอดเงิน (สตางค์) ต้อง copy ข้อมูลมาเก็บเอง
// ไม่งั้นผู้เรียกแก้ map เดิมทีหลังแล้วยอดในธนาคารจะเปลี่ยนตาม
func NewBank(balances map[int]int64) *Bank {
	return &Bank{}
}

func (b *Bank) Transfer(from, to int, amount int64) error {
	panic("TODO")
}

func (b *Bank) Balance(id int) (int64, error) {
	panic("TODO")
}

func (b *Bank) Total() int64 {
	panic("TODO")
}
