// Code generated from the Makerhook OpenAPI document. DO NOT EDIT.

package makerhook

// CompareReportsParams holds the parameters of CompareReports (GET /account/compare).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type CompareReportsParams struct {
	// Slugs of the reports to read, from the buyer's account.
	Reports []string `json:"reports" api:"reports,required"`
	// Indicator to compare across reports.
	Indicator string `json:"indicator" api:"indicator,required"`
	// Keep only content from this year on.
	YearFrom *int64 `json:"year_from" api:"year_from"`
	// Keep only content up to this year.
	YearTo *int64 `json:"year_to" api:"year_to"`
	// Maximum number of items returned. Default: 10.
	Limit *int64 `json:"limit" api:"limit"`
	// Language of the report to read; by default the language bought, English first when both are. Allowed values: en, fr.
	Language *string `json:"language" api:"language"`
}

func (p *CompareReportsParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 6)
	if p.Reports != nil {
		values = append(values, param{"reports", p.Reports})
	}
	if p.Indicator != "" {
		values = append(values, param{"indicator", p.Indicator})
	}
	if p.YearFrom != nil {
		values = append(values, param{"year_from", *p.YearFrom})
	}
	if p.YearTo != nil {
		values = append(values, param{"year_to", *p.YearTo})
	}
	if p.Limit != nil {
		values = append(values, param{"limit", *p.Limit})
	}
	if p.Language != nil {
		values = append(values, param{"language", *p.Language})
	}
	return values
}

// GetReportParams holds the parameters of GetReport (GET /reports/{slug}).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type GetReportParams struct {
	// Slug of the report, as returned by the API or as shown in the address of its page.
	Slug string `json:"slug" api:"slug,required"`
	// Language of names, titles and page addresses. Allowed values: en, fr. Default: "en".
	Lang *string `json:"lang" api:"lang"`
}

func (p *GetReportParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 2)
	if p.Slug != "" {
		values = append(values, param{"slug", p.Slug})
	}
	if p.Lang != nil {
		values = append(values, param{"lang", *p.Lang})
	}
	return values
}

// GetReportFilesParams holds the parameters of GetReportFiles (GET /account/reports/{report}/files).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type GetReportFilesParams struct {
	// Slug of a report from list_my_reports.
	Report string `json:"report" api:"report,required"`
	// File to download, as returned in the list, e.g. "en:pdf". Without it, the files are only listed.
	File *string `json:"file" api:"file"`
}

func (p *GetReportFilesParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 2)
	if p.Report != "" {
		values = append(values, param{"report", p.Report})
	}
	if p.File != nil {
		values = append(values, param{"file", *p.File})
	}
	return values
}

// GetReportOutlineParams holds the parameters of GetReportOutline (GET /account/reports/{report}/outline).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type GetReportOutlineParams struct {
	// Slug of a report from list_my_reports.
	Report string `json:"report" api:"report,required"`
	// Language of the report to read; by default the language bought, English first when both are. Allowed values: en, fr.
	Language *string `json:"language" api:"language"`
	// Deepest section level returned, from 1 to 3. Default: 2.
	Depth *int64 `json:"depth" api:"depth"`
	// Also list the tables, charts or sources of each section. Allowed values: tables, charts, sources. Default: [].
	Include []string `json:"include" api:"include"`
}

func (p *GetReportOutlineParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 4)
	if p.Report != "" {
		values = append(values, param{"report", p.Report})
	}
	if p.Language != nil {
		values = append(values, param{"language", *p.Language})
	}
	if p.Depth != nil {
		values = append(values, param{"depth", *p.Depth})
	}
	if p.Include != nil {
		values = append(values, param{"include", p.Include})
	}
	return values
}

