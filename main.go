package main

import (
	"fmt"

	"github.com/vlnguyen910/goble/internal/connstr"
)

const connectionString = "postgresql://neondb_owner:REDACTED@ep-frosty-pond-a1rlkhwn-pooler.ap-southeast-1.aws.neon.tech/neondb?sslmode=require&channel_binding=require"

func main() {
	connConfig, err := connstr.Parse(connectionString)
	if err != nil {
		fmt.Println(err.Error())
	}
	fmt.Printf("%+v\n", connConfig)
}
