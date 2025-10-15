package main

import (
	"encoding/json"
	"fmt"
)

type Data struct {
	Num1 int     `json:"num1"`
	Num2 float64 `json:"num2"`
}

func main() {
	data := []byte(`{"num1": 42, "num2": 3.14}`)

	var d Data
	json.Unmarshal(data, &d)

	fmt.Printf("Num1: %d, Type: %T\n", d.Num1, d.Num1)
	fmt.Printf("Num2: %f, Type: %T\n", d.Num2, d.Num2)
}
