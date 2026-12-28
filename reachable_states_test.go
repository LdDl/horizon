package horizon

import (
	"testing"

	"github.com/LdDl/horizon/spatial"
	"github.com/golang/geo/s2"
)

func testReachablePosition(id int) *RoadPosition {
	edge := &spatial.Edge{ID: int64(id), Source: int64(id), Target: int64(id + 1), Polyline: &s2.Polyline{}}
	return NewRoadPositionFromLonLat(id, edge.Source, edge.Target, edge, 0, 0, 0)
}

func TestReachableStatesIgnoresDeadLocalPredecessor(t *testing.T) {
	dead := testReachablePosition(0)
	alive := testReachablePosition(1)
	currentFromDead := testReachablePosition(2)
	currentFromAlive := testReachablePosition(3)
	previous := RoadPositions{dead, alive}
	current := RoadPositions{currentFromDead, currentFromAlive}
	routes := lengths{{dead.RoadPositionID, currentFromDead.RoadPositionID}: 1}
	reachable := map[int]struct{}{alive.RoadPositionID: {}}
	got := reachableStates(previous, current, routes, reachable)
	if len(got) != 0 {
		t.Fatalf("reachable states = %#v, want empty set", got)
	}
	routes[[2]int{alive.RoadPositionID, currentFromAlive.RoadPositionID}] = 2
	got = reachableStates(previous, current, routes, reachable)
	if len(got) != 1 {
		t.Fatalf("reachable states = %#v, want one state", got)
	}
	if _, ok := got[currentFromAlive.RoadPositionID]; !ok {
		t.Fatalf("reachable states = %#v, missing surviving transition", got)
	}
}
