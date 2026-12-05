package main

import "testing"

func TestCategorize(t *testing.T) {
	cases := map[string]string{
		"Need extra towels":         "housekeeping",
		"The TV is broken":          "maintenance",
		"Late checkout at 13:00":    "front desk",
		"Where is the nearest bar?": "other",
	}
	for msg, want := range cases {
		if got := Categorize(msg); got != want {
			t.Errorf("Categorize(%q) = %q, want %q", msg, got, want)
		}
	}
}