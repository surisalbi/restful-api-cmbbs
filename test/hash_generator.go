package main

import (
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// Ganti "password_anda_di_sini" dengan password yang Anda inginkan untuk guru/siswa
const passwordToHash = "rahasia123"

func main() {
	// Generate hash menggunakan bcrypt
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(passwordToHash), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("Gagal membuat hash:", err)
	}

	hashedPassword := string(hashedBytes)

	fmt.Printf("Password Asli: %s\n", passwordToHash)
	fmt.Printf("Password Hash (SIMPAN INI DI DATABASE): %s\n", hashedPassword)
}