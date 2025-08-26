package config


import (
"log"
"os"
)


type Config struct {
HTTPAddr string
DBURL string
RedisURL string
JWTSecret string
AllowOrigin string
}


func FromEnv() Config {
cfg := Config{
HTTPAddr: get("HTTP_ADDR", ":8080"),
DBURL: get("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/whiteboard?sslmode=disable"),
RedisURL: get("REDIS_URL", "redis://localhost:6379"),
JWTSecret: must("JWT_SECRET"),
AllowOrigin: get("ALLOW_ORIGIN", "http://localhost:3000"),
}
return cfg
}


func get(k, d string) string {
if v := os.Getenv(k); v != "" { return v }
return d
}


func must(k string) string {
v := os.Getenv(k)
if v == "" { log.Fatalf("missing env %s", k) }
return v
}