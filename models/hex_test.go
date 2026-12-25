package models

import "testing"

func TestOddQNeighbors(t *testing.T) {
	for _, tc := range []struct {
		from Coord
		want [6]Coord
	}{
		{Coord{4, 7}, [6]Coord{{4, 8}, {5, 8}, {5, 7}, {4, 6}, {3, 7}, {3, 8}}},
		{Coord{5, 7}, [6]Coord{{5, 8}, {6, 7}, {6, 6}, {5, 6}, {4, 6}, {4, 7}}},
	} {
		for i, names := range [][2]string{{"north", "N"}, {"North-East", "ne"}, {"south-east", "Se"}, {"SOUTH", "s"}, {"south-west", "SW"}, {"north-west", "nW"}} {
			for _, name := range names {
				if got, ok := tc.from.Neighbor(name); !ok || got != tc.want[i] {
					t.Errorf("%v %s = %v, %t; want %v", tc.from, name, got, ok, tc.want[i])
				}
			}
		}
	}
}

func TestMapBoundaries(t *testing.T) {
	for from, directions := range map[Coord][]string{
		{0, 0}:   {"S", "SW", "NW"},
		{99, 99}: {"N", "NE", "SE"},
		{0, 99}:  {"NE"},
		{99, 0}:  {"SW"},
		{4, 7}:   {"E", "W", ""},
		{4, -1}:  {"N"},
	} {
		for _, direction := range directions {
			if _, ok := from.Neighbor(direction); ok {
				t.Errorf("unexpected move from %v toward %q", from, direction)
			}
		}
	}
}

func TestParseTerrain(t *testing.T) {
	for _, name := range []string{"plains", "forests", "mountains", "hills", "forested hills", "wastelands", "lakes", "seas"} {
		if got, err := ParseTerrain(name); err != nil || string(got) != name {
			t.Errorf("ParseTerrain(%q) = %q, %v", name, got, err)
		}
	}
	if got, err := ParseTerrain("Badlands"); err != nil || got != Wastelands {
		t.Errorf("Badlands = %q, %v; want wastelands", got, err)
	}
	if _, err := ParseTerrain("desert"); err == nil {
		t.Error("accepted desert state as terrain")
	}
}
