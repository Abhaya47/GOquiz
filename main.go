package main

import (
	"fmt"
)

type User struct {
	ID       int
	Username string
	Email    string
}

func updateUsername(u *User, name string) {
	u.Username = name
}

func main() {
	u := User{
		ID:       1,
		Username: "abhay47",
		Email:    "abhaya.mail.com",
	}
	updateUsername(&u, "newname")
	fmt.Println(u.Username)
	var u2 *User
	fmt.Println(u2)
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(result)
	}
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by 0")
	}
	result := a / b

	return result, nil
}