// GetReportTableParams holds the parameters of GetReportTable (GET /account/reports/{report}/tables/{table}).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type GetReportTableParams struct {
	// Slug of a report from list_my_reports.
	Report string `json:"report" api:"report,required"`
	// Table id, printed name (Table 13, Chart 2) or exact title.
	Table string `json:"table" api:"table,required"`
	// Language of the report to read; by default the language bought, English first when both are. Allowed values: en, fr.
	Language *string `json:"language" api:"language"`
	// Format of the returned rows. Allowed values: json, csv, markdown. Default: "json".
	Format *string `json:"format" api:"format"`
	// Columns to keep, by header name; the table's own order is kept.
	Columns []string `json:"columns" api:"columns"`
	// Words searched in the first column; only matching rows are returned.
	Rows *string `json:"rows" api:"rows"`
	// Keep only content from this year on.
	YearFrom *int64 `json:"year_from" api:"year_from"`
	// Keep only content up to this year.
	YearTo *int64 `json:"year_to" api:"year_to"`
	// Rows returned per call. Default: 50.
	Limit *int64 `json:"limit" api:"limit"`
	// Cursor from the previous answer's next_cursor, to continue reading.
	Cursor *string `json:"cursor" api:"cursor"`
}

func (p *GetReportTableParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 10)
	if p.Report != "" {
		values = append(values, param{"report", p.Report})
	}
	if p.Table != "" {
		values = append(values, param{"table", p.Table})
	}
	if p.Language != nil {
		values = append(values, param{"language", *p.Language})
	}
	if p.Format != nil {
		values = append(values, param{"format", *p.Format})
	}
	if p.Columns != nil {
		values = append(values, param{"columns", p.Columns})
	}
	if p.Rows != nil {
		values = append(values, param{"rows", *p.Rows})
	}
	if p.YearFrom != nil {
		values = append(values, param{"year_from", *p.YearFrom})
	}
	if p.YearTo != nil {
		values = append(values, param{"year_to", *p.YearTo})
	}
	if p.Limit != nil {
		values = append(values, param{"limit", *p.Limit})
	}
	if p.Cursor != nil {
		values = append(values, param{"cursor", *p.Cursor})
	}
	return values
}

// ListCompaniesParams holds the parameters of ListCompanies (GET /companies).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type ListCompaniesParams struct {
	// Words to find in the company name.
	Q *string `json:"q" api:"q"`
	// Page number, from 1. A page past the last one is empty. Default: 1.
	Page *int64 `json:"page" api:"page"`
	// Results per page. Default: 20.
	PerPage *int64 `json:"per_page" api:"per_page"`
	// Language of names, titles and page addresses. Allowed values: en, fr. Default: "en".
	Lang *string `json:"lang" api:"lang"`
}

func (p *ListCompaniesParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 4)
	if p.Q != nil {
		values = append(values, param{"q", *p.Q})
	}
	if p.Page != nil {
		values = append(values, param{"page", *p.Page})
	}
	if p.PerPage != nil {
		values = append(values, param{"per_page", *p.PerPage})
	}
	if p.Lang != nil {
		values = append(values, param{"lang", *p.Lang})
	}
	return values
}

// ListMyReportsParams holds the parameters of ListMyReports (GET /account/reports).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type ListMyReportsParams struct {
	// Words to find in the report title.
	Query *string `json:"query" api:"query"`
	// Only reports bought in this language. Allowed values: en, fr.
	ReportLanguage *string `json:"report_language" api:"report_language"`
	// Sector slug from the catalogue; a sector includes its sub-sectors.
	Sector *string `json:"sector" api:"sector"`
	// Report type code from the catalogue.
	Type *string `json:"type" api:"type"`
	// Only orders placed from this day on (YYYY-MM-DD).
	PurchasedAfter *string `json:"purchased_after" api:"purchased_after"`
	// Only reports whose text can be read here. Default: false.
	ReadableOnly *bool `json:"readable_only" api:"readable_only"`
	// Page number, from 1. Default: 1.
	Page *int64 `json:"page" api:"page"`
	// Results per page. Default: 20.
	PerPage *int64 `json:"per_page" api:"per_page"`
	// Language of titles and page addresses. Allowed values: en, fr. Default: "en".
	Language *string `json:"language" api:"language"`
}

