package main

import "testing"

func TestIsForbiddenWord(t *testing.T) {

	t.Run("A: should return true", func(t *testing.T) {
		result := isForbiddenWord("spam")
		if !result {
			t.Errorf("Expected true, got false")
		}
	})

}
