// Code generated from api/openapi.json (manually, OpenAPI 3.1 not supported by oapi-codegen).
// Regenerate when the spec changes.

package client

import (
	"encoding/json"
	"time"
)

// TenantPublic represents the response from GET /api/me/.
type TenantPublic struct {
	Name                string     `json:"name"`
	Description         *string    `json:"description,omitempty"`
	Plan                string     `json:"plan,omitempty"`
	CreditBalance       int        `json:"credit_balance,omitempty"`
	PeppolIDs           []string   `json:"peppol_ids,omitempty"`
	IBANs               []string   `json:"ibans,omitempty"`
	CompanyNumber       *string    `json:"company_number,omitempty"`
	CompanyTaxID        *string    `json:"company_tax_id,omitempty"`
	CompanyName         *string    `json:"company_name,omitempty"`
	CompanyAddress      *string    `json:"company_address,omitempty"`
	CompanyZip          *string    `json:"company_zip,omitempty"`
	CompanyCity         *string    `json:"company_city,omitempty"`
	CompanyCountry      *string    `json:"company_country,omitempty"`
	CompanyEmail        *string    `json:"company_email,omitempty"`
	SMPRegistration     *bool      `json:"smp_registration,omitempty"`      // legacy: not a Peppol ID publication indicator
	SMPRegistrationDate *time.Time `json:"smp_registration_date,omitempty"` // legacy: not a Peppol ID publication date
	BCCRecipientEmail   *string    `json:"bcc_recipient_email,omitempty"`
}

// ErrorResponse represents an API error response.
type ErrorResponse struct {
	Detail string `json:"detail"`
}

// HTTPValidationError represents a 422 validation error response.
type HTTPValidationError struct {
	Detail []ValidationError `json:"detail"`
}

// ValidationError represents a single request validation error.
type ValidationError struct {
	Loc  []any  `json:"loc"`
	Msg  string `json:"msg"`
	Type string `json:"type"`

	// Input (the rejected value) and Ctx are kept raw so that no value in them
	// can break decoding. Input can echo user data: keep it out of messages.
	Input json.RawMessage `json:"input,omitempty"`
	Ctx   json.RawMessage `json:"ctx,omitempty"`
}

// StatsAggregationType represents the aggregation period for stats.
type StatsAggregationType string

const (
	StatsAggregationDay   StatsAggregationType = "DAY"
	StatsAggregationWeek  StatsAggregationType = "WEEK"
	StatsAggregationMonth StatsAggregationType = "MONTH"
)

// ActionType represents the type of document action.
type ActionType string

const (
	ActionDocumentSent     ActionType = "DOCUMENT_SENT"
	ActionDocumentReceived ActionType = "DOCUMENT_RECEIVED"
)

// ActionStats represents a single action statistic entry.
type ActionStats struct {
	Action   ActionType `json:"action"`
	StatDate string     `json:"stat_date"`
	Count    int        `json:"count"`
}

// DocumentType represents the type of document.
type DocumentType string

const (
	DocumentTypeInvoice               DocumentType = "INVOICE"
	DocumentTypeCreditNote            DocumentType = "CREDIT_NOTE"
	DocumentTypeDebitNote             DocumentType = "DEBIT_NOTE"
	DocumentTypeSelfbillingInvoice    DocumentType = "SELFBILLING_INVOICE"
	DocumentTypeSelfbillingCreditNote DocumentType = "SELFBILLING_CREDIT_NOTE"
)

// DocumentState represents the processing state of a document.
type DocumentState string

const (
	DocumentStateDraft    DocumentState = "DRAFT"
	DocumentStateTransit  DocumentState = "TRANSIT"
	DocumentStateFailed   DocumentState = "FAILED"
	DocumentStateSent     DocumentState = "SENT"
	DocumentStateReceived DocumentState = "RECEIVED"
)

// DocumentDirection represents the direction of a document.
type DocumentDirection string

const (
	DocumentDirectionInbound  DocumentDirection = "INBOUND"
	DocumentDirectionOutbound DocumentDirection = "OUTBOUND"
)

// TimelineEventType represents the type of timeline event.
type TimelineEventType string

