# expense-cli

A simple command-line expense tracker written in Go.
Data is stored in a local JSON file.

## Usage

    go run . add 50 food
    go run . list
    go run . total
    go run . total food

## Tests

    go test ./...
