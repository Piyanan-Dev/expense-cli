package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
)

const filename = "expense.json"

type Expense struct {
	Amount   float64
	Category string
}

func load() ([]Expense, error) {
	raw, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		return []Expense{}, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Expense
	err = json.Unmarshal(raw, &list)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func save(list []Expense) error {
	data, err := json.MarshalIndent(list, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: add <amound> <category> | list | total [category]")
		return
	}
	switch os.Args[1] {
	case "add":
		if len(os.Args) < 4 {
			fmt.Println("usage: add <amount> <category>")
			return
		}
		amount, err := strconv.ParseFloat(os.Args[2], 64)
		if err != nil {
			fmt.Println("Invalid amount:", os.Args[2])
			return
		}
		if amount <= 0 {
			fmt.Println("amount must be positive")
			return
		}
		list, err := load()
		if err != nil {
			fmt.Print("Load Err", err)
			return
		}
		e := Expense{Amount: amount, Category: os.Args[3]}
		list = append(list, e)
		err = save(list)
		if err != nil {
			fmt.Println("Save Err:", err)
			return
		}
		fmt.Printf("added: %.2f %s", amount, os.Args[3])
	case "list":
		list, err := load()
		if err != nil {
			fmt.Print("Load Err", err)
			return
		}
		if len(list) == 0 {
			fmt.Println("no expenses yet")
			return
		}
		for i, expense := range list {
			fmt.Printf("%d. %.2f %s\n", i+1, expense.Amount, expense.Category)
		}
	case "total":
		list, err := load()
		if err != nil {
			fmt.Print("Load Err", err)
			return
		}

		if len(os.Args) > 2 {
			var count float64 = 0
			for _, expense := range list {
				{
					if os.Args[2] == expense.Category {
						count += expense.Amount
					}
				}
			}
			fmt.Printf("total %s: %.2f", os.Args[2], count)
			return
		}
		var count float64 = 0
		for _, expense := range list {
			{
				count += expense.Amount
			}
		}
		fmt.Printf("total: %.2f", count)
	default:
		fmt.Println("unknown command:", os.Args[1])
	}
}