const (
	TimelineEmailReceived   TimelineEventType = "email_received"
	TimelineEmailProcessed  TimelineEventType = "email_processed"
	TimelineDocumentCreated TimelineEventType = "document_created"
	TimelineSendAttempted   TimelineEventType = "send_attempted"
	TimelineSendFailed      TimelineEventType = "send_failed"
	TimelineSendSuccess     TimelineEventType = "send_success"
	TimelineReceiveSuccess  TimelineEventType = "receive_success"
	TimelineMLRReceived     TimelineEventType = "mlr_received"
	TimelineIMRReceived     TimelineEventType = "imr_received"
)

// DocumentResponse represents the response from GET /api/documents/{document_id}.
type DocumentResponse struct {
	ID                         string            `json:"id"`
	CreatedAt                  time.Time         `json:"created_at"`
	DocumentType               DocumentType      `json:"document_type,omitempty"`
	State                      DocumentState     `json:"state,omitempty"`
	Direction                  DocumentDirection `json:"direction,omitempty"`
	CustomerName               *string           `json:"customer_name,omitempty"`
	CustomerID                 *string           `json:"customer_id,omitempty"`
	CustomerEmail              *string           `json:"customer_email,omitempty"`
	CustomerPhone              *string           `json:"customer_phone,omitempty"` // BT-57
	CustomerTaxID              *string           `json:"customer_tax_id,omitempty"`
	CustomerCompanyID          *string           `json:"customer_company_id,omitempty"`
	CustomerPeppolID           *string           `json:"customer_peppol_id,omitempty"`
	CustomerAddress            *string           `json:"customer_address,omitempty"`
	CustomerAddressRecipient   *string           `json:"customer_address_recipient,omitempty"` // also customer contact name (BT-56)
	VendorName                 *string           `json:"vendor_name,omitempty"`
	VendorEmail                *string           `json:"vendor_email,omitempty"`
	VendorPhone                *string           `json:"vendor_phone,omitempty"` // BT-42
	VendorAddress              *string           `json:"vendor_address,omitempty"`
	VendorAddressRecipient     *string           `json:"vendor_address_recipient,omitempty"` // also vendor contact name (BT-41)
	VendorTaxID                *string           `json:"vendor_tax_id,omitempty"`
	VendorCompanyID            *string           `json:"vendor_company_id,omitempty"`
	PurchaseOrder              *string           `json:"purchase_order,omitempty"`  // BT-13
	SalesOrder                 *string           `json:"sales_order,omitempty"`     // BT-14
	BuyerReference             *string           `json:"buyer_reference,omitempty"` // BT-10
	InvoiceID                  *string           `json:"invoice_id,omitempty"`
	InvoiceDate                *string           `json:"invoice_date,omitempty"`
	DueDate                    *string           `json:"due_date,omitempty"`
	PrecedingInvoiceID         *string           `json:"preceding_invoice_id,omitempty"`   // BT-25
	PrecedingInvoiceDate       *string           `json:"preceding_invoice_date,omitempty"` // BT-26
	BillingAddress             *string           `json:"billing_address,omitempty"`
	BillingAddressRecipient    *string           `json:"billing_address_recipient,omitempty"`
	ShippingAddress            *string           `json:"shipping_address,omitempty"`
	ShippingAddressRecipient   *string           `json:"shipping_address_recipient,omitempty"`
	RemittanceAddress          *string           `json:"remittance_address,omitempty"`
	RemittanceAddressRecipient *string           `json:"remittance_address_recipient,omitempty"`
	ServiceAddress             *string           `json:"service_address,omitempty"`
	ServiceAddressRecipient    *string           `json:"service_address_recipient,omitempty"`
	ServiceStartDate           *string           `json:"service_start_date,omitempty"`
	ServiceEndDate             *string           `json:"service_end_date,omitempty"`
	Currency                   string            `json:"currency,omitempty"`
	TaxCurrency                *string           `json:"tax_currency,omitempty"` // BT-6
	TaxCode                    *string           `json:"tax_code,omitempty"`
	Vatex                      *string           `json:"vatex,omitempty"`
	VatexNote                  *string           `json:"vatex_note,omitempty"`
	Subtotal                   *string           `json:"subtotal,omitempty"`
	TotalDiscount              *string           `json:"total_discount,omitempty"`
	TotalTax                   *string           `json:"total_tax,omitempty"`
	TotalTaxInTaxCurrency      *string           `json:"total_tax_in_tax_currency,omitempty"` // BT-111
	RoundingAmount             *string           `json:"rounding_amount,omitempty"`           // BT-114
	InvoiceTotal               *string           `json:"invoice_total,omitempty"`
	AmountDue                  *string           `json:"amount_due,omitempty"`
	Note                       *string           `json:"note,omitempty"`
	PaymentTerm                *string           `json:"payment_term,omitempty"`
	PaymentDetails             []PaymentDetail   `json:"payment_details,omitempty"`
	TaxDetails                 json.RawMessage   `json:"tax_details,omitempty"`
	Items                      []LineItem        `json:"items,omitempty"`
	Attachments                json.RawMessage   `json:"attachments,omitempty"`
	Allowances                 json.RawMessage   `json:"allowances,omitempty"`
	Charges                    json.RawMessage   `json:"charges,omitempty"`
}

