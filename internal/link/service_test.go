package link

import (
	"context"
	"errors"
	"testing"
)

type mockStore struct {
	createCalls int
	byCodeCalls int
	listCalls   int
	deleteCalls int

	createErr error
}

func (m *mockStore) Create(
	ctx context.Context,
	l Link,
) (Link, error) {
	m.createCalls++

	if m.createErr != nil {
		return Link{}, m.createErr
	}

	return l, nil
}

func (m *mockStore) ByCode(
	ctx context.Context,
	code string,
) (Link, error) {
	m.byCodeCalls++
	return Link{}, ErrNotFound
}

func (m *mockStore) ListByOwner(
	ctx context.Context,
	ownerID string,
	page Page,
) ([]Link, error) {
	m.listCalls++
	return nil, nil
}

func (m *mockStore) Delete(
	ctx context.Context,
	id uint64,
) error {
	m.deleteCalls++
	return nil
}

func newCancelledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestServiceMethodsReturnContextError(t *testing.T) {
	ctx := newCancelledContext()
	st := &mockStore{}
	svc := NewService(st)

	t.Run("Shorten", func(t *testing.T) {
		_, err := svc.Shorten(ctx, ShortenRequest{
			Target:  "https://example.com",
			OwnerID: "owner",
		})

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("Resolve", func(t *testing.T) {
		_, err := svc.Resolve(ctx, "abc123")

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("List", func(t *testing.T) {
		_, err := svc.List(ctx, "owner", Page{})

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		err := svc.Delete(ctx, "owner", "abc123")

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	if st.createCalls != 0 {
		t.Errorf("Create called %d times, want 0", st.createCalls)
	}

	if st.byCodeCalls != 0 {
		t.Errorf("ByCode called %d times, want 0", st.byCodeCalls)
	}

	if st.listCalls != 0 {
		t.Errorf("ListByOwner called %d times, want 0", st.listCalls)
	}

	if st.deleteCalls != 0 {
		t.Errorf("Delete called %d times, want 0", st.deleteCalls)
	}
}

func TestShortenCancelledContextDoesNotConsumeID(t *testing.T) {
	st := &mockStore{}
	svc := NewService(st, WithFirstID(10))

	ctx := newCancelledContext()

	_, err := svc.Shorten(ctx, ShortenRequest{
		Target:  "https://example.com",
		OwnerID: "owner",
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if st.createCalls != 0 {
		t.Fatalf("store Create called %d times, want 0", st.createCalls)
	}

	if svc.ID != 10 {
		t.Fatalf("ID consumed after cancellation: got %d, want 10", svc.ID)
	}

	created, err := svc.Shorten(
		context.Background(),
		ShortenRequest{
			Target:  "https://example.com",
			OwnerID: "owner",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if created.ID != 10 {
		t.Errorf("first created ID = %d, want 10", created.ID)
	}

	if svc.ID != 11 {
		t.Errorf("next ID = %d, want 11", svc.ID)
	}

	if st.createCalls != 1 {
		t.Errorf("Create called %d times, want 1", st.createCalls)
	}
}

func TestWithFirstID(t *testing.T) {
	tests := []struct {
		name    string
		firstID uint64
		wantID  uint64
	}{
		{
			name:    "custom first ID",
			firstID: 42,
			wantID:  42,
		},
		{
			name:    "zero is ignored",
			firstID: 0,
			wantID:  1,
		},
		{
			name:    "default ID",
			firstID: 1,
			wantID:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(
				&mockStore{},
				WithFirstID(tt.firstID),
			)

			if svc.ID != tt.wantID {
				t.Errorf(
					"first ID = %d, want %d",
					svc.ID,
					tt.wantID,
				)
			}
		})
	}
}
