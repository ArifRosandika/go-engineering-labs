package main

import (
	"context"
	"fmt"
	"github.com/arifrosandika/orders-api/applications"
)

func main() {
	app := applications.New()

	err := app.Start(context.TODO())
	if err != nil {
		fmt.Println("failed to start app", err)
	}
}