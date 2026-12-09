package transfer

import (
	"errors"
	"math/rand/v2"
	"sync"
	"testing"
	"time"
)

func balance(t *testing.T, b *Bank, id int) int64 {
	t.Helper()
	v, err := b.Balance(id)
	if err != nil {
		t.Fatalf("Balance(%d): %v", id, err)
	}
	return v
}

func finishWithin(t *testing.T, d time.Duration, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		fn()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("did not finish within %v: probably a deadlock", d)
	}
}

func TestTransferMovesMoney(t *testing.T) {
	b := NewBank(map[int]int64{1: 10_000, 2: 500})

	if err := b.Transfer(1, 2, 2_500); err != nil {
		t.Fatal(err)
	}
	if got := balance(t, b, 1); got != 7_500 {
		t.Fatalf("account 1 = %d, want 7500", got)
	}
	if got := balance(t, b, 2); got != 3_000 {
		t.Fatalf("account 2 = %d, want 3000", got)
	}
}

func TestCanSpendEntireBalance(t *testing.T) {
	b := NewBank(map[int]int64{1: 100, 2: 0})
	if err := b.Transfer(1, 2, 100); err != nil {
		t.Fatalf("transferring the exact balance failed: %v", err)
	}
	if got := balance(t, b, 1); got != 0 {
		t.Fatalf("account 1 = %d, want 0", got)
	}
}

func TestRejectedTransfersChangeNothing(t *testing.T) {
	tests := []struct {
		name     string
		from, to int
		amount   int64
		want     error
	}{
		{"insufficient funds", 1, 2, 10_001, ErrInsufficientFunds},
		{"unknown sender", 9, 2, 100, ErrAccountNotFound},
		{"unknown receiver", 1, 9, 100, ErrAccountNotFound},
		{"zero amount", 1, 2, 0, ErrInvalidAmount},
		{"negative amount", 1, 2, -100, ErrInvalidAmount},
		{"same account", 1, 1, 100, ErrSameAccount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := NewBank(map[int]int64{1: 10_000, 2: 500})

			err := b.Transfer(tc.from, tc.to, tc.amount)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if got := balance(t, b, 1); got != 10_000 {
				t.Fatalf("account 1 = %d after a rejected transfer, want 10000", got)
			}
			if got := balance(t, b, 2); got != 500 {
				t.Fatalf("account 2 = %d after a rejected transfer, want 500", got)
			}
		})
	}
}

func TestBalanceOfUnknownAccount(t *testing.T) {
	b := NewBank(map[int]int64{1: 100})
	if _, err := b.Balance(42); !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("err = %v, want ErrAccountNotFound", err)
	}
}

func TestBankCopiesItsInput(t *testing.T) {
	input := map[int]int64{1: 100, 2: 100}
	b := NewBank(input)
	input[1] = 1_000_000

	if got := balance(t, b, 1); got != 100 {
		t.Fatalf("account 1 = %d after the caller changed its map, want 100", got)
	}
}

func TestOppositeTransfersDoNotDeadlock(t *testing.T) {
	b := NewBank(map[int]int64{1: 1_000_000, 2: 1_000_000})

	finishWithin(t, 5*time.Second, func() {
		var wg sync.WaitGroup
		for i := range 1_000 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if i%2 == 0 {
					_ = b.Transfer(1, 2, 10)
				} else {
					_ = b.Transfer(2, 1, 10)
				}
			}()
		}
		wg.Wait()
	})

	if got := b.Total(); got != 2_000_000 {
		t.Fatalf("total = %d, want 2000000", got)
	}
}

func TestThousandConcurrentTransfersKeepTheBooksBalanced(t *testing.T) {
	const accounts = 10
	const start = int64(1_000_000)
	balances := make(map[int]int64, accounts)
	for id := range accounts {
		balances[id] = start
	}
	b := NewBank(balances)

	finishWithin(t, 5*time.Second, func() {
		var wg sync.WaitGroup
		for range 1_000 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				from := rand.IntN(accounts)
				to := rand.IntN(accounts)
				err := b.Transfer(from, to, rand.Int64N(50_000)+1)
				if err != nil && !errors.Is(err, ErrInsufficientFunds) && !errors.Is(err, ErrSameAccount) {
					t.Errorf("unexpected error: %v", err)
				}
			}()
		}
		wg.Wait()
	})

	if got := b.Total(); got != accounts*start {
		t.Fatalf("total = %d, want %d: money was created or destroyed", got, accounts*start)
	}
	for id := range accounts {
		if got := balance(t, b, id); got < 0 {
			t.Fatalf("account %d = %d: balance went negative", id, got)
		}
	}
}

func TestTotalIsConsistentDuringTransfers(t *testing.T) {
	const accounts = 10
	const start = int64(1_000_000)
	balances := make(map[int]int64, accounts)
	for id := range accounts {
		balances[id] = start
	}
	b := NewBank(balances)

	finishWithin(t, 5*time.Second, func() {
		var wg sync.WaitGroup
		for range 500 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = b.Transfer(rand.IntN(accounts), rand.IntN(accounts), rand.Int64N(10_000)+1)
			}()
		}
		for range 50 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if got := b.Total(); got != accounts*start {
					t.Errorf("Total() during transfers = %d, want %d", got, accounts*start)
				}
				if v, err := b.Balance(rand.IntN(accounts)); err != nil || v < 0 {
					t.Errorf("Balance() during transfers = %d, %v", v, err)
				}
			}()
		}
		wg.Wait()
	})
}
