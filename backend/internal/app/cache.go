package app

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache menyimpan hasil JSON yang mahal dihitung (mis. laporan) di Redis dengan TTL pendek.
// Kunci harus memuat desa & parameter; tidak ada invalidasi aktif — pemanggil memberi opsi `fresh` untuk melewati cache.
type Cache struct{ rdb *redis.Client }

func NewCache(rdb *redis.Client) *Cache { return &Cache{rdb: rdb} }

// Remember mengembalikan JSON hasil `fn`, dari cache bila ada. Galat Redis tidak menggagalkan permintaan.
func (c *Cache) Remember(ctx context.Context, key string, ttl time.Duration, fresh bool, fn func() (any, error)) ([]byte, error) {
	if c != nil && !fresh {
		if b, err := c.rdb.Get(ctx, "cache:"+key).Bytes(); err == nil {
			return b, nil
		}
	}
	v, err := fn()
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	if c != nil {
		c.rdb.Set(ctx, "cache:"+key, b, ttl)
	}
	return b, nil
}
