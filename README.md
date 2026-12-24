package main

import (
	"fmt"
	"unicode/utf8"
)

var city = "Addis Ababa"
var wedone int
var medo float64
var sodo string
var a = 10
var b = 20.3

const (
	pending = iota
	pripering
	organizing
	sending
	we
	done
	show
)

func main() {
	country := "Ethiopia"
	town := "wedonesowaht "

	var customername = "Bonsa"
	fmt.Println("Welcome to addis eats API")
	fmt.Println("City:", city)
	fmt.Println("Country:", country)
	fmt.Println("Quantity: ", wedone, "Persent:", medo, "Name:", sodo)
	fmt.Println(customername == "")
	fmt.Println(pending, we, show)
	fmt.Println(len(town))
	fmt.Println(utf8.RuneCountInString(town))
	fmt.Println(b + float64(a))

	age := 20
	if age >= 18 {
		fmt.Println("You are young dude")
	}
	fmt.Println("your old dude")

	activeOrder := 2

	for activeOrder  {
		fmt.Println("So What use")
	}
}