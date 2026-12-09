# go_project

ที่ฝึก Go ตาม Phase 1 ใน [doc/career-plan-go-sa.md](doc/career-plan-go-sa.md)

## เครื่องนี้ต้องเขียน Go ใน WSL (Ubuntu)

Windows เครื่องนี้เปิด **Smart App Control** ไว้ ระบบจะบล็อกโปรแกรมที่ไม่มีลายเซ็น ซึ่งรวมทุกไฟล์ที่ Go คอมไพล์ออกมา (test, โปรแกรมของเรา, gopls) จึงรัน Go บน Windows ตรง ๆ ไม่ได้ ใน WSL ไม่โดนบล็อก

ติดตั้งไว้แล้วใน Ubuntu: Go 1.27.4, gopls, dlv, staticcheck

### ทำครั้งเดียว
1. เปิด Ubuntu แล้วติดตั้ง gcc กับ header ของ C (ต้องใช้กับ `-race`):
   ```
   sudo apt update && sudo apt install -y gcc libc6-dev
   ```
2. เปิดโปรเจกต์ใน VS Code ผ่าน WSL:
   ```
   cd /mnt/d/thanapon/go_project && code .
   ```
   หรือใน VS Code กด `Ctrl+Shift+P` → **WSL: Open Folder in WSL…**
3. ถ้า VS Code เตือนว่า Go extension ยังไม่ได้ติดตั้งใน WSL ให้กด **Install in WSL**

มุมซ้ายล่างของ VS Code ต้องขึ้น **WSL: Ubuntu** ถ้าไม่ขึ้นแปลว่ายังเปิดฝั่ง Windows อยู่ จะเจอ error "Application Control policy has blocked this file"

## คำสั่งที่ใช้บ่อย (รันใน terminal ของ VS Code ฝั่ง WSL)
```
go test ./drills/gotchas/ -v              # รันทีละ drill
go test ./drills/transfer/ -v -race       # เช็ก data race
go test ./drills/ttlcache/ -bench . -benchmem -run '^$'
go test ./...                             # รันทั้งหมด
go vet ./... && staticcheck ./...         # ตรวจโค้ด
```

## ลำดับที่แนะนำ
| สัปดาห์ | ทำ |
| --- | --- |
| 1 | `drills/gotchas` + LeetCode Easy 5 ข้อแรก |
| 2 | `drills/ttlcache` (generics, mutex) + `drills/ratelimit` + LeetCode Easy ต่อ |
| 3 | `drills/workerpool` + `drills/fanout` (goroutine, channel, context) + LeetCode Medium |
| 4 | `drills/transfer` + benchmark + LeetCode Medium ที่เหลือ |

ทุก drill มี `README.md` บอกวิธีรัน ใบ้ที่พับไว้ และงานต่อยอด

## กติกา
- เริ่มจากรัน test ให้เห็นว่าแดงก่อน แล้วเขียนจนเขียว
- **ห้ามแก้ไฟล์ `_test.go`** (ยกเว้น `gotchas` ที่ต้องใส่คำทาย) test คือสเปก
- ติดเกิน 30 นาทีให้เปิดใบ้ทีละข้อ ถ้าจะถาม AI ให้ถามแนวคิด ไม่ขอโค้ด
- ข้อที่เรียนรู้อะไรใหม่ เขียนลง `NOTES.md` ของ drill นั้นเป็นภาษาอังกฤษ
