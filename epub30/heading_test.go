package epub30

import "testing"

func TestSetHeading(t *testing.T) {
	gen, err := NewIndexGenerator("Livro")
	if err != nil {
		t.Fatal(err)
	}
	gen.SetHeading("Sumário & <índice>")
	gen.SetHeading("Sumário")
	h := gen.doc.Find("nav#toc > h1")
	if h.Length() != 1 || h.Text() != "Sumário" {
		t.Fatalf("h1: %d, %q", h.Length(), h.Text())
	}
	if gen.doc.Find("nav#toc > :first-child").Nodes[0].Data != "h1" {
		t.Error("o h1 deve vir antes da lista")
	}
	gen.SetHeading("A & <b>")
	if got := gen.doc.Find("nav#toc > h1").Text(); got != "A & <b>" {
		t.Errorf("texto deve ser escapado, não interpretado: %q", got)
	}
}
