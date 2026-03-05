package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	dir, err := os.Getwd()

	path := filepath.Join(dir, "rates.json")
	data, err := os.ReadFile(path)
	check(err)

	type ExchangeRates struct {
		Base  string             `json:"base"`
		Date  string             `json:"date"`
		Rates map[string]float64 `json:"rates"`
	}

	var jsonData ExchangeRates

	if err := json.Unmarshal(data, &jsonData); err != nil {
		panic(err)
	}

	if len(os.Args) < 3 {
		fmt.Println("Usage: convert <value_brl> <to_currency>")
		return
	}

	args := os.Args[1:]
	value := args[0]
	currency := strings.ToUpper(args[1])

	rate := jsonData.Rates[currency]
	floatValue, err := strconv.ParseFloat(value, 64)

	if err != nil {
		fmt.Println("Argument value is not a number")
	}

	fmt.Printf("%.2f\n", rate*floatValue)

}
