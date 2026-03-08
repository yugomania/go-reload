package main

import "testing"

func TestCapitalize(t *testing.T) {
	result := capitalize("bridge")
	if result != "Bridge" {
		t.Errorf("expected Bridge but got %s", result)
	}
}

func TestHex(t *testing.T) {
	words := []string{"42", "(hex)"}
	result := processWords(words)
	if result[0] != "66" {
		t.Errorf("expected 66 but got %s", result[0])
	}
}

func TestBin(t *testing.T) {
	words := []string{"10", "(bin)"}
	result := processWords(words)
	if result[0] != "2" {
		t.Errorf("expected 2 but got %s", result[0])
	}
}

func TestFixAn(t *testing.T) {
	words := []string{"a", "untold"}
	result := fixAn(words)
	if result[0] != "an" {
		t.Errorf("expected an but got %s", result[0])
	}
}