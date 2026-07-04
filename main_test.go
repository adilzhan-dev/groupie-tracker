package main

import "testing"

func TestFetchArtists(t *testing.T) {
	artists , err := fetchArtists()
	if err != nil {
		t.Errorf("ожидали nil, получили: %v", err)
	}

	if len(artists) == 0 {
		t.Error("список пустой")
	}
}

func TestFetchRelation(t *testing.T) {
	relation, err := fetchRelation(1)
	if err != nil {
		t.Errorf("ожтдали nil, получили: %v", err)
	}

	if len(relation.DatesLocation) == 0 {
		t.Error("список пустой")
	}
}
