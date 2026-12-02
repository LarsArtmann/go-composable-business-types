package iban

import (
	"database/sql/driver"
	"encoding/json/v2"
	"testing"
)

const (
	validDEIBAN  = "DE75512108001245126199"
	validFRIBAN  = "FR1420041010050500013M02606"
	invalidIBAN  = "DE75512108001245126198"
	shortBIC     = "COBA"
	validBIC     = "COBADEFFXXX"
	validBICNoBr = "COBADEFF"
)

func TestNewIBAN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "compact german iban", input: validDEIBAN, want: validDEIBAN},
		{name: "spaced german iban", input: "DE75 5121 0800 1245 1261 99", want: validDEIBAN},
		{name: "french iban with letters", input: validFRIBAN, want: validFRIBAN},
		{name: "wrong check digit", input: invalidIBAN, wantErr: true},
		{name: "wrong national format", input: "DE75512108001245126A9", wantErr: true},
		{name: "not an iban at all", input: "hello", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewIBAN(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NewIBAN(%q) = %v, want error", tt.input, got)
				}

				return
			}

			if err != nil {
				t.Fatalf("NewIBAN(%q) unexpected error: %v", tt.input, err)
			}

			if got.String() != tt.want {
				t.Errorf("String() = %q, want %q", got.String(), tt.want)
			}
		})
	}
}

func TestIBANAccessors(t *testing.T) {
	t.Parallel()

	v, err := NewIBAN(validDEIBAN)
	if err != nil {
		t.Fatalf("NewIBAN: %v", err)
	}

	if got := v.CountryCode(); got != "DE" {
		t.Errorf("CountryCode() = %q, want DE", got)
	}

	if got := v.Spaced(); got != "DE75 5121 0800 1245 1261 99" {
		t.Errorf("Spaced() = %q", got)
	}

	masked := v.Masked()

	if masked == v.String() {
		t.Error("Masked() must differ from the electronic form")
	}

	if got := v.Masked(); len(got) != len(v.Spaced()) {
		t.Errorf("Masked() length %d, want %d (same as Spaced)", len(got), len(v.Spaced()))
	}

	hasStars := false

	for _, r := range masked {
		if r == '*' {
			hasStars = true

			break
		}
	}

	if !hasStars {
		t.Errorf("Masked() = %q, want masked-out middle characters", masked)
	}
}

func TestIBANJSONRoundTrip(t *testing.T) {
	t.Parallel()

	original, err := NewIBAN(validDEIBAN)
	if err != nil {
		t.Fatalf("NewIBAN: %v", err)
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	if string(data) != `"`+validDEIBAN+`"` {
		t.Errorf("marshaled = %s, want quoted electronic form", data)
	}

	var decoded IBAN
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded != original {
		t.Errorf("round trip = %v, want %v", decoded, original)
	}

	if err := json.Unmarshal([]byte(`"`+invalidIBAN+`"`), &decoded); err == nil {
		t.Error("Unmarshal of invalid IBAN must fail")
	}
}

func TestIBANSQLRoundTrip(t *testing.T) {
	t.Parallel()

	original, err := NewIBAN(validDEIBAN)
	if err != nil {
		t.Fatalf("NewIBAN: %v", err)
	}

	v, err := original.Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}

	var scanned IBAN
	if err := scanned.Scan(v); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	if scanned != original {
		t.Errorf("sql round trip = %v, want %v", scanned, original)
	}

	if err := scanned.Scan(driver.Value(42)); err == nil {
		t.Error("Scan of non-string must fail")
	}

	if err := scanned.Scan(nil); err == nil {
		t.Error("Scan of nil into non-optional IBAN must fail")
	}
}

func TestNewBIC(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "with branch", input: validBIC, want: validBIC},
		{name: "without branch", input: validBICNoBr, want: validBICNoBr},
		{name: "too short", input: shortBIC, wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewBIC(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NewBIC(%q) = %v, want error", tt.input, got)
				}

				return
			}

			if err != nil {
				t.Fatalf("NewBIC(%q) unexpected error: %v", tt.input, err)
			}

			if got.String() != tt.want {
				t.Errorf("String() = %q, want %q", got.String(), tt.want)
			}

			if got.CountryCode() != "DE" {
				t.Errorf("CountryCode() = %q, want DE", got.CountryCode())
			}
		})
	}
}

func TestBICJSONAndSQL(t *testing.T) {
	t.Parallel()

	original, err := NewBIC(validBIC)
	if err != nil {
		t.Fatalf("NewBIC: %v", err)
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded BIC
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded != original {
		t.Errorf("json round trip = %v, want %v", decoded, original)
	}

	v, err := original.Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}

	var scanned BIC
	if err := scanned.Scan(v); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	if scanned != original {
		t.Errorf("sql round trip = %v, want %v", scanned, original)
	}
}
