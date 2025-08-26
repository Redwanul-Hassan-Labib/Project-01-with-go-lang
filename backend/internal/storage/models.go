package storage


import "time"


type User struct {
ID int64 `db:"id" json:"id"`
Email string `db:"email" json:"email"`
Password string `db:"password" json:"-"`
CreatedAt time.Time `db:"created_at" json:"createdAt"`
}


type Session struct {
ID int64 `db:"id" json:"id"`
RoomID string `db:"room_id" json:"roomId"`
Title string `db:"title" json:"title"`
Data []byte `db:"data" json:"data"` // Fabric JSON
OwnerID int64 `db:"owner_id" json:"ownerId"`
CreatedAt time.Time `db:"created_at" json:"createdAt"`
UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}