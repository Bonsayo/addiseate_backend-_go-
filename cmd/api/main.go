package main

import (
	"fmt"
)

func temp(c float64) float64 {
	return c*9/5 + 32
}

func tempappernce(temp float64) bool {
	return temp > 0
}

func main() {
	fmt.Println(temp(10))
	fmt.Println(tempappernce(10))
}
