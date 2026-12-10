package glpi

import "testing"

func TestDecodeHTMLEntities(t *testing.T) {
	cases := map[string]string{
		"Office 365 &#38; Demais Aplicativos &#62; Office 365": "Office 365 & Demais Aplicativos > Office 365",
		"Protheus &amp;#62; Fiscal":                            "Protheus > Fiscal",
		"Texto normal":                                         "Texto normal",
		"&lt;script&gt;":                                       "<script>",
	}
	for in, want := range cases {
		if got := parseString(in); got != want {
			t.Errorf("parseString(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestExtractLastCategory(t *testing.T) {
	cases := map[string]string{
		"BackOffice > Fiscal e tributário > Transmissão":            "Transmissão",
		"Protheus > BackOffice > Fiscal e tributário > Transmissão": "Transmissão",
		"Transmissão":                                               "Transmissão",
		"Hardware > Computador":                                     "Computador",
		"Equipamentos e Acessórios > Perda / Roubo":                 "Perda / Roubo",
		"A > B > ":                                                  "B",
		"":                                                          "",
		"   ":                                                       "",
	}
	for in, want := range cases {
		if got := extractLastCategory(in); got != want {
			t.Errorf("extractLastCategory(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseValues(t *testing.T) {
	got := parseValues([]interface{}{"Sistemas", "Infraestrutura", "Sistemas"})
	if len(got) != 2 || got[0] != "Sistemas" || got[1] != "Infraestrutura" {
		t.Errorf("array: %v", got)
	}
	got = parseValues("Sistemas$$##$$Infraestrutura")
	if len(got) != 2 {
		t.Errorf("separador: %v", got)
	}
	if got = parseValues(nil); len(got) != 0 {
		t.Errorf("nil: %v", got)
	}
}
