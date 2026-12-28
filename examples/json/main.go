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
	response, err := client.SearchReports(ctx, &makerhook.SearchReportsParams{Q: makerhook.String("cosmetics")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(response.Body))
}