// LineItem represents a single line item in a document.
type LineItem struct {
	Name              *string         `json:"name,omitempty"` // BT-153
	Description       *string         `json:"description,omitempty"`
	Quantity          *string         `json:"quantity,omitempty"`
	Unit              *string         `json:"unit,omitempty"`
	UnitPrice         *string         `json:"unit_price,omitempty"`
	PriceBaseQuantity *string         `json:"price_base_quantity,omitempty"` // BT-149, API default "1"
	Amount            *string         `json:"amount,omitempty"`
	TaxRate           *string         `json:"tax_rate,omitempty"`
	Tax               *string         `json:"tax,omitempty"`
	ProductCode       *string         `json:"product_code,omitempty"`
	Date              *string         `json:"date,omitempty"` // YYYY-MM-DD or null
	ItemAttributes    []ItemAttribute `json:"item_attributes,omitempty"`
}

// ItemAttribute represents an item-level attribute (BT-160 name, BT-161 value).
type ItemAttribute struct {
	Name  string  `json:"name"`
	Value *string `json:"value,omitempty"`
}

// PaymentDetail represents payment information for a document.
type PaymentDetail struct {
	IBAN              *string `json:"iban,omitempty"`
	SWIFT             *string `json:"swift,omitempty"`
	BankAccountNumber *string `json:"bank_account_number,omitempty"`
	PaymentReference  *string `json:"payment_reference,omitempty"`
}

// DocumentTimeline represents the response from GET /api/documents/{document_id}/timeline.
type DocumentTimeline struct {
	DocumentID string          `json:"document_id"`
	Events     []TimelineEvent `json:"events"`
}

// TimelineEvent represents a single event in a document's timeline.
type TimelineEvent struct {
	EventType TimelineEventType `json:"event_type"`
	Timestamp time.Time         `json:"timestamp"`
	ID        *string           `json:"id,omitempty"`
	Details   map[string]any    `json:"details,omitempty"`
}

// LifecycleLevel is the level a lifecycle event was stated at.
type LifecycleLevel string

const (
	LifecycleLevelTransport LifecycleLevel = "transport"
	LifecycleLevelBusiness  LifecycleLevel = "business"
)

// LifecycleSource identifies where a lifecycle event came from.
type LifecycleSource string

const (
	LifecycleSourcePeppolMLR  LifecycleSource = "peppol:mlr"
	LifecycleSourcePeppolMLS  LifecycleSource = "peppol:mls"
	LifecycleSourcePeppolIMR  LifecycleSource = "peppol:imr"
	LifecycleSourceFRSuperPDP LifecycleSource = "fr:superpdp"
	LifecycleSourceLocal      LifecycleSource = "local"
)

// LifecycleDirection tells whether a lifecycle event was received or sent.
type LifecycleDirection string

const (
	LifecycleDirectionIn  LifecycleDirection = "in"
	LifecycleDirectionOut LifecycleDirection = "out"
)

// CanonicalStatus is the route-agnostic status of a lifecycle event.
type CanonicalStatus string

const (
	CanonicalStatusDeposited         CanonicalStatus = "deposited"
	CanonicalStatusEmitted           CanonicalStatus = "emitted"
	CanonicalStatusDelivered         CanonicalStatus = "delivered"
	CanonicalStatusRejected          CanonicalStatus = "rejected"
	CanonicalStatusAcknowledged      CanonicalStatus = "acknowledged"
	CanonicalStatusApproved          CanonicalStatus = "approved"
	CanonicalStatusPartiallyApproved CanonicalStatus = "partially_approved"
	CanonicalStatusDisputed          CanonicalStatus = "disputed"
	CanonicalStatusOnHold            CanonicalStatus = "on_hold"
	CanonicalStatusRefused           CanonicalStatus = "refused"
	CanonicalStatusPaymentSent       CanonicalStatus = "payment_sent"
	CanonicalStatusPaid              CanonicalStatus = "paid"
)

