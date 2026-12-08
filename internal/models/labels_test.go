package models

import (
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

func TestLabelsAreReadAsTheWorkerReadsThem(t *testing.T) {
	t.Parallel()
	labels, err := csvLabels([]byte("tag_id,name,category,count,ips\n1,1girl,0,5,\n2,hatsune_miku,4,3,\"[\"\"vocaloid\"\"]\"\n3,general,9,1,\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []c.Label{{Name: "1girl", NS: "general"}, {Name: "hatsune_miku", NS: "character", Series: []string{"vocaloid"}}, {Name: "general", NS: "rating"}}
	if len(labels) != len(want) {
		t.Fatalf("%+v", labels)
	}
	for i := range want {
		if labels[i].Name != want[i].Name || labels[i].NS != want[i].NS || !slices.Equal(labels[i].Series, want[i].Series) {
			t.Errorf("label %d: %+v, want %+v", i, labels[i], want[i])
		}
	}
	list, err := listLabels([]byte("a\r\nb\n\n"))
	if err != nil || len(list) != 2 || list[1].Name != "b" {
		t.Fatalf("%+v %v", list, err)
	}
}
