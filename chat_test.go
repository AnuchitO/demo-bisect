package main

import "testing"

func TestIsForbiddenWord(t *testing.T) {

	t.Run("A: should return true", func(t *testing.T) {
		result := isForbiddenWord("spam")
		if !result {
			t.Errorf("Expected true, got false")
		}
	})

	t.Run("B: should return false", func(t *testing.T) {
		result := isForbiddenWord("hello")
		if result {
			t.Errorf("Expected false, got true")
		}
	})

	t.Run("C: should return false", func(t *testing.T) {
		result := isForbiddenWord("hello")
		if result {
			t.Errorf("Expected false, got true")
		}
	})

	t.Run("D: should return false", func(t *testing.T) {
		result := isForbiddenWord("hello")
		if result {
			t.Errorf("Expected false, got true")
		}
	})

	t.Run("E: should return false", func(t *testing.T) {
		result := isForbiddenWord("hello")
		if result {
			t.Errorf("Expected false, got true")
		}
	})

	t.Run("F: should return true", func(t *testing.T) {
		result := isForbiddenWord("advertisement")
		if !result {
			t.Errorf("Expected true, got false")
		}
	})

	t.Run("G: should return true", func(t *testing.T) {
		result := isForbiddenWord("viagra")
		if !result {
			t.Errorf("Expected true, got false")
		}
	})

	t.Run("H: should return true", func(t *testing.T) {
		result := isForbiddenWord("oxycontin")
		if !result {
			t.Errorf("Expected true, got false")
		}
	})

	t.Run("I: should return true", func(t *testing.T) {
		result := isForbiddenWord("error")
		if !result {
			t.Errorf("Expected true, got false")
		}
	})

	t.Run("J: should return true", func(t *testing.T) {
		result := isForbiddenWord("heroin")
		if !result {
			t.Errorf("Expected true, got false")
		}
	})

	t.Run("K: should return true", func(t *testing.T) {
		result := isForbiddenWord("fentanyl")
		if !result {
			t.Errorf("Expected true, got false")
		}
	})
}
