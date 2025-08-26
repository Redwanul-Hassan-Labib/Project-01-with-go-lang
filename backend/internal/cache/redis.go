package cache


import (
"context"
"strings"


"github.com/redis/go-redis/v9"
)


type Bus struct { rdb *redis.Client }


func NewBus(url string) (*Bus, error) {
opt, err := redis.ParseURL(url)
if err != nil { return nil, err }
r := redis.NewClient(opt)
return &Bus{rdb: r}, nil
}


func (b *Bus) Publish(ctx context.Context, room string, payload []byte) error {
return b.rdb.Publish(ctx, channel(room), payload).Err()
}


func (b *Bus) Subscribe(ctx context.Context, room string) *redis.PubSub {
return b.rdb.Subscribe(ctx, channel(room))
}


func channel(room string) string { return strings.ReplaceAll("room:"+room, " ", "_") }