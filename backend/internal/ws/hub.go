package ws


import (
"context"
"encoding/json"
"sync"
)


type Hub struct {
mu sync.RWMutex
rooms map[string]map[*Client]struct{}
pub Publisher
}


type Publisher interface { Publish(ctx context.Context, room string, payload []byte) error }


type HubOption func(*Hub)


func NewHub(pub Publisher) *Hub {
return &Hub{rooms: make(map[string]map[*Client]struct{}), pub: pub}
}


func (h *Hub) Join(room string, c *Client) {
h.mu.Lock()
defer h.mu.Unlock()
if h.rooms[room] == nil { h.rooms[room] = make(map[*Client]struct{}) }
h.rooms[room][c] = struct{}{}
}


func (h *Hub) Leave(room string, c *Client) {
h.mu.Lock(); defer h.mu.Unlock()
if m, ok := h.rooms[room]; ok { delete(m, c); if len(m)==0 { delete(h.rooms, room) } }
}


func (h *Hub) BroadcastLocal(room string, b []byte, except *Client) {
h.mu.RLock(); defer h.mu.RUnlock()
for c := range h.rooms[room] {
if c == except { continue }
c.Send(b)
}
}


func (h *Hub) Broadcast(room string, env Envelope, except *Client) {
b, _ := json.Marshal(env)
// local
h.BroadcastLocal(room, b, except)
// cluster
if h.pub != nil { _ = h.pub.Publish(context.Background(), room, b) }
}