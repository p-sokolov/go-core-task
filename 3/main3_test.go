package main

import (
	"reflect"
	"testing"
)

func TestAdd(t *testing.T) {
	m := NewStringIntMap()

	m.Add("apple", 10)

	value, ok := m.Get("apple")
	if !ok {
		t.Fatal("expected key to exist after Add")
	}
	if value != 10 {
		t.Fatalf("expected value 10, got %d", value)
	}
}

func TestRemove(t *testing.T) {
	m := NewStringIntMap()

	m.Add("apple", 10)
	m.Remove("apple")

	if m.Exists("apple") {
		t.Fatal("expected key to be removed")
	}

	if _, ok := m.Get("apple"); ok {
		t.Fatal("expected Get to return ok=false for removed key")
	}
}

func TestRemoveNonExisting(t *testing.T) {
	m := NewStringIntMap()

	m.Remove("unknown")

	if m.Exists("unknown") {
		t.Fatal("key should not exist")
	}
}

func TestExists(t *testing.T) {
	m := NewStringIntMap()

	if m.Exists("banana") {
		t.Fatal("expected key not to exist")
	}

	m.Add("banana", 5)

	if !m.Exists("banana") {
		t.Fatal("expected key to exist")
	}
}

func TestGetExistingKey(t *testing.T) {
	m := NewStringIntMap()

	m.Add("cat", 42)

	value, ok := m.Get("cat")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if value != 42 {
		t.Fatalf("expected value 42, got %d", value)
	}
}

func TestGetMissingKey(t *testing.T) {
	m := NewStringIntMap()

	value, ok := m.Get("unknown")
	if ok {
		t.Fatal("expected ok=false for missing key")
	}
	if value != 0 {
		t.Fatalf("expected zero value, got %d", value)
	}
}

func TestCopy(t *testing.T) {
	m := NewStringIntMap()

	m.Add("a", 1)
	m.Add("b", 2)

	copyMap := m.Copy()

	expected := map[string]int{
		"a": 1,
		"b": 2,
	}

	if !reflect.DeepEqual(copyMap, expected) {
		t.Fatalf("expected %v, got %v", expected, copyMap)
	}
}

func TestCopyIndependence(t *testing.T) {
	m := NewStringIntMap()

	m.Add("a", 1)

	copyMap := m.Copy()

	copyMap["a"] = 100
	copyMap["b"] = 200

	value, ok := m.Get("a")
	if !ok || value != 1 {
		t.Fatal("original map was modified through copy")
	}

	if m.Exists("b") {
		t.Fatal("NewStringIntMap key in copy should not appear in original")
	}
}

func TestOverwriteValue(t *testing.T) {
	m := NewStringIntMap()

	m.Add("key", 1)
	m.Add("key", 2)

	value, ok := m.Get("key")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if value != 2 {
		t.Fatalf("expected overwritten value 2, got %d", value)
	}
}
