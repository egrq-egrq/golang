package main

import (
    "crypto/rand"
    "fmt"
    "io"
)

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ9123456789!@#$%^&*()_+=-[]{}|;:,./<>?"

func generatePassword(length int) (string, error) {
    b := make([]byte, length)
    if _, err := io.ReadFull(rand.Reader, b); err != nil {
        return "", fmt.Errorf("ошибка чтения случайных байтов: %w", err)
    }
    for i := range b {
        b[i] = letterBytes[int(b[i])%len(letterBytes)]
    }
    return string(b), nil
}

func main() {
    passwordLength := 30 // 99999999999999
    password, err := generatePassword(passwordLength)
    if err != nil {
        fmt.Printf("Ошибка генерации пароля: %v\n", err)
        return
    }
    fmt.Println(password)
}
