package connect4

import "testing"

func TestPlayerZeroValue(t *testing.T) {
	var p Player
	if p != None {
		t.Errorf("expected zero value Player to be None, got %v", p)
	}
}

func TestPlayerConstantsDistinct(t *testing.T) {
	if None == Player1 {
		t.Error("None and Player1 must be distinct constants")
	}
	if None == Player2 {
		t.Error("None and Player2 must be distinct constants")
	}
	if Player1 == Player2 {
		t.Error("Player1 and Player2 must be distinct constants")
	}
}

func TestGameImplementsReader(_ *testing.T) {
	var _ Reader = (*Game)(nil)
}
