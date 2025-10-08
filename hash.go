package main

import (
    "fmt"
    "golang.org/x/crypto/bcrypt"
)

func main() {
    password := []byte("12345678")
    hash, _ := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
    fmt.Println(string(hash))
}
