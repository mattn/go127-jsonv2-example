package main

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	var u User
	err := json.Unmarshal([]byte(`{"name":"mattn","name":"dup"}`), &u)
	fmt.Println("duplicate key:", err)

	u = User{Name: "mattn", Age: 40}
	b, err := json.Marshal(u, jsontext.WithIndent("  "))
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
}
