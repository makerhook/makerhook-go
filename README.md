# Makerhook Go SDK

The official Go SDK for the [Makerhook](https://makerhook.com) market research API.

Search market research reports and companies without a key; read the reports you bought with one.

The SDK exposes **17 typed methods**, one per documented endpoint, plus a generic `Request()`. It has no dependencies outside the standard library.

## Requirements

- Go 1.22 or newer

## Installation

```sh
go get github.com/makerhook/makerhook-go
```

## API key (optional)

Searching reports, sectors, report types and companies, and requesting a report, works without a key. The methods that read your account (`/account/…` paths) need one: [sign up for Makerhook](https://makerhook.com/en/account) or sign in, then create it from the [dashboard](https://makerhook.com/en/account/mcp). `NewClient("", nil)` reads the `MAKERHOOK_API_KEY` environment variable, if set.

## Quick start

```go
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
	data, err := response.Map()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(data)
}
```

Parameter structs mirror the [API reference](https://makerhook.com/en/api-mcp/reference). Required fields are plain values; optional fields are pointers — use `makerhook.String`, `makerhook.Float`, `makerhook.Int` and `makerhook.Bool`.

Decode into your own types with `response.Decode(&value)`.

## HTTP methods

Each method uses the HTTP verb of its endpoint. `GET` and `DELETE` send parameters in the query string; `POST` and `PATCH` send them as a JSON body. Null values are never sent.

## Any endpoint

```go
response, err := client.Request(ctx, "GET", "/sectors", nil)
```

## Errors

```go
response, err := client.SearchReports(ctx, &makerhook.SearchReportsParams{Q: makerhook.String("cosmetics")})
if apiError, ok := makerhook.IsAPIError(err); ok {
	log.Printf("HTTP %d %s: %s", apiError.StatusCode, apiError.Code, apiError.Message) // e.g. 404 not_found
}
```

| Error | When |
| --- | --- |
| `*ConfigurationError` | Invalid options or unsupported method. |
| `*SerializationError` | A required parameter is missing or a value can't be sent. |
| `*TransportError` | Network failure, timeout or cancelled context (`errors.Is(err, context.DeadlineExceeded)`). |
| `*APIError` | Non-2xx status (`StatusCode`, `Message`, `Code`, `Response`). `Code` is the API's `error.code`, such as `unauthorized`, `rate_limited` or `not_found` (empty when absent). |
| `*ResponseDecodingError` | A success response could not be decoded. |

## Retries

Requests are retried up to 3 times after a network error, a `408`, `500`, `502`, `503` or `504`. Other statuses, such as `400`, `401`, `404` or `429`, and client-side timeouts are not retried: a `429` says in `Retry-After` how long to wait, so waiting is left to you. The delay starts at 1 second and grows 1.5× per retry (capped at 30 seconds); a `Retry-After` header wins.

```go
client, err := makerhook.NewClient("", &makerhook.ClientOptions{
	MaxRetries: 5,                      // negative disables retries
	RetryDelay: 500 * time.Millisecond,
})

// or for one request
response, err := client.SearchReports(ctx, &makerhook.SearchReportsParams{Q: makerhook.String("cosmetics")}, makerhook.WithMaxRetries(0))
```

## Batch requests

`makerhook.Batch` runs a function per item with at most 10 calls in flight and returns one `BatchResult` per item, in input order. A failing item never stops the others.

```go
inputs := []string{"cosmetics", "insurance", "luxury"}
results := makerhook.Batch(ctx, inputs, 5, func(ctx context.Context, value string) (*makerhook.Response, error) {
	return client.SearchReports(ctx, &makerhook.SearchReportsParams{Q: makerhook.String(value)})
})
for _, result := range results {
	if result.Err != nil {
		log.Printf("%s: %v", inputs[result.Index], result.Err)
		continue
	}
	fmt.Println(string(result.Value.Body))
}
```

| Constant | Default | Description |
| --- | --- | --- |
| `DefaultConcurrency` | `10` | Tasks run at the same time by batch |
| `DefaultTimeout` | `120 * time.Second` | Request timeout |
| `MaxRetries` | `3` | Retry attempts after a network error, a 408/5xx |
| `RetryBackoffFactor` | `1.5` | Exponential backoff multiplier |
| `DefaultRetryDelay` | `time.Second` | Delay before the first retry |

## Timeouts and custom HTTP clients

```go
client, err := makerhook.NewClient("", &makerhook.ClientOptions{
	Timeout:    60 * time.Second, // default 120 s; negative disables
	HTTPClient: &http.Client{Transport: myTransport},
})
```

Every method also honours the deadline and cancellation of the `context.Context` you pass.

## Endpoints

17 methods, generated from the [OpenAPI document](https://api.makerhook.com/v1/openapi.json).

| Method | HTTP | Description |
| --- | --- | --- |
| `CompareReports` | GET `/account/compare` | Same indicator side by side in several reports bought: the best matching table of each, with its unit and source. Values are never converte… |
| `GetReport` | GET `/reports/{slug}` | Public page of one report: summary, opening of the key takeaways, table of contents, formats. The full text is only available to buyers. |
| `GetReportFiles` | GET `/account/reports/{report}/files` | Files of a report bought: names and sizes, or a personal download link valid for a few minutes when file is given. To answer a question, se… |
| `GetReportOutline` | GET `/account/reports/{report}/outline` | Table of contents of one report bought, with the pages and the estimated tokens of each section. Read it first, then only the sections that… |
| `GetReportTable` | GET `/account/reports/{report}/tables/{table}` | Exact figures of one table or chart of a report bought, with its unit and source. Columns, rows and years can be filtered to return only wh… |
| `ListCompanies` | GET `/companies` | Companies covered by at least one report, in alphabetical order. The slug is the value of the company filter. |
| `ListMyReports` | GET `/account/reports` | Reports bought by the logged-in customer or shared with them, most recent first: licence, dates, state of access, languages that can be rea… |
| `ListMyRequests` | GET `/account/requests` | Reports the logged-in customer has asked Makerhook for with request_report, most recent first: subject, status and, once accepted, the publ… |
| `ListReportSources` | GET `/account/reports/{report}/sources` | Sources cited by a report bought, with their publisher and the tables that use them. |
| `ListReportTables` | GET `/account/reports/{report}/tables` | Tables and charts of a report bought: title, unit, columns and page. Read the figures with get_report_table. |
| `ListReportTypes` | GET `/report-types` | All report types. The code is the value of the type filter. |
| `ListSectors` | GET `/sectors` | All sectors, parents first. The slug is the value of the sector filter. |
| `ReadReportPages` | GET `/account/reports/{report}/pages` | Text of a range of PDF pages of a report bought, within a token budget. Follow next_cursor to read the rest. |
| `ReadReportSection` | GET `/account/reports/{report}/sections/{section}` | Text of one section of a report bought, within a token budget. Follow next_cursor to read the rest. |
| `RequestReport` | POST `/feedback` | Send our team a request for a report that is not in the catalogue. It is free and without commitment. The team replies by email; an accepte… |
| `SearchReport` | GET `/account/search` | Find passages, tables and charts in the reports bought, with the page and section of each. The cheapest way to answer a precise question: o… |
| `SearchReports` | GET `/reports` | Search published and forthcoming reports. All filters are optional and combined; several values of one filter mean any of them. |

## All Makerhook SDKs

| SDK | Package | Install |
| --- | --- | --- |
| Node.js | [`@makerhook/sdk`](https://www.npmjs.com/package/@makerhook/sdk) | `npm install @makerhook/sdk` |
| Python | [`makerhook`](https://pypi.org/project/makerhook/) | `pip install makerhook` |
| Go | [`makerhook-go`](https://pkg.go.dev/github.com/makerhook/makerhook-go) | `go get github.com/makerhook/makerhook-go` |
| .NET | [`Makerhook`](https://www.nuget.org/packages/Makerhook) | `dotnet add package Makerhook` |
| Ruby | [`makerhook`](https://rubygems.org/gems/makerhook) | `gem install makerhook` |
| PHP | [`makerhook/sdk`](https://packagist.org/packages/makerhook/sdk) | `composer require makerhook/sdk` |
| Java | [`makerhook-java`](https://github.com/makerhook/makerhook-java) | build from source, see its README |
| CLI | [`@makerhook/cli`](https://www.npmjs.com/package/@makerhook/cli) | `npm install -g @makerhook/cli` |
| MCP server | [`@makerhook/mcp`](https://www.npmjs.com/package/@makerhook/mcp) | `npx -y @makerhook/mcp` |

## License

MIT — see [LICENSE](LICENSE).
