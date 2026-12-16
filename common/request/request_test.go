package request

import "testing"

func TestPageNormalize(t *testing.T) {
	page, size := (Page{Page: 0, PageSize: 500}).Normalize(20, 100)
	if page != 1 {
		t.Fatalf("page = %d, want 1", page)
	}
	if size != 100 {
		t.Fatalf("page size = %d, want 100", size)
	}
}