// DocumentLifecycle represents the response from GET /api/documents/{document_id}/lifecycle.
type DocumentLifecycle struct {
	DocumentID string           `json:"document_id"`
	Events     []LifecycleEvent `json:"events"`
}

// LifecycleEvent is a single status stated about a document after creation.
// The nullable fields are required in the spec, so they are kept (as null)
// in JSON output rather than omitted.
type LifecycleEvent struct {
	Level           LifecycleLevel     `json:"level"`
	CanonicalStatus *CanonicalStatus   `json:"canonical_status"`
	NativeCode      *string            `json:"native_code"`
	Source          LifecycleSource    `json:"source"`
	Direction       LifecycleDirection `json:"direction"`
	ReasonCode      *string            `json:"reason_code"`
	Reason          *string            `json:"reason"`
	OccurredAt      time.Time          `json:"occurred_at"`
}

// StatsResponse represents the response from GET /api/stats.
type StatsResponse struct {
	TenantID             string               `json:"tenant_id"`
	PeriodStart          string               `json:"period_start"`
	PeriodEnd            string               `json:"period_end"`
	Aggregation          StatsAggregationType `json:"aggregation"`
	Actions              []ActionStats        `json:"actions"`
	TotalDays            int                  `json:"total_days"`
	AverageDailyUsage    float64              `json:"average_daily_usage"`
	BudgetEstimationDays *float64             `json:"budget_estimation_days,omitempty"`
}

// DocumentAttachment represents an attachment on a document.
type DocumentAttachment struct {
	ID       string  `json:"id"`
	FileName string  `json:"file_name"`
	FileType string  `json:"file_type"`
	FileSize int     `json:"file_size"`
	FileURL  *string `json:"file_url,omitempty"`
}

// DocumentAttachmentDelete represents the response from DELETE /api/documents/{id}/attachments/{att_id}.
type DocumentAttachmentDelete struct {
	IsDeleted bool `json:"is_deleted"`
}

// PaginatedDocuments represents a paginated list of documents.
type PaginatedDocuments struct {
	Items       []DocumentResponse `json:"items"`
	Total       int                `json:"total"`
	Page        int                `json:"page"`
	PageSize    int                `json:"page_size"`
	Pages       int                `json:"pages"`
	HasNextPage bool               `json:"has_next_page"`
}

// --- Peppol Lookup Types (GET /api/lookup) ---

// QueryMetadata contains metadata about the Peppol ID lookup query.
type QueryMetadata struct {
	IdentifierScheme string `json:"identifierScheme"`
	IdentifierValue  string `json:"identifierValue"`
	SMLDomain        string `json:"smlDomain"`
	Timestamp        string `json:"timestamp"`
	Version          string `json:"version"`
}

// LookupErrorCode is the stable reason one part of a Peppol ID lookup failed.
// The API may add codes, so treat unknown values as opaque.
type LookupErrorCode string

const (
	LookupErrorDNSNotFound        LookupErrorCode = "dns_not_found"
	LookupErrorDNS                LookupErrorCode = "dns_error"
	LookupErrorTimeout            LookupErrorCode = "timeout"
	LookupErrorConnect            LookupErrorCode = "connect_error"
	LookupErrorTLS                LookupErrorCode = "tls_error"
	LookupErrorBlockedDestination LookupErrorCode = "blocked_destination"
	LookupErrorHTTP               LookupErrorCode = "http_error"
	LookupErrorParse              LookupErrorCode = "parse_error"
	LookupErrorSMP                LookupErrorCode = "smp_error"
	LookupErrorCertificate        LookupErrorCode = "certificate_error"
	LookupErrorInternal           LookupErrorCode = "internal_error"
)

// DnsInfo contains information about the DNS lookup performed.
type DnsInfo struct {
	Status       string           `json:"status"`
	SMPHostname  *string          `json:"smpHostname,omitempty"`
	SMLHostname  string           `json:"smlHostname"`
	DnsRecords   json.RawMessage  `json:"dnsRecords,omitempty"`
	Error        *string          `json:"error,omitempty"`
	ErrorCode    *LookupErrorCode `json:"errorCode,omitempty"`
	LookupMethod *string          `json:"lookupMethod,omitempty"`
}

