package groupcolor

import (
	"math"
	"path/filepath"
	"testing"
)

func hueDistance(a, b float64) float64 {
	d := math.Abs(a - b)
	return math.Min(d, 360-d)
}

func TestFirstInitTwoGroupsAreOpposite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "colors.json")
	s := New(path)
	s.EnsureGroups([]string{"Sistemas", "Infraestrutura"})

	a, okA := s.Hue("Sistemas")
	b, okB := s.Hue("Infraestrutura")
	if !okA || !okB {
		t.Fatal("grupos sem cor")
	}
	if d := hueDistance(a, b); d != 180 {
		t.Errorf("distância = %v, esperado 180", d)
	}
}

func TestFirstInitEvenlySpaced(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "colors.json"))
	s.EnsureGroups([]string{"A", "B", "C"})
	a, _ := s.Hue("A")
	b, _ := s.Hue("B")
	c, _ := s.Hue("C")
	for _, d := range []float64{hueDistance(a, b), hueDistance(b, c), hueDistance(a, c)} {
		if d != 120 {
			t.Errorf("distância = %v, esperado 120", d)
		}
	}
}

func TestPersistAndNewGroupKeepsExisting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "colors.json")
	s := New(path)
	s.EnsureGroups([]string{"Sistemas", "Infraestrutura"})
	sis, _ := s.Hue("Sistemas")
	inf, _ := s.Hue("Infraestrutura")

	s2 := New(path)
	if h, _ := s2.Hue("Sistemas"); h != sis {
		t.Errorf("cor não persistida: %v != %v", h, sis)
	}
	s2.EnsureGroups([]string{"Sistemas", "Infraestrutura", "Redes"})
	if h, _ := s2.Hue("Infraestrutura"); h != inf {
		t.Errorf("cor existente alterada: %v != %v", h, inf)
	}
	r, _ := s2.Hue("Redes")
	if hueDistance(r, sis) != 90 || hueDistance(r, inf) != 90 {
		t.Errorf("novo grupo fora do maior intervalo: %v", r)
	}
}

func TestMultiHueAvoidsGroups(t *testing.T) {
	path := filepath.Join(t.TempDir(), "colors.json")
	s := New(path)
	s.EnsureGroups([]string{"Sistemas", "Infraestrutura"})
	sis, _ := s.Hue("Sistemas")
	inf, _ := s.Hue("Infraestrutura")
	m := s.MultiHue()
	if hueDistance(m, sis) != 90 || hueDistance(m, inf) != 90 {
		t.Errorf("cor comum colide com grupos: %v (sis %v, inf %v)", m, sis, inf)
	}
	if New(path).MultiHue() != m {
		t.Error("cor comum não persistida")
	}
}
