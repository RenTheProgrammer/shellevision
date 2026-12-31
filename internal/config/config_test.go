package config

import (
	"testing"

	"github.com/RenTheProgrammer/shellevision/internal/ansi"
	"github.com/RenTheProgrammer/shellevision/internal/testkit"
)

func TestColours(t *testing.T) {
	for _, v := range []string{"#D97757", "D97757", "d97757", "orange", "Orange"} {
		if c, err := ReadColour(v); err != nil || *c != ansi.Orange {
			t.Errorf("%s: %v %v", v, c, err)
		}
	}
	if c, err := ReadColour("accent"); c != nil || err != nil {
		t.Error("accent", c, err)
	}
	for _, v := range []string{"nope", "#12345", "12345g", "#1234567", "", "D97757\n", "+12345"} {
		_, err := ReadColour(v)
		if err == nil {
			t.Fatalf("%q is no colour", v)
		}
		testkit.Contains(t, err.Error(), "RRGGBB", "coral", "accent")
		testkit.Lacks(t, err.Error(), "\n")
	}
}
