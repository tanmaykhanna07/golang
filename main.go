package main

import "fmt"

func main() {
	prices := make(map[string]int)
	prices["coffee"] = 80
	prices["sandwich"] = 120
	prices["juice"] = 60

	_, exists := prices["burger"]
	if !exists {
		fmt.Println("Burger not listed")

	}
	for item, price := range prices {
		fmt.Printf("%s's price is %d\n", item, price)
		
	}
}