func (p *ListMyReportsParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 9)
	if p.Query != nil {
		values = append(values, param{"query", *p.Query})
	}
	if p.ReportLanguage != nil {
		values = append(values, param{"report_language", *p.ReportLanguage})
	}
	if p.Sector != nil {
		values = append(values, param{"sector", *p.Sector})
	}
	if p.Type != nil {
		values = append(values, param{"type", *p.Type})
	}
	if p.PurchasedAfter != nil {
		values = append(values, param{"purchased_after", *p.PurchasedAfter})
	}
	if p.ReadableOnly != nil {
		values = append(values, param{"readable_only", *p.ReadableOnly})
	}
	if p.Page != nil {
		values = append(values, param{"page", *p.Page})
	}
	if p.PerPage != nil {
		values = append(values, param{"per_page", *p.PerPage})
	}
	if p.Language != nil {
		values = append(values, param{"language", *p.Language})
	}
	return values
}

// ListMyRequestsParams holds the parameters of ListMyRequests (GET /account/requests).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type ListMyRequestsParams struct {
	// Page number, from 1. Default: 1.
	Page *int64 `json:"page" api:"page"`
	// Results per page. Default: 20.
	PerPage *int64 `json:"per_page" api:"per_page"`
}

func (p *ListMyRequestsParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 2)
	if p.Page != nil {
		values = append(values, param{"page", *p.Page})
	}
	if p.PerPage != nil {
		values = append(values, param{"per_page", *p.PerPage})
	}
	return values
}

// ListReportSourcesParams holds the parameters of ListReportSources (GET /account/reports/{report}/sources).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type ListReportSourcesParams struct {
	// Slug of a report from list_my_reports.
	Report string `json:"report" api:"report,required"`
	// Language of the report to read; by default the language bought, English first when both are. Allowed values: en, fr.
	Language *string `json:"language" api:"language"`
	// Only sources of this section's tables.
	Section *string `json:"section" api:"section"`
	// Only sources of this table.
	Table *string `json:"table" api:"table"`
	// Words to find in the publisher name.
	Publisher *string `json:"publisher" api:"publisher"`
	// Maximum number of items returned. Default: 10.
	Limit *int64 `json:"limit" api:"limit"`
	// Cursor from the previous answer's next_cursor, to continue reading.
	Cursor *string `json:"cursor" api:"cursor"`
}

func (p *ListReportSourcesParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 7)
	if p.Report != "" {
		values = append(values, param{"report", p.Report})
	}
	if p.Language != nil {
		values = append(values, param{"language", *p.Language})
	}
	if p.Section != nil {
		values = append(values, param{"section", *p.Section})
	}
	if p.Table != nil {
		values = append(values, param{"table", *p.Table})
	}
	if p.Publisher != nil {
		values = append(values, param{"publisher", *p.Publisher})
	}
	if p.Limit != nil {
		values = append(values, param{"limit", *p.Limit})
	}
	if p.Cursor != nil {
		values = append(values, param{"cursor", *p.Cursor})
	}
	return values
}

// ListReportTablesParams holds the parameters of ListReportTables (GET /account/reports/{report}/tables).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type ListReportTablesParams struct {
	// Slug of a report from list_my_reports.
	Report string `json:"report" api:"report,required"`
	// Language of the report to read; by default the language bought, English first when both are. Allowed values: en, fr.
	Language *string `json:"language" api:"language"`
	// Only tables of this section.
	Section *string `json:"section" api:"section"`
	// Only tables or only charts. Allowed values: table, chart.
	Kind *string `json:"kind" api:"kind"`
	// Words to find in the table titles.
	Query *string `json:"query" api:"query"`
	// Maximum number of items returned. Default: 10.
	Limit *int64 `json:"limit" api:"limit"`
	// Cursor from the previous answer's next_cursor, to continue reading.
	Cursor *string `json:"cursor" api:"cursor"`
}

func (p *ListReportTablesParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 7)
	if p.Report != "" {
		values = append(values, param{"report", p.Report})
	}
	if p.Language != nil {
		values = append(values, param{"language", *p.Language})
	}
	if p.Section != nil {
		values = append(values, param{"section", *p.Section})
	}
	if p.Kind != nil {
		values = append(values, param{"kind", *p.Kind})
	}
	if p.Query != nil {
		values = append(values, param{"query", *p.Query})
	}
	if p.Limit != nil {
		values = append(values, param{"limit", *p.Limit})
	}
	if p.Cursor != nil {
		values = append(values, param{"cursor", *p.Cursor})
	}
	return values
}

