package tui

import (
	"testing"

	"github.com/avik-root/SmartTrash/internal/cleaner"
	"github.com/avik-root/SmartTrash/internal/rules"
	"github.com/avik-root/SmartTrash/internal/scanner"
)

func TestConfirmationPolicy(t *testing.T) {
	safe := &scanner.Candidate{Risk: rules.Safe, Reclaim: 1 << 20}
	caution := &scanner.Candidate{Risk: rules.Caution, Reclaim: 1 << 20}

	c := &cleanModel{confirmEach: true}
	if !c.needsAsk(safe) || !c.needsAsk(caution) {
		t.Fatal("confirm-each must ask for every item")
	}
	c.yesAll = true
	if c.needsAsk(safe) {
		t.Error("'yes to all' should stop asking for normal items")
	}
	if !c.needsAsk(caution) {
		t.Error("caution items must always be confirmed individually, even after 'yes to all'")
	}
	c = &cleanModel{confirmEach: false}
	if c.needsAsk(safe) {
		t.Error("batch mode asks once up front, not per safe item")
	}
	if !c.needsAsk(caution) {
		t.Error("caution items must be confirmed individually in batch mode")
	}
}

func TestBatchWord(t *testing.T) {
	small := []*scanner.Candidate{{Reclaim: 1 << 20}}
	big := []*scanner.Candidate{{Reclaim: 11 << 30}}
	if w := (&cleanModel{queue: small, mode: cleaner.ModeTrash}).batchWord(); w != "y" {
		t.Errorf("small trash batch word = %q", w)
	}
	if w := (&cleanModel{queue: big, mode: cleaner.ModeTrash}).batchWord(); w != "delete" {
		t.Errorf(">=10GB batch must require typing delete, got %q", w)
	}
	if w := (&cleanModel{queue: small, mode: cleaner.ModePermanent}).batchWord(); w != "delete" {
		t.Errorf("permanent batch must require typing delete, got %q", w)
	}
}
