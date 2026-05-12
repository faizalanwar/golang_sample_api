package main

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte("my_secret_key")

type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// jwt registered claims itu adalah claim yang sudah didefinisikan oleh JWT, seperti exp (expiration time), iat (issued at), dan lain-lain. Kita bisa menggunakan registered claims ini untuk mengatur waktu kadaluarsa token, waktu pembuatan token, dan lain-lain.
func GenerateJWT(username string) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	// claims itu adalah data yang ingin kita simpan di dalam token. Kita bisa menyimpan data apa saja di dalam claims, seperti username, email, role, dan lain-lain sesuai kebutuhan. Di sini kita menyimpan username di dalam claims.
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// HS256 itu adalah algoritma yang digunakan untuk menandatangani token. Kita bisa menggunakan algoritma lain seperti RS256, ES256, dan lain-lain sesuai kebutuhan.
	// jwt.NewWithClaims itu adalah fungsi yang digunakan untuk membuat token baru dengan claims yang sudah kita buat. Fungsi ini akan mengembalikan token yang sudah dibuat, tapi belum ditandatangani.
	return token.SignedString(jwtKey)
	// token.SignedString itu adalah fungsi yang digunakan untuk menandatangani token dengan secret key yang
}
