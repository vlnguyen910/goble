package main

import (
	"fmt"

	"github.com/vlnguyen910/goble/internal/connstr"
)

// const connectionString = "postgres://smurl:smurl_dev@localhost:5432/smurl?sslmode=disable"
const connectionString = "postgres://owen@localhost/shop?sslmode=require&connect_timeout=10"

func main() {
	connConfig, err := connstr.PraseConn(connectionString)
	if err != nil {
		fmt.Println(err.Error())
	}
	fmt.Println(connConfig)
}
