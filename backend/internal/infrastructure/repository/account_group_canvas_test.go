package repository

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"testing"
)

func TestCanvasOrderRequiresExactMembership(t *testing.T) {
	members := map[int64]int{2: 50, 3: 50}
	for _, ids := range [][]int64{{2}, {2, 2}, {2, 4}} {
		if canvasOrderValid(members, ids) {
			t.Fatalf("accepted incomplete or invalid order %v", ids)
		}
	}
	if !canvasOrderValid(members, []int64{3, 2}) {
		t.Fatal("rejected valid order")
	}
}

func TestCanvasChangesRequireGroupVersion(t *testing.T) {
	req := service.CanvasChanges{Operations: []service.CanvasOperation{{Type: "remove", AccountID: 1, GroupID: 2}}}
	if req.Validate() == nil {
		t.Fatal("accepted unversioned write")
	}
}
