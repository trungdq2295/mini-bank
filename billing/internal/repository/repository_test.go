package repository

import (
	"context"
	"testing"
)

func TestPing(t *testing.T) {
	if err := New().Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}
