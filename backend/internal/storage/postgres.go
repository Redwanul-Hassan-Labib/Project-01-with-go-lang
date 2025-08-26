package storage


import (
"context"
"errors"
"time"


"github.com/jackc/pgx/v5/pgxpool"
)


type Postgres struct { Pool *pgxpool.Pool }


func NewPostgres(ctx context.Context, url string) (*Postgres, error) {
pool, err := pgxpool.New(ctx, url)
if err != nil { return nil, err }
if err := pool.Ping(ctx); err != nil { return nil, err }
return &Postgres{Pool: pool}, nil
}


func (p *Postgres) CreateUser(ctx context.Context, email, passwordHash string) (int64, error) {
row := p.Pool.QueryRow(ctx, `INSERT INTO users(email, password) VALUES($1,$2) RETURNING id`, email, passwordHash)
var id int64
return id, row.Scan(&id)
}


func (p *Postgres) FindUserByEmail(ctx context.Context, email string) (*User, error) {
u := new(User)
err := p.Pool.QueryRow(ctx, `SELECT id,email,password,created_at FROM users WHERE email=$1`, email).
Scan(&u.ID, &u.Email, &u.Password, &u.CreatedAt)
if err != nil { return nil, err }
return u, nil
}


func (p *Postgres) UpsertSession(ctx context.Context, s *Session) error {
if s.UpdatedAt.IsZero() { s.UpdatedAt = time.Now() }
_, err := p.Pool.Exec(ctx, `
INSERT INTO sessions (room_id,title,data,owner_id)
VALUES ($1,$2,$3,$4)
ON CONFLICT (room_id) DO UPDATE SET title=EXCLUDED.title, data=EXCLUDED.data, updated_at=now()
`, s.RoomID, s.Title, s.Data, s.OwnerID)
return err
}


func (p *Postgres) LoadSession(ctx context.Context, roomID string) (*Session, error) {
s := new(Session)
err := p.Pool.QueryRow(ctx, `SELECT id,room_id,title,data,owner_id,created_at,updated_at FROM sessions WHERE room_id=$1`, roomID).
Scan(&s.ID,&s.RoomID,&s.Title,&s.Data,&s.OwnerID,&s.CreatedAt,&s.UpdatedAt)
if err != nil { return nil, err }
return s, nil
}


var ErrNotFound = errors.New("not found")