// LookupServiceMetadata contains service metadata for a Peppol participant.
type LookupServiceMetadata struct {
	Status      string           `json:"status"`
	QueryTimeMS float64          `json:"queryTimeMs"`
	Endpoints   json.RawMessage  `json:"endpoints,omitempty"`
	Error       *string          `json:"error,omitempty"`
	ErrorCode   *LookupErrorCode `json:"errorCode,omitempty"`
}

// BusinessEntity represents a business entity in the Peppol network.
type BusinessEntity struct {
	Name                  *string            `json:"name,omitempty"`
	CountryCode           *string            `json:"countryCode,omitempty"`
	Identifiers           []PeppolIdentifier `json:"identifiers,omitempty"`
	AdditionalInformation []string           `json:"additionalInformation,omitempty"`
}

// LookupBusinessCard contains business card information for a Peppol participant.
type LookupBusinessCard struct {
	Status      string           `json:"status"`
	Entities    []BusinessEntity `json:"entities,omitempty"`
	QueryTimeMS float64          `json:"queryTimeMs"`
	Error       *string          `json:"error,omitempty"`
	ErrorCode   *LookupErrorCode `json:"errorCode,omitempty"`
}

// LookupCertificate contains certificate information for a Peppol endpoint.
type LookupCertificate struct {
	Status    string           `json:"status"`
	Details   map[string]any   `json:"details,omitempty"`
	Error     *string          `json:"error,omitempty"`
	ErrorCode *LookupErrorCode `json:"errorCode,omitempty"`
}

// PeppolIdLookupResponse represents the response from GET /api/lookup.
type PeppolIdLookupResponse struct {
	QueryMetadata   *QueryMetadata         `json:"queryMetadata,omitempty"`
	Status          string                 `json:"status"`
	Errors          []string               `json:"errors,omitempty"`
	DnsInfo         *DnsInfo               `json:"dnsInfo,omitempty"`
	ServiceMetadata *LookupServiceMetadata `json:"serviceMetadata,omitempty"`
	BusinessCard    *LookupBusinessCard    `json:"businessCard,omitempty"`
	Certificates    []LookupCertificate    `json:"certificates,omitempty"`
	ExecutionTimeMS float64                `json:"executionTimeMs"`
}

// --- Peppol Search Types (GET /api/lookup/participants) ---

// PeppolIdentifier represents a business identifier.
type PeppolIdentifier struct {
	Scheme string `json:"scheme"`
	Value  string `json:"value"`
}

// PeppolDocumentType represents a supported document type.
type PeppolDocumentType struct {
	Scheme string `json:"scheme"`
	Value  string `json:"value"`
}

// PeppolEntity represents a business entity in search results.
type PeppolEntity struct {
	Name             *string            `json:"name,omitempty"`
	CountryCode      *string            `json:"country_code,omitempty"`
	RegistrationDate *string            `json:"registration_date,omitempty"`
	Identifiers      []PeppolIdentifier `json:"identifiers,omitempty"`
}

// PeppolParticipant represents a Peppol participant in search results.
type PeppolParticipant struct {
	PeppolID      string               `json:"peppol_id"`
	PeppolScheme  string               `json:"peppol_scheme"`
	Entities      []PeppolEntity       `json:"entities,omitempty"`
	DocumentTypes []PeppolDocumentType `json:"document_types,omitempty"`
}

// PeppolSearchResult represents the response from GET /api/lookup/participants.
type PeppolSearchResult struct {
	TotalCount   int                 `json:"total_count"`
	UsedCount    int                 `json:"used_count"`
	Participants []PeppolParticipant `json:"participants,omitempty"`
	QueryTerms   string              `json:"query_terms"`
	SearchDate   string              `json:"search_date"`
}

// --- Peppol Validation Types (GET /api/validate/peppol-id) ---

// ValidationBusinessCard contains simplified business card info for validation.
type ValidationBusinessCard struct {
	Name             *string `json:"name,omitempty"`
	CountryCode      *string `json:"country_code,omitempty"`
	RegistrationDate *string `json:"registration_date,omitempty"`
}

// PeppolIdValidationResponse represents the response from GET /api/validate/peppol-id.
type PeppolIdValidationResponse struct {
	IsValid                bool                    `json:"is_valid"`
	DNSValid               bool                    `json:"dns_valid"`
	BusinessCardValid      bool                    `json:"business_card_valid"`
	SupportedDocumentTypes []string                `json:"supported_document_types"`
	BusinessCard           *ValidationBusinessCard `json:"business_card"`
}

