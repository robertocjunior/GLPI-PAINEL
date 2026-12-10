package config

import "testing"

func TestParseGroupColors(t *testing.T) {
	got := parseGroupColors(`Grupo A=#8bc74b; Grupo B = 102E48 ;Invalido=#XYZ;SemCor`)
	if len(got) != 2 || got["Grupo A"] != "#8BC74B" || got["Grupo B"] != "#102E48" {
		t.Errorf("parseGroupColors = %v", got)
	}
	if c := normalizeHexColor(`"#fdc006"`); c != "#FDC006" {
		t.Errorf("normalizeHexColor = %q", c)
	}
}