// ListReportTypesParams holds the parameters of ListReportTypes (GET /report-types).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type ListReportTypesParams struct {
	// Language of names, titles and page addresses. Allowed values: en, fr. Default: "en".
	Lang *string `json:"lang" api:"lang"`
}

func (p *ListReportTypesParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 1)
	if p.Lang != nil {
		values = append(values, param{"lang", *p.Lang})
	}
	return values
}

// ListSectorsParams holds the parameters of ListSectors (GET /sectors).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type ListSectorsParams struct {
	// Language of names, titles and page addresses. Allowed values: en, fr. Default: "en".
	Lang *string `json:"lang" api:"lang"`
}

func (p *ListSectorsParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 1)
	if p.Lang != nil {
		values = append(values, param{"lang", *p.Lang})
	}
	return values
}

// ReadReportPagesParams holds the parameters of ReadReportPages (GET /account/reports/{report}/pages).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type ReadReportPagesParams struct {
	// Slug of a report from list_my_reports.
	Report string `json:"report" api:"report,required"`
	// Language of the report to read; by default the language bought, English first when both are. Allowed values: en, fr.
	Language *string `json:"language" api:"language"`
	// First PDF page to read, from 1.
	FromPage int64 `json:"from_page" api:"from_page,required"`
	// Last PDF page to read, 50 pages at most per call.
	ToPage int64 `json:"to_page" api:"to_page,required"`
	// Format of the returned text. Allowed values: markdown, text. Default: "markdown".
	Format *string `json:"format" api:"format"`
	// Token budget of the returned text (ceil(characters / 3.5)). A single block larger than the budget is returned whole. Default: 2000.
	MaxTokens *int64 `json:"max_tokens" api:"max_tokens"`
	// Cursor from the previous answer's next_cursor, to continue reading.
	Cursor *string `json:"cursor" api:"cursor"`
}

func (p *ReadReportPagesParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 7)
	if p.Report != "" {
		values = append(values, param{"report", p.Report})
	}
	if p.Language != nil {
		values = append(values, param{"language", *p.Language})
	}
	values = append(values, param{"from_page", p.FromPage})
	values = append(values, param{"to_page", p.ToPage})
	if p.Format != nil {
		values = append(values, param{"format", *p.Format})
	}
	if p.MaxTokens != nil {
		values = append(values, param{"max_tokens", *p.MaxTokens})
	}
	if p.Cursor != nil {
		values = append(values, param{"cursor", *p.Cursor})
	}
	return values
}

// ReadReportSectionParams holds the parameters of ReadReportSection (GET /account/reports/{report}/sections/{section}).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type ReadReportSectionParams struct {
	// Slug of a report from list_my_reports.
	Report string `json:"report" api:"report,required"`
	// Section id, number or exact title.
	Section string `json:"section" api:"section,required"`
	// Language of the report to read; by default the language bought, English first when both are. Allowed values: en, fr.
	Language *string `json:"language" api:"language"`
	// Paragraphs to read, counted from 1 over the text and list blocks, e.g. "2-5" or "3".
	Paragraphs *string `json:"paragraphs" api:"paragraphs"`
	// Include table and chart blocks. Default: true.
	IncludeTables *bool `json:"include_tables" api:"include_tables"`
	// List the sources of the tables read. Default: true.
	IncludeSources *bool `json:"include_sources" api:"include_sources"`
	// Include the blocks of the sub-sections. Default: true.
	IncludeSubsections *bool `json:"include_subsections" api:"include_subsections"`
	// Format of the returned text. Allowed values: markdown, text. Default: "markdown".
	Format *string `json:"format" api:"format"`
	// Token budget of the returned text (ceil(characters / 3.5)). A single block larger than the budget is returned whole. Default: 2000.
	MaxTokens *int64 `json:"max_tokens" api:"max_tokens"`
	// Cursor from the previous answer's next_cursor, to continue reading.
	Cursor *string `json:"cursor" api:"cursor"`
}

