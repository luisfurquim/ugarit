package epub30

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestAddContributor(t *testing.T) {
	var b Book
	b.AddContributor("Fulana de Tal", "colab1", "cov")
	b.AddContributor("Beltrano", "colab2", "")

	out, err := xml.Marshal(b.Package.Metadata)
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{
		`<dc:contributor id="colab1">Fulana de Tal</dc:contributor>`,
		`<dc:contributor id="colab2">Beltrano</dc:contributor>`,
		`<meta refines="#colab1" property="role" scheme="marc:relators">cov</meta>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %s em\n%s", want, got)
		}
	}
	if strings.Count(got, `property="role"`) != 1 {
		t.Errorf("colaborador sem papel não deve ganhar meta de papel:\n%s", got)
	}
}
