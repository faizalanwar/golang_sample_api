package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func authMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {
		// gin.Context itu adalah objek yang digunakan untuk menyimpan informasi tentang request dan response, serta untuk mengontrol alur eksekusi middleware dan handler. Kita bisa menggunakan gin.Context untuk mengambil data dari request, mengirim data ke response, dan lain-lain sesuai kebutuhan.

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "token required",
			})
			// gin.H itu adalah tipe data yang digunakan untuk menyimpan data dalam bentuk key-value. Kita bisa menggunakan gin.H untuk mengirim data ke response dalam format JSON, seperti yang kita lakukan di sini untuk mengirim pesan error ketika token tidak ditemukan atau token tidak valid.
			c.Abort()
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
		// strings.Replace itu adalah fungsi yang digunakan untuk mengganti bagian dari string dengan string lain. Di sini kita menggunakan strings.Replace untuk menghapus "Bearer " dari header Authorization, sehingga kita hanya mendapatkan tokennya saja. Kita juga bisa menggunakan strings.TrimPrefix untuk melakukan hal yang sama, yaitu menghapus prefix "Bearer " dari header Authorization.

		claims := &Claims{}
		// claims itu adalah objek yang kita buat untuk menyimpan data yang ada di dalam token. Kita menggunakan struct Claims yang sudah kita buat sebelumnya untuk menyimpan data username dan registered claims seperti exp (expiration time) dan iat (issued at). Kita juga bisa menambahkan field lain di dalam struct Claims sesuai kebutuhan, seperti email, role, dan lain-lain.

		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			func(token *jwt.Token) (interface{}, error) {
				return jwtKey, nil
			},
			// jwt.ParseWithClaims itu adalah fungsi yang digunakan untuk memparsing token dan mengambil data yang ada di dalam token ke dalam struct Claims yang sudah kita buat. Fungsi ini akan mengembalikan token yang sudah diparsing dan error jika terjadi kesalahan saat parsing. Kita juga harus memberikan fungsi callback yang akan mengembalikan secret key yang digunakan untuk menandatangani token, sehingga fungsi jwt.ParseWithClaims bisa memverifikasi tanda tangan token dengan benar.
		)

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "invalid token",
			})
			c.Abort()
			return
		}

		c.Set("username", claims.Username)
		// c.Set itu adalah fungsi yang digunakan untuk menyimpan data ke dalam gin.Context, sehingga data tersebut bisa diambil di handler atau middleware lain yang dijalankan setelah middleware ini. Di sini kita menyimpan username yang ada di dalam claims ke dalam gin.Context dengan key "username", sehingga kita bisa mengambil username tersebut di handler atau middleware lain sesuai kebutuhan.
		// ini di simpen di local storage?
		c.Next()
	}
}