func (p *ReadReportSectionParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 10)
	if p.Report != "" {
		values = append(values, param{"report", p.Report})
	}
	if p.Section != "" {
		values = append(values, param{"section", p.Section})
	}
	if p.Language != nil {
		values = append(values, param{"language", *p.Language})
	}
	if p.Paragraphs != nil {
		values = append(values, param{"paragraphs", *p.Paragraphs})
	}
	if p.IncludeTables != nil {
		values = append(values, param{"include_tables", *p.IncludeTables})
	}
	if p.IncludeSources != nil {
		values = append(values, param{"include_sources", *p.IncludeSources})
	}
	if p.IncludeSubsections != nil {
		values = append(values, param{"include_subsections", *p.IncludeSubsections})
	}
	if p.Format != nil {
		values = append(values, param{"format", *p.Format})
	}
	if p.MaxTokens != nil {
		values = append(values, param{"max_tokens", *p.MaxTokens})
	}
	if p.Cursor != nil {
		values = append(values, param{"cursor", *p.Cursor})
	}
	return values
}

// RequestReportParams holds the parameters of RequestReport (POST /feedback).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type RequestReportParams struct {
	// Company, market or question the report should cover.
	Subject string `json:"subject" api:"subject,required"`
	// Whether the subject is a market or one company. Allowed values: market, company. Default: "market".
	SubjectType *string `json:"subject_type" api:"subject_type"`
	// What the report should answer: scope, countries, period, points of interest.
	Details *string `json:"details" api:"details"`
	// Language of the report, as a two-letter code; fr_en for French and English. Allowed values: fr, en, fr_en, ar, bg, bn, ca, cs, da, de, el, es, et, fa, fi, he, hi, hr, hu, id…. Default: "en".
	ReportLanguage *string `json:"report_language" api:"report_language"`
	// Address of the person who asks, for our reply.
	Email string `json:"email" api:"email,required"`
	// Name of the person who asks.
	Name *string `json:"name" api:"name"`
	// Company of the person who asks.
	Company *string `json:"company" api:"company"`
	// Language of our reply. Allowed values: en, fr. Default: "en".
	ContactLanguage *string `json:"contact_language" api:"contact_language"`
	// true once the person has agreed to send this request and their contact details to Makerhook, which uses them to reply.
	Consent bool `json:"consent" api:"consent,required"`
}

func (p *RequestReportParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 9)
	if p.Subject != "" {
		values = append(values, param{"subject", p.Subject})
	}
	if p.SubjectType != nil {
		values = append(values, param{"subject_type", *p.SubjectType})
	}
	if p.Details != nil {
		values = append(values, param{"details", *p.Details})
	}
	if p.ReportLanguage != nil {
		values = append(values, param{"report_language", *p.ReportLanguage})
	}
	if p.Email != "" {
		values = append(values, param{"email", p.Email})
	}
	if p.Name != nil {
		values = append(values, param{"name", *p.Name})
	}
	if p.Company != nil {
		values = append(values, param{"company", *p.Company})
	}
	if p.ContactLanguage != nil {
		values = append(values, param{"contact_language", *p.ContactLanguage})
	}
	values = append(values, param{"consent", p.Consent})
	return values
}

// SearchReportParams holds the parameters of SearchReport (GET /account/search).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type SearchReportParams struct {
	// Words to find in the reports, in English or French.
	Query string `json:"query" api:"query,required"`
	// Restrict the search to these sections.
	Sections []string `json:"sections" api:"sections"`
	// Only prose blocks, only tables or only charts. Allowed values: text, table, chart.
	ContentType *string `json:"content_type" api:"content_type"`
	// Keep only content from this year on.
	YearFrom *int64 `json:"year_from" api:"year_from"`
	// Keep only content up to this year.
	YearTo *int64 `json:"year_to" api:"year_to"`
	// Maximum number of items returned. Default: 10.
	Limit *int64 `json:"limit" api:"limit"`
	// Neighbouring blocks of the same section added around each passage, from 0 to 3. Default: 0.
	Context *int64 `json:"context" api:"context"`
	// Token budget of the returned text (ceil(characters / 3.5)). A single block larger than the budget is returned whole. Default: 2000.
	MaxTokens *int64 `json:"max_tokens" api:"max_tokens"`
	// Cursor from the previous answer's next_cursor, to continue reading.
	Cursor *string `json:"cursor" api:"cursor"`
	// Slugs of the reports to search; by default all readable reports, the 20 most recent at most.
	Reports []string `json:"reports" api:"reports"`
	// Language of the report to read; by default the language bought, English first when both are. Allowed values: en, fr.
	Language *string `json:"language" api:"language"`
}

