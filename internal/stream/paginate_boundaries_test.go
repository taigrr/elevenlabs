package stream

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestPaginateTerminalPages(t *testing.T) {
	tests := []struct {
		name string
		page Page[int]
	}{
		{"has more false", Page[int]{Items: []int{7, 8}, Next: "unused"}},
		{"empty next cursor", Page[int]{Items: []int{7, 8}, HasMore: true}},
		{"unchanged cursor", Page[int]{Items: []int{7, 8}, Next: "start", HasMore: true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			var got []int
			for item, err := range Paginate(context.Background(), "start", func(_ context.Context, cursor string) (Page[int], error) {
				calls++
				if calls > 1 {
					t.Fatal("fetched beyond terminal page")
				}
				if cursor != "start" {
					t.Fatalf("cursor = %q, want start", cursor)
				}
				return test.page, nil
			}) {
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, item)
			}
			if calls != 1 || !reflect.DeepEqual(got, []int{7, 8}) {
				t.Fatalf("calls = %d, items = %v", calls, got)
			}
		})
	}
}

func TestPaginateContinuesThroughEmptyPage(t *testing.T) {
	type contextKey struct{}
	ctx := context.WithValue(context.Background(), contextKey{}, "value")
	var cursors []string
	var got []int
	for item, err := range Paginate(ctx, "initial", func(received context.Context, cursor string) (Page[int], error) {
		if received != ctx {
			t.Fatal("fetch did not receive original context")
		}
		cursors = append(cursors, cursor)
		switch len(cursors) {
		case 1:
			return Page[int]{Next: "after-empty", HasMore: true}, nil
		case 2:
			return Page[int]{Items: []int{9}}, nil
		default:
			t.Fatal("fetched beyond final page")
			return Page[int]{}, nil
		}
	}) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, item)
	}
	if !reflect.DeepEqual(cursors, []string{"initial", "after-empty"}) || !reflect.DeepEqual(got, []int{9}) {
		t.Fatalf("cursors = %v, items = %v", cursors, got)
	}
}

func TestPaginateFetchErrorDiscardsPage(t *testing.T) {
	sentinel := errors.New("fetch failed")
	calls, yields := 0, 0
	for item, err := range Paginate(context.Background(), "", func(context.Context, string) (Page[int], error) {
		calls++
		if calls > 1 {
			t.Fatal("fetched again after error")
		}
		return Page[int]{Items: []int{42}, Next: "unused", HasMore: true}, sentinel
	}) {
		yields++
		if item != 0 || err != sentinel {
			t.Fatalf("item = %d, error = %v; want zero and original error", item, err)
		}
	}
	if calls != 1 || yields != 1 {
		t.Fatalf("calls = %d, yields = %d", calls, yields)
	}
}
