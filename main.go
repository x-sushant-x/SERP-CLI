package main

import (
	"github.com/joho/godotenv"
	"github.com/x-sushant-x/serp_cli/cmd"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}
}

func main() {
	cmd.Execute()
}
