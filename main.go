package main

import (
	"fmt"
)

func main() {
	fmt.Println("Список пользователей:")
	Create("Bezhan", "123")
	Create("Umar", "456")

	Get()
}

type User struct {
	ID       int64
	Name     string
	Password string
}

var users = make(map[int64]User)
var lastID int64 = 0

func Create(name string, password string) {
	// Тут id функция ставит сама последнее число в мапе +1
	lastID++
	u := User{
		ID:       lastID,
		Name:     name,
		Password: password,
	}

	users[lastID] = u
	fmt.Println("Пользователь создан:", u)
}

func Get() {
	fmt.Println("Список пользователей:")
	for _, user := range users {
		fmt.Println(user)
	}
}