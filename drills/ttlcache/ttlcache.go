package ttlcache

import "time"

// Cache เก็บค่าที่หมดอายุหลังจาก Set ไปแล้ว ttl
//   - ค่าที่ Set ไว้ตอนเวลา t ถือว่าหมดอายุเมื่อ now >= t + ttl
//   - Set key เดิมซ้ำ = เขียนทับและเริ่มนับอายุใหม่
//   - Len นับเฉพาะค่าที่ยังไม่หมดอายุ
//   - เรียกจากหลาย goroutine พร้อมกันได้
type Cache[K comparable, V any] struct {
	// TODO
}

func New[K comparable, V any](ttl time.Duration, now func() time.Time) *Cache[K, V] {
	return &Cache[K, V]{}
}

func (c *Cache[K, V]) Set(key K, value V) {
	panic("TODO")
}

func (c *Cache[K, V]) Get(key K) (V, bool) {
	panic("TODO")
}

func (c *Cache[K, V]) Delete(key K) {
	panic("TODO")
}

func (c *Cache[K, V]) Len() int {
	panic("TODO")
}
