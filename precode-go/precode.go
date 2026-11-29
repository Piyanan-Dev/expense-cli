package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
)

type Expense struct {
	Amount   float64
	Category string
}

const filename = "test2.json"

func (e *Expense) Format() {
	fmt.Sprintf("add %.2f %s", e.Amount, e.Category)
}

func load() ([]Expense, error) {
	raw, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrExist) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	var list []Expense
	err = json.Unmarshal(raw, &list)
	if err != nil {
		return nil, err
	}
	return list, err
}

func Save(e []Expense) error {
	data, err := json.MarshalIndent(e, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Error : ")
		return
	}
	if len(os.Args) < 4 {
		fmt.Println("Error : ")
		return
	}
	command := os.Args
	amount :=  command
	if err != nil {
		fmt.Println("Error : ")
		return
	}
	if command < 0 {
		fmt.Println("Error : ")
		return
	}

	switch
}
