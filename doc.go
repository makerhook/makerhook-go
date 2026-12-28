// Package makerhook is the official Go SDK for the Makerhook API (https://makerhook.com).
//
// Search market research reports and companies without a key; read the reports you bought with one.
//
// Create one client and reuse it:
//
//	client, err := makerhook.NewClient("", nil) // reads MAKERHOOK_API_KEY, if set
//	response, err := client.SearchReports(ctx, ...)
//
// Every documented endpoint has a typed method; Client.Request reaches any other path.
package makerhook
