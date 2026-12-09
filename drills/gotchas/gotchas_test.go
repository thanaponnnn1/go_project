package gotchas

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

const unanswered = "?"

func check(t *testing.T, predict, got string) {
	t.Helper()
	if predict == unanswered {
		t.Fatal("ยังไม่ได้ทาย: แก้ predict เป็นคำตอบของคุณก่อนรัน")
	}
	if predict != got {
		t.Fatalf("ทายว่า %q แต่ได้จริง %q: เขียนเหตุผลลง NOTES.md", predict, got)
	}
}

type myErr struct{}

func (*myErr) Error() string { return "boom" }

func find() error {
	var p *myErr = nil
	return p
}

// ข้อ 1: find() คืน nil pointer ที่ห่ออยู่ใน error interface
func TestNilInterface(t *testing.T) {
	predict := unanswered // "true" หรือ "false"
	check(t, predict, fmt.Sprint(find() == nil))
}

// ข้อ 2: b ตัดมาจาก a แล้ว append ต่อ
func TestSliceSharesBackingArray(t *testing.T) {
	a := []int{1, 2, 3, 4}
	b := a[:2]
	b = append(b, 99)
	_ = b

	predict := unanswered // รูปแบบ "[1 2 3 4]"
	check(t, predict, fmt.Sprint(a))
}

// ข้อ 3: defer ในลูป
func TestDeferOrder(t *testing.T) {
	var sb strings.Builder
	func() {
		for i := 0; i < 3; i++ {
			defer sb.WriteString(strconv.Itoa(i))
		}
	}()

	predict := unanswered // รูปแบบ "012"
	check(t, predict, sb.String())
}

// ข้อ 4: argument ของ defer ถูกประเมินตอนไหน
func TestDeferArgumentsEvaluatedEarly(t *testing.T) {
	var sb strings.Builder
	func() {
		x := 1
		defer sb.WriteString(strconv.Itoa(x))
		x = 2
	}()

	predict := unanswered // "1" หรือ "2"
	check(t, predict, sb.String())
}

func readNilMap() string {
	var m map[string]int
	return strconv.Itoa(m["a"])
}

func writeNilMap() (result string) {
	defer func() {
		if r := recover(); r != nil {
			result = "panic"
		}
	}()
	var m map[string]int
	//lint:ignore SA5000 this write is the gotcha being tested
	m["a"] = 1
	return "ok"
}

// ข้อ 5: อ่าน nil map
func TestReadNilMap(t *testing.T) {
	predict := unanswered // "0", "panic" หรืออย่างอื่น
	check(t, predict, readNilMap())
}

// ข้อ 6: เขียน nil map
func TestWriteNilMap(t *testing.T) {
	predict := unanswered // "ok" หรือ "panic"
	check(t, predict, writeNilMap())
}

// ข้อ 7: closure ในลูป for (ดู go.mod ว่าใช้ Go เวอร์ชันไหน คำตอบขึ้นกับเวอร์ชัน)
func TestLoopVariableCapture(t *testing.T) {
	var fns []func() int
	for i := 0; i < 3; i++ {
		fns = append(fns, func() int { return i })
	}

	predict := unanswered // รูปแบบ "0 1 2"
	check(t, predict, fmt.Sprint(fns[0](), fns[1](), fns[2]()))
}

// ข้อ 8: อ่าน channel ที่ปิดแล้ว
func TestReceiveFromClosedChannel(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 5
	close(ch)
	first := <-ch
	second, ok := <-ch

	predict := unanswered // รูปแบบ "5 5 true"
	check(t, predict, fmt.Sprint(first, second, ok))
}
