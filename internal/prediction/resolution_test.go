package prediction

import (
	"testing"

	"github.com/polypups/polypups/internal/db"
)

func TestWinningOptionBreaksTieByLowestOptionID(t *testing.T) {
	winningID, ok := winningOption(map[int64]int{42: 3, 11: 3, 9: 2})
	if !ok {
		t.Fatalf("expected winner to exist")
	}
	if winningID != 11 {
		t.Fatalf("expected winner 11, got %d", winningID)
	}
}

func TestProportionalAllocationDistributesEntirePool(t *testing.T) {
	allocations := proportionalAllocation([]db.MarketParticipation{
		{UserID: 1, BetAmount: 100},
		{UserID: 2, BetAmount: 50},
		{UserID: 3, BetAmount: 50},
	}, 200, 101)

	if len(allocations) != 3 {
		t.Fatalf("expected 3 allocations, got %d", len(allocations))
	}

	total := int32(0)
	for _, allocation := range allocations {
		total += allocation.amount
	}
	if total != 101 {
		t.Fatalf("expected total 101, got %d", total)
	}

	if allocations[0].amount < allocations[1].amount {
		t.Fatalf("expected highest bettor to get at least as much as others")
	}
}