// IssueType represents the type of validation issue.
type IssueType string

const (
	IssueTypeWarning IssueType = "warning"
	IssueTypeError   IssueType = "error"
)

// ValidationIssue represents a single validation issue.
type ValidationIssue struct {
	Message    string    `json:"message"`
	Type       IssueType `json:"type"`
	Location   *string   `json:"location,omitempty"`
	RuleID     *string   `json:"rule_id,omitempty"`
	Flag       *string   `json:"flag,omitempty"`
	Test       *string   `json:"test,omitempty"`
	Schematron string    `json:"schematron"`
}

// ValidationResponse represents the response from POST /api/documents/{id}/validate.
type ValidationResponse struct {
	ID          string            `json:"id"`
	FileName    *string           `json:"file_name"`
	IsValid     bool              `json:"is_valid"`
	Issues      []ValidationIssue `json:"issues"`
	UBLDocument *string           `json:"ubl_document,omitempty"`
}

// DocumentCreateFromPdfResponse represents the response from POST /api/documents/pdf.
type DocumentCreateFromPdfResponse struct {
	DocumentResponse
	Success      bool    `json:"success"`
	UBLDocument  *string `json:"ubl_document,omitempty"`
	ErrorType    *string `json:"error_type,omitempty"`
	ErrorMessage *string `json:"error_message,omitempty"`
}

// DocumentDelete represents the response from DELETE /api/documents/{id}.
type DocumentDelete struct {
	IsDeleted bool `json:"is_deleted"`
}

// DocumentUBL represents the response from GET /api/documents/{id}/ubl.
type DocumentUBL struct {
	FileName             string  `json:"file_name"`
	FileSize             int     `json:"file_size"`
	SignedURL            *string `json:"signed_url,omitempty"`
	SenderPeppolID       *string `json:"sender_peppol_id,omitempty"`
	SenderPeppolScheme   *string `json:"sender_peppol_scheme,omitempty"`
	ReceiverPeppolID     *string `json:"receiver_peppol_id,omitempty"`
	ReceiverPeppolScheme *string `json:"receiver_peppol_scheme,omitempty"`
	FileHash             *string `json:"file_hash,omitempty"`
	ValidatedAt          *string `json:"validated_at,omitempty"`
}

// --- Mailbox Types (GET /api/mailbox/) ---

// AttachmentInfo describes an attachment on an inbound email.
type AttachmentInfo struct {
	Filename    string  `json:"filename"`
	Size        *int    `json:"size,omitempty"`
	ContentType *string `json:"content_type,omitempty"`
}

// InboundEmailResponse represents the response from GET /api/mailbox/{inbound_email_id}.
type InboundEmailResponse struct {
	ID              string           `json:"id"`
	MessageID       string           `json:"message_id"`
	SenderEmail     string           `json:"sender_email"`
	SenderName      *string          `json:"sender_name,omitempty"`
	ToAddresses     *string          `json:"to_addresses,omitempty"`
	CCAddresses     *string          `json:"cc_addresses,omitempty"`
	BCCAddresses    *string          `json:"bcc_addresses,omitempty"`
	Subject         *string          `json:"subject,omitempty"`
	Attachments     []AttachmentInfo `json:"attachments"`
	AttachmentCount int              `json:"attachment_count"`
	Processed       bool             `json:"processed"`
	ErrorMessage    *string          `json:"error_message,omitempty"`
	ReceivedAt      *time.Time       `json:"received_at,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
	ProcessedAt     *time.Time       `json:"processed_at,omitempty"`
	DocumentID      *string          `json:"document_id,omitempty"`
}

// PaginatedInboundEmails represents a paginated list of inbound emails.
type PaginatedInboundEmails struct {
	Items       []InboundEmailResponse `json:"items"`
	Total       int                    `json:"total"`
	Page        int                    `json:"page"`
	PageSize    int                    `json:"page_size"`
	Pages       int                    `json:"pages"`
	HasNextPage bool                   `json:"has_next_page"`
}

// MailboxAttachment holds the binary content of a downloaded inbound email attachment.
type MailboxAttachment struct {
	Content     []byte
	ContentType string
}

// SendDocumentOptions holds optional query parameters for the send endpoint.
type SendDocumentOptions struct {
	SenderPeppolScheme   string
	SenderPeppolID       string
	ReceiverPeppolScheme string
	ReceiverPeppolID     string
	Email                string
}
