package store

import (
	"context"
	"errors"
	"testing"

	"github.com/avekrivoy/linkforge/internal/link"
)

func cancelledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestStoreMethodsReturnContextError(t *testing.T) {
	ctx := cancelledContext()
	st := New()

	t.Run("Create", func(t *testing.T) {
		_, err := st.Create(ctx, link.Link{
			ID:   1,
			Code: "test",
		})

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("ByCode", func(t *testing.T) {
		_, err := st.ByCode(ctx, "test")

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("ListByOwner", func(t *testing.T) {
		_, err := st.ListByOwner(ctx, "owner", link.Page{})

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		err := st.Delete(ctx, 1)

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestStoreCancelledCreateDoesNotModifyStore(t *testing.T) {
	st := New()

	ctx := cancelledContext()

	_, err := st.Create(ctx, link.Link{
		ID:   1,
		Code: "test",
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if got := st.Count(); got != 0 {
		t.Fatalf("expected empty store, got %d links", got)
	}
}
