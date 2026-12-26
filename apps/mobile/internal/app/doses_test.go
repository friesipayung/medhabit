package app

import "testing"

func TestDoseTextNormalizesAmount(t *testing.T) {
	cases := []struct {
		value string
		unit  string
		want  string
	}{
		{"1.000", "tablet", "1 tablet"},
		{"1,500", "tablet", "1.5 tablet"},
		{"0,25", "ml", "0.25 ml"},
		{"2", "kapsul", "2 kapsul"},
		{"1.000", "", "1"},
		{"", "tablet", "tablet"},
		{"dua", "tablet", "dua tablet"},
	}
	for _, c := range cases {
		if got := doseText(c.value, c.unit); got != c.want {
			t.Errorf("doseText(%q, %q) = %q, mau %q", c.value, c.unit, got, c.want)
		}
	}
}
