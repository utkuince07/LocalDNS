package main

import "testing"

func TestIconColor(t *testing.T) {
	for _, c := range []string{"blue", "teal", "pink", "#1A2b3C", "#000000"} {
		if !validIconColor(c) {
			t.Errorf("%q geçerli olmalı", c)
		}
	}
	for _, c := range []string{"", "red", "#12345", "#1234567", "#12345g", "123456", "#12 456"} {
		if validIconColor(c) {
			t.Errorf("%q geçersiz olmalı", c)
		}
	}
	if normIconColor("#1A2B3C") != "#1a2b3c" || normIconColor("blue") != "" || iconColorOr("") != "blue" || iconColorOr("#ABCDEF") != "#abcdef" {
		t.Error("renk biçimi yanlış")
	}
}
