package main

import (
	"fmt"

	"github.com/vlnguyen910/goble/internal/connstr"
)

const connectionString = "sqlite:///home/owen/data/app.db?mode=ro"

func main() {
	connConfig, err := connstr.Parse(connectionString)
	if err != nil {
		fmt.Println(err.Error())
	}
	fmt.Printf("%+v\n", connConfig)
}
