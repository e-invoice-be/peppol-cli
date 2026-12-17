# Lookup & Validate

## Look up a Peppol participant

```bash
peppol lookup 0208:0123456789 --json
```

Performs DNS lookup, SMP query, and business card retrieval. Returns:
- Registration status
- SMP hostname
- Business card entities (name, country, identifiers)
- Supported document types

A failed part (`dnsInfo`, `serviceMetadata`, each of its `endpoints`, `businessCard`, each of `certificates`) carries `error` (message) and `errorCode`. Branch on `errorCode`, not on the message. The command still exits `0`, so check `status` and these fields.

Codes: `dns_not_found` (not registered in the SML), `dns_error`, `timeout`, `connect_error`, `tls_error`, `blocked_destination`, `http_error`, `parse_error`, `smp_error`, `certificate_error`, `internal_error`.

Newer API versions can add codes; treat an unknown one as a generic failure. Text output shows failures as `DNS Error`, `SMP Error`, `Business Card Error` and `Certificate Error` lines, for example `Participant not found in the SML (dns_not_found)`. Endpoint failures appear only with `--json`.

## Search participants by name

```bash
peppol lookup search "Company Name" --json
peppol lookup search "Company" --country BE --json
```

- `--country <code>`: filter by ISO country code (e.g. `BE`, `NL`, `DE`)

Returns a list of matching participants with their Peppol IDs, names, countries, and supported document type counts.

When the Peppol Directory rate limits lookups, the search fails with `API error 503: ... (retry after 30s)` and **exit code 1**. Wait for the stated time before the next attempt.

## Validate a Peppol ID

```bash
peppol validate peppol-id 0208:0123456789 --json
```

Checks both format validity and network registration:
- `is_valid`: overall validity
- `dns_valid`: DNS record exists
- `business_card_valid`: business card is registered
- `business_card`: entity name, country, registration date
- `supported_document_types`: list of Peppol document type URNs

## Validate a JSON document

```bash
peppol validate json invoice.json --json
```

Validates a JSON invoice file against Peppol BIS Billing 3.0 rules without creating a document. Supports stdin:

```bash
cat invoice.json | peppol validate json --file - --json
```

Response:
- `is_valid`: boolean
- `issues`: array of `{type, message, rule_id, location}` where type is `error` or `warning`
- `ubl_document`: the generated UBL XML, returned whenever it could be generated, also when `is_valid` is false (only `is_valid` tells whether it is valid)

**Exit code 3** when validation fails. `API error 404: ...` (exit code 1) means the tenant of the API key does not exist.

## Validate a UBL/XML document

```bash
peppol validate ubl invoice.xml --json
```

Same validation rules and response format as JSON validation.

## Peppol ID format

Peppol IDs use the format `scheme:identifier`:
- `0208:0123456789` -- Belgian enterprise (KBO/BCE number)
- `0106:12345678` -- Dutch enterprise (KvK number)
- `9925:BE0123456789` -- Belgian VAT number

The scheme prefix identifies the identifier type. Common schemes:
- `0208` -- Belgian KBO/BCE
- `0106` -- Dutch KvK
- `9925` -- Belgian VAT
- `9944` -- Dutch VAT
