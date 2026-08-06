package main

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestGetType(t *testing.T) {
	tests := []struct {
		value any
		expected  string
	}{
		{42, "int"},
		{3.14, "float64"},
		{"Go", "string"},
		{true, "bool"},
		{complex64(1 + 2i), "complex64"},
	}

	for _, tt := range tests {
		got := getType(tt.value)
		if got != tt.expected {
			t.Errorf("getType(%v) = %s, expected %s", tt.value, got, tt.expected)
		}
	}
}

func TestBuildStr(t *testing.T) {
	got := buildStr(
		42,
		0o52,
		0x2A,
		3.14,
		"Golang",
		true,
		complex64(1+2i),
	)

	expected := "4242423.14Golangtrue(1+2i)"

	if got != expected {
		t.Errorf("buildStr() = %q, expected %q", got, expected)
	}
}

func TestHasher(t *testing.T) {
	runes := []rune("Hello")

	got := hasher(runes, "go-2024")
	expectedString := "Hego-2024llo"

	sum := sha256.Sum256([]byte(expectedString))
	expected := hex.EncodeToString(sum[:])

	if got != expected {
		t.Errorf("hasher() = %s, expected %s", got, expected)
	}
}

func TestHasherEmpty(t *testing.T) {
	got := hasher([]rune{}, "go-2024")

	sum := sha256.Sum256([]byte("go-2024"))
	expected := hex.EncodeToString(sum[:])

	if got != expected {
		t.Errorf("hasher(empty) = %s, expected %s", got, expected)
	}
}

func TestBuildStrEmpty(t *testing.T) {
	got := buildStr()

	if got != "" {
		t.Errorf("buildStr() = %q, expected empty string", got)
	}
}