package brand

import "testing"

func TestProfileValidate(t *testing.T) {
	p := Profile{ID: "synthetic-brand", Name: "Synthetic Brand", Colors: []string{"#123456"}, Languages: []string{"nb-NO", "en"}}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.Colors = []string{"red"}
	if p.Validate() == nil {
		t.Fatal("invalid color accepted")
	}
	p.Colors = nil
	p.ID = "../brand"
	if p.Validate() == nil {
		t.Fatal("invalid ID accepted")
	}
}
