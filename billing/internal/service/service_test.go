package service

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/trungdq2295/mini-bank/billing/internal/domain"
)

type fakeRepo struct {
	mu   sync.Mutex
	keys map[string]domain.Payment
	n    int64
}

func (r *fakeRepo) Ping(context.Context) error { return nil }
func (r *fakeRepo) SavePayment(_ context.Context, p domain.Payment) (domain.Payment, error) {
	p.ID = atomic.AddInt64(&r.n, 1)
	return p, nil
}
func (r *fakeRepo) SavePaymentWithKey(_ context.Context, p domain.Payment, key string) (domain.Payment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p.ID = atomic.AddInt64(&r.n, 1)
	r.keys[keyOf(p.AccountID, key)] = p
	return p, nil
}
func (r *fakeRepo) FindPaymentByKey(_ context.Context, id int64, key string) (domain.Payment, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.keys[keyOf(id, key)]
	return p, ok, nil
}

func keyOf(id int64, key string) string { return string(rune(id)) + "/" + key }

type fakeBank struct {
	calls int32
	err   error
	delay time.Duration
}

func (b *fakeBank) Withdraw(context.Context, int64, int64) error {
	atomic.AddInt32(&b.calls, 1)
	time.Sleep(b.delay)
	return b.err
}

func newSvc(b *fakeBank) *Service {
	return New(&fakeRepo{keys: map[string]domain.Payment{}}, b)
}

func TestConcurrentSameKeyChargesOnce(t *testing.T) {
	b := &fakeBank{delay: 50 * time.Millisecond}
	s := newSvc(b)
	var wg sync.WaitGroup
	ids := make([]int64, 2)
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, err := s.Pay(context.Background(), 1, 30, "k")
			if err != nil {
				t.Error(err)
			}
			ids[i] = p.ID
		}()
	}
	wg.Wait()
	if b.calls != 1 || ids[0] != ids[1] {
		t.Fatalf("calls=%d ids=%v", b.calls, ids)
	}
	if len(s.locks) != 0 {
		t.Fatalf("locks left: %d", len(s.locks))
	}
}

func TestRefusedPaymentIsNotRemembered(t *testing.T) {
	b := &fakeBank{err: domain.ErrInsufficientFunds}
	s := newSvc(b)
	if _, err := s.Pay(context.Background(), 1, 30, "k"); !errors.Is(err, domain.ErrInsufficientFunds) {
		t.Fatal(err)
	}
	b.err = nil
	if _, err := s.Pay(context.Background(), 1, 30, "k"); err != nil {
		t.Fatal(err)
	}
	if b.calls != 2 {
		t.Fatalf("calls=%d", b.calls)
	}
}

func TestEmptyKeyAlwaysCharges(t *testing.T) {
	b := &fakeBank{}
	s := newSvc(b)
	for range 2 {
		if _, err := s.Pay(context.Background(), 1, 30, ""); err != nil {
			t.Fatal(err)
		}
	}
	if b.calls != 2 {
		t.Fatalf("calls=%d", b.calls)
	}
}

func TestSameKeyOnTwoAccountsChargesBoth(t *testing.T) {
	b := &fakeBank{}
	s := newSvc(b)
	for _, id := range []int64{1, 2} {
		if _, err := s.Pay(context.Background(), id, 30, "k"); err != nil {
			t.Fatal(err)
		}
	}
	if b.calls != 2 {
		t.Fatalf("calls=%d", b.calls)
	}
}

func TestWaiterGivesUpOnCancel(t *testing.T) {
	b := &fakeBank{delay: 100 * time.Millisecond}
	s := newSvc(b)
	done := make(chan struct{})
	go func() { s.Pay(context.Background(), 1, 30, "k"); close(done) }()
	time.Sleep(20 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, err := s.Pay(ctx, 1, 30, "k"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err=%v", err)
	}
	<-done
	if len(s.locks) != 0 || b.calls != 1 {
		t.Fatalf("locks=%d calls=%d", len(s.locks), b.calls)
	}
}
