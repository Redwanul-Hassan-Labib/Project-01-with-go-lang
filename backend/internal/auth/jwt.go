package auth


import (
"errors"
"time"


"github.com/golang-jwt/jwt/v5"
)


type Claims struct {
UserID int64 `json:"uid"`
jwt.RegisteredClaims
}


func MakeToken(secret string, uid int64, ttl time.Duration) (string, error) {
claims := Claims{
UserID: uid,
RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl))},
}
return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}


func ParseToken(secret, tok string) (*Claims, error) {
t, err := jwt.ParseWithClaims(tok, &Claims{}, func(t *jwt.Token)(interface{}, error){ return []byte(secret), nil })
if err != nil { return nil, err }
c, ok := t.Claims.(*Claims)
if !ok || !t.Valid { return nil, errors.New("invalid token") }
return c, nil
}