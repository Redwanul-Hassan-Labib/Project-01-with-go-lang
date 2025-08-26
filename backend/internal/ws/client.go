package ws


import (
"context"
"time"


"nhooyr.io/websocket"
)


type Client struct {
Conn *websocket.Conn
Send func([]byte)
}


func NewClient(conn *websocket.Conn) *Client {
c := &Client{Conn: conn}
c.Send = func(b []byte){
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()
_ = conn.Write(ctx, websocket.MessageText, b)
}
return c
}