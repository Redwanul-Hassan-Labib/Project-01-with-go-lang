package http


import (
"context"
"encoding/json"
"net/http"
"time"


"github.com/go-chi/chi/v5"
"github.com/go-chi/cors"
"github.com/go-chi/chi/v5/middleware"
"nhooyr.io/websocket"


"github.com/you/whiteboard/backend/internal/auth"
"github.com/you/whiteboard/backend/internal/storage"
wsh "github.com/you/whiteboard/backend/internal/ws"
)


type Server struct {
Router *chi.Mux
Store *storage.Postgres
Hub *wsh.Hub
JWTSecret string
AllowOrigin string
}


func NewServer(store *storage.Postgres, hub *wsh.Hub, jwtSecret, allowOrigin string) *Server {
r := chi.NewRouter()
r.Use(middleware.RealIP, middleware.RequestID, middleware.Recoverer)
r.Use(cors.Handler(cor))