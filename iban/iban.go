// Package iban provides validated IBAN and BIC types for business applications.
//
// IBAN and BIC wrap code.pfad.fr/swift behind private values so invalid
// financial identifiers are unrepresentable: every instance has passed the
// ISO 7064 mod-97 check-digit validation, and IBAN additionally the
// per-country national format check (registry countries). The wrapper keeps
// the wire surface explicit — electronic String form for JSON and SQL, a
// masked form for logs — while swift does the validation and formatting.
//
// Basic usage:
//
//	iban, err := iban.NewIBAN("DE75 5121 0800 1245 1261 99") // spaces ok
//	iban.String()  // "DE75512108001245126199"
//	iban.Masked()  // "DE75 512* **** **** ***1 99" — log-safe
//
//	bic, err := iban.NewBIC("COBADEFFXXX")
package iban

import (
	"database/sql/driver"
	"encoding/json/v2"
	"errors"
	"fmt"

	"code.pfad.fr/swift"
)

var (
	errIBANScanNil     = errors.New("iban: scan: nil source into non-optional IBAN")
	errIBANScanType    = errors.New("iban: scan: expected string")
	errBICScanNil      = errors.New("bic: scan: nil source into non-optional BIC")
	errBICScanType     = errors.New("bic: scan: expected string")
	errIBANMarshalJSON = errors.New("iban: marshal JSON")
	errBICMarshalJSON  = errors.New("bic: marshal JSON")
)

// IBAN is an International Bank Account Number validated at construction
// (mod-97 check digits plus national format for registry countries).
type IBAN struct {
	value swift.IBAN
}

// NewIBAN parses and validates s (spaces and lowercase are normalized by the
// underlying parser). The error names the defect: length, check digits, or
// national format.
func NewIBAN(s string) (IBAN, error) {
	v, err := swift.NewIBAN(s, swift.NationalFormatCheck())
	if err != nil {
		return IBAN{}, fmt.Errorf("iban: parse %q: %w", s, err)
	}

	return IBAN{value: v}, nil
}

// String returns the electronic (compact) form, e.g. "DE755121080001245126199".
func (i IBAN) String() string {
	return i.value.String()
}

// Spaced returns the form with a space every 4 characters, e.g.
// "DE75 5121 0800 0124 5126 199".
func (i IBAN) Spaced() string {
	return i.value.Spaced()
}

// Masked returns the spaced form with only the first and last 3 BBAN
// characters visible ("DE75 512* **** **** ***6 199"). IBANs are not secret,
// but logs should not carry full account numbers.
func (i IBAN) Masked() string {
	return i.value.MaskedAndSpaced()
}

// CountryCode returns the ISO 3166-1 alpha-2 country prefix, e.g. "DE".
func (i IBAN) CountryCode() string {
	return string(i.value.CountryCode)
}

// MarshalJSON encodes the electronic form as a JSON string.
func (i IBAN) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(i.String())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errIBANMarshalJSON, err)
	}

	return b, nil
}

// UnmarshalJSON parses a JSON string through the same validation as NewIBAN.
func (i *IBAN) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("iban: unmarshal: %w", err)
	}

	v, err := NewIBAN(s)
	if err != nil {
		return err
	}

	i.value = v.value

	return nil
}

// Value implements driver.Valuer (electronic form).
func (i IBAN) Value() (driver.Value, error) {
	return i.String(), nil
}

// Scan implements sql.Scanner; an empty string scans as the zero IBAN.
func (i *IBAN) Scan(src any) error {
	if src == nil {
		return errIBANScanNil
	}

	s, ok := src.(string)
	if !ok {
		return fmt.Errorf("%w, got %T", errIBANScanType, src)
	}

	v, err := NewIBAN(s)
	if err != nil {
		return err
	}

	i.value = v.value

	return nil
}

// BIC is a Business Identifier Code (ISO 9362, aka SWIFT code) validated at
// construction.
type BIC struct {
	value swift.BIC
}

// NewBIC parses and validates s. The error names the defect.
func NewBIC(s string) (BIC, error) {
	v, err := swift.NewBIC(s)
	if err != nil {
		return BIC{}, fmt.Errorf("bic: parse %q: %w", s, err)
	}

	return BIC{value: v}, nil
}

// String returns the BIC, e.g. "COBADEFFXXX".
func (b BIC) String() string {
	return b.value.String()
}

// CountryCode returns the ISO 3166-1 alpha-2 country prefix, e.g. "DE".
func (b BIC) CountryCode() string {
	return string(b.value.CountryCode)
}

// MarshalJSON encodes the BIC as a JSON string.
func (b BIC) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(b.String())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errBICMarshalJSON, err)
	}

	return data, nil
}

// UnmarshalJSON parses a JSON string through the same validation as NewBIC.
func (b *BIC) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("bic: unmarshal: %w", err)
	}

	v, err := NewBIC(s)
	if err != nil {
		return err
	}

	b.value = v.value

	return nil
}

// Value implements driver.Valuer.
func (b BIC) Value() (driver.Value, error) {
	return b.String(), nil
}

// Scan implements sql.Scanner; an empty string scans as the zero BIC.
func (b *BIC) Scan(src any) error {
	if src == nil {
		return errBICScanNil
	}

	s, ok := src.(string)
	if !ok {
		return fmt.Errorf("%w, got %T", errBICScanType, src)
	}

	v, err := NewBIC(s)
	if err != nil {
		return err
	}

	b.value = v.value

	return nil
}
