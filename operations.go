// Code generated from the Makerhook OpenAPI document. DO NOT EDIT.

package makerhook

import "context"

// CompareReports — Compare reports. Same indicator side by side in several reports bought: the best matching table of each, with its unit and source. Values are never converted.
//
// GET /account/compare
func (c *Client) CompareReports(ctx context.Context, params *CompareReportsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["compare_reports"], params.params(), options)
}

// GetReport — Get a report. Public page of one report: summary, opening of the key takeaways, table of contents, formats. The full text is only available to buyers.
//
// GET /reports/{slug}
func (c *Client) GetReport(ctx context.Context, params *GetReportParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_report"], params.params(), options)
}

// GetReportFiles — Get report files. Files of a report bought: names and sizes, or a personal download link valid for a few minutes when file is given. To answer a question, search_report and read_report_section cost far fewer tokens than a file.
//
// GET /account/reports/{report}/files
func (c *Client) GetReportFiles(ctx context.Context, params *GetReportFilesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_report_files"], params.params(), options)
}

// GetReportOutline — Get a report outline. Table of contents of one report bought, with the pages and the estimated tokens of each section. Read it first, then only the sections that answer the question.
//
// GET /account/reports/{report}/outline
func (c *Client) GetReportOutline(ctx context.Context, params *GetReportOutlineParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_report_outline"], params.params(), options)
}

// GetReportTable — Read a table or chart. Exact figures of one table or chart of a report bought, with its unit and source. Columns, rows and years can be filtered to return only what is needed.
//
// GET /account/reports/{report}/tables/{table}
func (c *Client) GetReportTable(ctx context.Context, params *GetReportTableParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["get_report_table"], params.params(), options)
}

// ListCompanies — List companies. Companies covered by at least one report, in alphabetical order. The slug is the value of the company filter.
//
// GET /companies
func (c *Client) ListCompanies(ctx context.Context, params *ListCompaniesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_companies"], params.params(), options)
}

// ListMyReports — List my reports. Reports bought by the logged-in customer or shared with them, most recent first: licence, dates, state of access, languages that can be read, formula bought (pdf or pdf_sources) and, for a PDF-only report, the page to complete it (upgrade_…
//
// GET /account/reports
func (c *Client) ListMyReports(ctx context.Context, params *ListMyReportsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_my_reports"], params.params(), options)
}

// ListMyRequests — List my report requests. Reports the logged-in customer has asked Makerhook for with request_report, most recent first: subject, status and, once accepted, the publication date we aim for. Requests sent without the account are not listed.
//
// GET /account/requests
func (c *Client) ListMyRequests(ctx context.Context, params *ListMyRequestsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_my_requests"], params.params(), options)
}

// ListReportSources — List sources. Sources cited by a report bought, with their publisher and the tables that use them.
//
// GET /account/reports/{report}/sources
func (c *Client) ListReportSources(ctx context.Context, params *ListReportSourcesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_report_sources"], params.params(), options)
}

// ListReportTables — List tables and charts. Tables and charts of a report bought: title, unit, columns and page. Read the figures with get_report_table.
//
// GET /account/reports/{report}/tables
func (c *Client) ListReportTables(ctx context.Context, params *ListReportTablesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_report_tables"], params.params(), options)
}

// ListReportTypes — List report types. All report types. The code is the value of the type filter.
//
// GET /report-types
func (c *Client) ListReportTypes(ctx context.Context, params *ListReportTypesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_report_types"], params.params(), options)
}

// ListSectors — List sectors. All sectors, parents first. The slug is the value of the sector filter.
//
// GET /sectors
func (c *Client) ListSectors(ctx context.Context, params *ListSectorsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["list_sectors"], params.params(), options)
}

// ReadReportPages — Read pages. Text of a range of PDF pages of a report bought, within a token budget. Follow next_cursor to read the rest.
//
// GET /account/reports/{report}/pages
func (c *Client) ReadReportPages(ctx context.Context, params *ReadReportPagesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["read_report_pages"], params.params(), options)
}

// ReadReportSection — Read a section. Text of one section of a report bought, within a token budget. Follow next_cursor to read the rest.
//
// GET /account/reports/{report}/sections/{section}
func (c *Client) ReadReportSection(ctx context.Context, params *ReadReportSectionParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["read_report_section"], params.params(), options)
}

// RequestReport — Request a report. Send our team a request for a report that is not in the catalogue. It is free and without commitment. The team replies by email; an accepted report is planned within 7 days, then sold like any other. At most 3 requests a day for one email…
//
// POST /feedback
func (c *Client) RequestReport(ctx context.Context, params *RequestReportParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["request_report"], params.params(), options)
}

// SearchReport — Search in my reports. Find passages, tables and charts in the reports bought, with the page and section of each. The cheapest way to answer a precise question: only the passages found are returned.
//
// GET /account/search
func (c *Client) SearchReport(ctx context.Context, params *SearchReportParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["search_report"], params.params(), options)
}

// SearchReports — Search reports. Search published and forthcoming reports. All filters are optional and combined; several values of one filter mean any of them.
//
// GET /reports
func (c *Client) SearchReports(ctx context.Context, params *SearchReportsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["search_reports"], params.params(), options)
}

// endpoints lists every documented operation by its snake_case name.
var endpoints = map[string]endpoint{
	"compare_reports":     {path: "/account/compare", methods: []string{"GET"}, json: true, required: []string{"reports", "indicator"}},
	"get_report":          {path: "/reports/{slug}", methods: []string{"GET"}, json: true, required: []string{"slug"}},
	"get_report_files":    {path: "/account/reports/{report}/files", methods: []string{"GET"}, json: true, required: []string{"report"}},
	"get_report_outline":  {path: "/account/reports/{report}/outline", methods: []string{"GET"}, json: true, required: []string{"report"}},
	"get_report_table":    {path: "/account/reports/{report}/tables/{table}", methods: []string{"GET"}, json: true, required: []string{"report", "table"}},
	"list_companies":      {path: "/companies", methods: []string{"GET"}, json: true, required: []string{}},
	"list_my_reports":     {path: "/account/reports", methods: []string{"GET"}, json: true, required: []string{}},
	"list_my_requests":    {path: "/account/requests", methods: []string{"GET"}, json: true, required: []string{}},
	"list_report_sources": {path: "/account/reports/{report}/sources", methods: []string{"GET"}, json: true, required: []string{"report"}},
	"list_report_tables":  {path: "/account/reports/{report}/tables", methods: []string{"GET"}, json: true, required: []string{"report"}},
	"list_report_types":   {path: "/report-types", methods: []string{"GET"}, json: true, required: []string{}},
	"list_sectors":        {path: "/sectors", methods: []string{"GET"}, json: true, required: []string{}},
	"read_report_pages":   {path: "/account/reports/{report}/pages", methods: []string{"GET"}, json: true, required: []string{"report", "from_page", "to_page"}},
	"read_report_section": {path: "/account/reports/{report}/sections/{section}", methods: []string{"GET"}, json: true, required: []string{"report", "section"}},
	"request_report":      {path: "/feedback", methods: []string{"POST"}, json: true, required: []string{"subject", "email", "consent"}},
	"search_report":       {path: "/account/search", methods: []string{"GET"}, json: true, required: []string{"query"}},
	"search_reports":      {path: "/reports", methods: []string{"GET"}, json: true, required: []string{}},
}
