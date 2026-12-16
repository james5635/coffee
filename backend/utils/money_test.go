package utils

import "testing"

func TestParseMoney(t *testing.T) {
	tests := []struct {
		in   string
		want Money
	}{
		{"12.99", 1299},
		{"0", 0},
		{"0.5", 50},
		{"-2.01", -201},
		{" 4.25 ", 425},
	}
	for _, test := range tests {
		got, err := ParseMoney(test.in)
		if err != nil {
			t.Errorf("ParseMoney(%q): %v", test.in, err)
			continue
		}
		if got != test.want {
			t.Errorf("ParseMoney(%q) = %d, want %d", test.in, got, test.want)
		}
	}
}

func TestParseMoneyRejectsInvalid(t *testing.T) {
	for _, in := range []string{"", "abc", "1.234", "1..2", "-"} {
		if _, err := ParseMoney(in); err == nil {
			t.Errorf("ParseMoney(%q): expected an error", in)
		}
	}
}

func TestFormatMoney(t *testing.T) {
	tests := []struct {
		in   Money
		want string
	}{
		{1299, "12.99"},
		{0, "0.00"},
		{5, "0.05"},
		{-201, "-2.01"},
	}
	for _, test := range tests {
		if got := FormatMoney(test.in); got != test.want {
			t.Errorf("FormatMoney(%d) = %q, want %q", test.in, got, test.want)
		}
	}
}

func TestMoneyRoundTrip(t *testing.T) {
	for _, in := range []string{"0.00", "12.99", "-2.01", "100.10"} {
		parsed, err := ParseMoney(in)
		if err != nil {
			t.Fatalf("ParseMoney(%q): %v", in, err)
		}
		if got := FormatMoney(parsed); got != in {
			t.Errorf("round trip %q = %q", in, got)
		}
	}
}

func TestParseTaxRate(t *testing.T) {
	got, err := ParseTaxRate("0.07000")
	if err != nil {
		t.Fatalf("ParseTaxRate: %v", err)
	}
	if got != 7000 {
		t.Fatalf("ParseTaxRate = %d, want 7000", got)
	}
	for _, in := range []string{"", "-0.1", "1.5", "abc"} {
		if _, err := ParseTaxRate(in); err == nil {
			t.Errorf("ParseTaxRate(%q): expected an error", in)
		}
	}
}
