package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"regexp"
	"strconv"
)

// optional minus sign, one or more digits, a dot, then exactly two digits
var amountFormat = regexp.MustCompile(`^-?\d+\.\d{2}$`)

type Coin struct {
	Name  string
	Value int
}

type ChangeResponse struct {
	Cents int            `json:"cents"`
	Coins map[string]int `json:"coins"`
}

var coins = []Coin{
	{"quarter", 25},
	{"dime", 10},
	{"nickel", 5},
	{"penny", 1},
}

func makeChange(cents int) map[string]int {
	result := map[string]int{}

	for _, coin := range coins {
		count := cents / coin.Value
		cents = cents % coin.Value

		if count > 0 {
			result[coin.Name] = count
		}
	}

	return result
}

func health(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "Server is up and running. Send change amounts in a url-encoded way to /URL with a variable called amount\n")
}

func urlEncoding(w http.ResponseWriter, req *http.Request) {
	amount := req.URL.Query().Get("amount")

	if amount == "" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Enter a proper value using query parameter: 'amount'\n")
		return
	}

	if !amountFormat.MatchString(amount) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "amount must be in the format Y.XX (for example 1.37 or 0.05)\n")
		return
	}

	dollars, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "amount must be a number\n")
		return
	}

	cents := int(math.Round(dollars * 100))

	if cents < 0 {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "amount can't be negative\n")
		return
	}

	response := ChangeResponse{
		Cents: cents,
		Coins: makeChange(cents),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/health", health)
	http.HandleFunc("/URL", urlEncoding)

	err := http.ListenAndServe(":8090", nil)
	if err != nil {
		log.Fatal(err)
	}
}