func (p *SearchReportParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 11)
	if p.Query != "" {
		values = append(values, param{"query", p.Query})
	}
	if p.Sections != nil {
		values = append(values, param{"sections", p.Sections})
	}
	if p.ContentType != nil {
		values = append(values, param{"content_type", *p.ContentType})
	}
	if p.YearFrom != nil {
		values = append(values, param{"year_from", *p.YearFrom})
	}
	if p.YearTo != nil {
		values = append(values, param{"year_to", *p.YearTo})
	}
	if p.Limit != nil {
		values = append(values, param{"limit", *p.Limit})
	}
	if p.Context != nil {
		values = append(values, param{"context", *p.Context})
	}
	if p.MaxTokens != nil {
		values = append(values, param{"max_tokens", *p.MaxTokens})
	}
	if p.Cursor != nil {
		values = append(values, param{"cursor", *p.Cursor})
	}
	if p.Reports != nil {
		values = append(values, param{"reports", p.Reports})
	}
	if p.Language != nil {
		values = append(values, param{"language", *p.Language})
	}
	return values
}

// SearchReportsParams holds the parameters of SearchReports (GET /reports).
// Required fields are plain values; optional fields are pointers (use makerhook.String, makerhook.Float, makerhook.Bool) or nil slices and maps.
type SearchReportsParams struct {
	// Words to find in titles, companies, sectors and report types, in English or French. All words must match.
	Q *string `json:"q" api:"q"`
	// One sector, or up to 10 separated by commas (any of them). Values: slugs from /v1/sectors; a sector includes its sub-sectors.
	Sector *string `json:"sector" api:"sector"`
	// One type, or up to 10 separated by commas (any of them). Values: codes from /v1/report-types.
	Type *string `json:"type" api:"type"`
	// One company, or up to 10 separated by commas (any of them). Values: slugs from /v1/companies.
	Company *string `json:"company" api:"company"`
	// Only reports available in this language. Allowed values: en, fr.
	Language *string `json:"language" api:"language"`
	// Sort order. By default, relevance when q is given and newest otherwise. Allowed values: relevance, newest, oldest, price_asc, price_desc, title_asc, title_desc.
	Sort *string `json:"sort" api:"sort"`
	// Page number, from 1. A page past the last one is empty. Default: 1.
	Page *int64 `json:"page" api:"page"`
	// Results per page. Default: 20.
	PerPage *int64 `json:"per_page" api:"per_page"`
	// Language of names, titles and page addresses. Allowed values: en, fr. Default: "en".
	Lang *string `json:"lang" api:"lang"`
}

func (p *SearchReportsParams) params() []param {
	if p == nil {
		return nil
	}
	values := make([]param, 0, 9)
	if p.Q != nil {
		values = append(values, param{"q", *p.Q})
	}
	if p.Sector != nil {
		values = append(values, param{"sector", *p.Sector})
	}
	if p.Type != nil {
		values = append(values, param{"type", *p.Type})
	}
	if p.Company != nil {
		values = append(values, param{"company", *p.Company})
	}
	if p.Language != nil {
		values = append(values, param{"language", *p.Language})
	}
	if p.Sort != nil {
		values = append(values, param{"sort", *p.Sort})
	}
	if p.Page != nil {
		values = append(values, param{"page", *p.Page})
	}
	if p.PerPage != nil {
		values = append(values, param{"per_page", *p.PerPage})
	}
	if p.Lang != nil {
		values = append(values, param{"lang", *p.Lang})
	}
	return values
}
