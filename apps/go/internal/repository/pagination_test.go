package repository

import "testing"

func TestInferPageTotalMatchesSpringDataPageOptimization(t *testing.T) {
	tests := []struct {
		name         string
		page         int64
		size         int64
		itemCount    int
		wantTotal    int64
		wantInferred bool
	}{
		{name: "short first page", page: 0, size: 10, itemCount: 7, wantTotal: 7, wantInferred: true},
		{name: "empty first page", page: 0, size: 10, itemCount: 0, wantTotal: 0, wantInferred: true},
		{name: "short later page", page: 2, size: 10, itemCount: 4, wantTotal: 24, wantInferred: true},
		{name: "full page requires count", page: 2, size: 10, itemCount: 10, wantInferred: false},
		{name: "empty out-of-range page requires count", page: 5, size: 10, itemCount: 0, wantInferred: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotTotal, gotInferred := inferPageTotal(test.page, test.size, test.itemCount)
			if gotTotal != test.wantTotal || gotInferred != test.wantInferred {
				t.Fatalf("inferPageTotal(%d, %d, %d) = (%d, %t), want (%d, %t)", test.page, test.size, test.itemCount, gotTotal, gotInferred, test.wantTotal, test.wantInferred)
			}
		})
	}
}
