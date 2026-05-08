package ai

import (
	"testing"
)

const (
	testDepthFive       = 5
	testDepthOne        = 1
	invalidDepthNegOne  = -1
	invalidDepthNegFive = -5
)

// TestEngineZeroValue verifies that a zero-value Engine has MaxDepth equal to
// zero and that calling ChooseMove returns an error.
func TestEngineZeroValue(t *testing.T) {
	var e Engine
	if e.MaxDepth != 0 {
		t.Errorf("zero-value Engine.MaxDepth = %d, want 0", e.MaxDepth)
	}

	_, err := e.ChooseMove(nil)
	if err == nil {
		t.Error("expected error from zero-value Engine.ChooseMove, got nil")
	}
}

// TestNewEngineWithDepth5 verifies that an Engine correctly stores a positive
// MaxDepth value.
func TestNewEngineWithDepth5(t *testing.T) {
	e := Engine{MaxDepth: testDepthFive}
	if e.MaxDepth != testDepthFive {
		t.Errorf("Engine.MaxDepth = %d, want %d", e.MaxDepth, testDepthFive)
	}
}

// TestChooseMoveRequiresNonZeroDepth verifies that ChooseMove returns an error
// when the Engine is configured with zero or negative MaxDepth.
func TestChooseMoveRequiresNonZeroDepth(t *testing.T) {
	tests := []struct {
		name  string
		depth int
	}{
		{"zero depth", 0},
		{"negative depth", invalidDepthNegOne},
		{"large negative depth", invalidDepthNegFive},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := Engine{MaxDepth: tt.depth}
			_, err := e.ChooseMove(nil)
			if err == nil {
				t.Errorf("expected error when MaxDepth is %d, got nil", tt.depth)
			}
		})
	}
}

// TestChooseMoveRequiresValidReader verifies that ChooseMove returns an error
// when passed a nil connect4.Reader.
func TestChooseMoveRequiresValidReader(t *testing.T) {
	e := Engine{MaxDepth: testDepthOne}
	_, err := e.ChooseMove(nil)
	if err == nil {
		t.Error("expected error when Reader is nil, got nil")
	}
}

// TestEngineDoesNotPanicOnNilReader ensures that ChooseMove returns an error
// rather than panicking when provided a nil Reader.
func TestEngineDoesNotPanicOnNilReader(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("ChooseMove panicked with nil Reader: %v", r)
		}
	}()

	e := Engine{MaxDepth: testDepthOne}
	_, err := e.ChooseMove(nil)
	if err == nil {
		t.Error("expected error when Reader is nil, got nil")
	}
}
