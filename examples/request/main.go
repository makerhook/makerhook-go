package main

import (
	"context"
	"fmt"
	"log"

	"github.com/makerhook/makerhook-go"
)

func main() {
	client, err := makerhook.NewClient("", nil) // reads MAKERHOOK_API_KEY, if set
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	response, err := client.Request(ctx, "GET", "/sectors", nil)
	if apiError, ok := makerhook.IsAPIError(err); ok {
		log.Fatalf("HTTP %d: %s", apiError.StatusCode, apiError.Message)
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(response.Body))
}
