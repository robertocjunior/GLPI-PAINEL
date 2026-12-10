// Package groupcolor atribui e persiste uma cor (matiz HSL) para cada grupo técnico do GLPI.
//
// Na primeira inicialização, os grupos conhecidos recebem matizes igualmente espaçados no
// círculo cromático (360°/N), garantindo a máxima distância possível entre as cores: com
// dois grupos eles ficam a 180° (cores opostas/complementares), com três a 120°, etc.
// Grupos que surgirem depois recebem o ponto médio do maior intervalo livre do círculo,
// sem alterar as cores já definidas. As atribuições são salvas em arquivo JSON para que
// as cores permaneçam estáveis entre reinicializações.
//
// Chamados atribuídos a mais de um grupo usam uma cor comum ("multi"), escolhida no meio
// do maior intervalo livre entre as cores dos grupos, para não se confundir com nenhum deles.
//
// Cores fixas podem ser definidas por configuração (SetOverrides). Elas têm prioridade
// sobre as calculadas; o cálculo automático vale para os grupos sem cor configurada.
package groupcolor

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// baseHue é o matiz inicial do primeiro grupo (azul).
const baseHue = 210.0

type fileData struct {
	Groups   map[string]float64 `json:"groups"`
	MultiHue *float64           `json:"multi_hue,omitempty"`
}

type Store struct {
	mu    sync.Mutex
	path  string
	hues  map[string]float64
	multi *float64 // cor comum para chamados com mais de um grupo

	overrides     map[string]string // nome do grupo (minúsculo) -> cor hex fixa
	multiOverride string            // cor hex fixa para chamados com mais de um grupo
}

// Saturação e luminosidade das cores automáticas (tons pastel, legíveis com texto escuro).
const (
	autoSaturation = 85.0
	autoLightness  = 72.0
)

// SetOverrides define cores fixas por grupo (chave = nome do grupo) e para chamados com mais de um grupo.
func (s *Store) SetOverrides(groups map[string]string, multi string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.overrides = make(map[string]string, len(groups))
	for name, color := range groups {
		if key := strings.ToLower(normalize(name)); key != "" && color != "" {
			s.overrides[key] = color
		}
	}
	s.multiOverride = multi
}

// Color retorna a cor hex do grupo: a configurada, se houver, ou a calculada a partir do matiz.
func (s *Store) Color(name string) (string, bool) {
	s.mu.Lock()
	if c, ok := s.overrides[strings.ToLower(normalize(name))]; ok {
		s.mu.Unlock()
		return c, true
	}
	s.mu.Unlock()
	h, ok := s.Hue(name)
	if !ok {
		return "", false
	}
	return hslToHex(h, autoSaturation, autoLightness), true
}

// MultiColor retorna a cor hex usada quando o chamado está atribuído a mais de um grupo.
func (s *Store) MultiColor() string {
	s.mu.Lock()
	if s.multiOverride != "" {
		c := s.multiOverride
		s.mu.Unlock()
		return c
	}
	s.mu.Unlock()
	return hslToHex(s.MultiHue(), autoSaturation, autoLightness)
}

// hslToHex converte HSL (h 0-360, s e l 0-100) para "#rrggbb".
func hslToHex(h, s, l float64) string {
	s /= 100
	l /= 100
	a := s * math.Min(l, 1-l)
	f := func(n float64) int {
		k := math.Mod(n+h/30, 12)
		v := l - a*math.Max(-1, math.Min(math.Min(k-3, 9-k), 1))
		return int(math.Round(v * 255))
	}
	return fmt.Sprintf("#%02X%02X%02X", f(0), f(8), f(4))
}

// New carrega o arquivo de cores, se existir. Um arquivo ausente indica primeira inicialização.
func New(path string) *Store {
	s := &Store{path: path, hues: make(map[string]float64)}
	raw, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			slog.Warn("Não foi possível ler arquivo de cores dos grupos", "path", path, "error", err)
		}
		return s
	}
	var fd fileData
	if err := json.Unmarshal(raw, &fd); err != nil {
		slog.Warn("Arquivo de cores dos grupos inválido, será recriado", "path", path, "error", err)
		return s
	}
	for name, hue := range fd.Groups {
		if key := normalize(name); key != "" {
			s.hues[key] = normalizeHue(hue)
		}
	}
	if fd.MultiHue != nil {
		h := normalizeHue(*fd.MultiHue)
		s.multi = &h
	}
	slog.Info("Cores dos grupos carregadas", "path", path, "grupos", len(s.hues))
	return s
}

// Initialized indica se já existe ao menos um grupo com cor definida.
func (s *Store) Initialized() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.hues) > 0
}

// EnsureGroups garante que todos os grupos informados tenham cor.
// Se nenhum grupo tiver cor ainda (primeira inicialização), distribui os matizes
// igualmente no círculo. Caso contrário, encaixa os novos nos maiores intervalos livres.
func (s *Store) EnsureGroups(names []string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var missing []string
	seen := make(map[string]bool)
	for _, n := range names {
		key := normalize(n)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		if _, ok := s.hues[key]; !ok {
			missing = append(missing, key)
		}
	}
	if len(missing) == 0 {
		return
	}
	sort.Strings(missing) // ordem determinística

	if len(s.hues) == 0 {
		step := 360.0 / float64(len(missing))
		for i, key := range missing {
			s.hues[key] = normalizeHue(baseHue + float64(i)*step)
		}
	} else {
		for _, key := range missing {
			s.hues[key] = largestGapMidpoint(s.occupied())
		}
	}

	slog.Info("Cores atribuídas a grupos", "novos", missing, "total", len(s.hues))
	s.save()
}

// MultiHue retorna a cor comum usada quando o chamado está atribuído a mais de um grupo.
// É definida uma única vez, no meio do maior intervalo livre entre as cores dos grupos.
func (s *Store) MultiHue() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.multi == nil {
		h := largestGapMidpoint(s.hues)
		s.multi = &h
		slog.Info("Cor comum para chamados com mais de um grupo definida", "hue", h)
		s.save()
	}
	return *s.multi
}

// occupied retorna os matizes em uso (grupos + cor comum), para novos grupos evitarem colisão.
func (s *Store) occupied() map[string]float64 {
	m := make(map[string]float64, len(s.hues)+1)
	for k, v := range s.hues {
		m[k] = v
	}
	if s.multi != nil {
		m["\x00multi"] = *s.multi
	}
	return m
}

// Hue retorna o matiz (0-360) do grupo e se ele existe.
func (s *Store) Hue(name string) (float64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hues[normalize(name)]
	return h, ok
}

func (s *Store) save() {
	if s.path == "" {
		return
	}
	if dir := filepath.Dir(s.path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			slog.Error("Erro criando diretório do arquivo de cores", "path", s.path, "error", err)
			return
		}
	}
	raw, err := json.MarshalIndent(fileData{Groups: s.hues, MultiHue: s.multi}, "", "  ")
	if err != nil {
		slog.Error("Erro serializando cores dos grupos", "error", err)
		return
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		slog.Error("Erro gravando cores dos grupos", "path", tmp, "error", err)
		return
	}
	if err := os.Rename(tmp, s.path); err != nil {
		slog.Error("Erro gravando cores dos grupos", "path", s.path, "error", err)
	}
}

// largestGapMidpoint devolve o matiz no meio do maior arco livre entre os matizes existentes.
func largestGapMidpoint(hues map[string]float64) float64 {
	vals := make([]float64, 0, len(hues))
	for _, h := range hues {
		vals = append(vals, h)
	}
	sort.Float64s(vals)
	if len(vals) == 0 {
		return baseHue
	}
	bestStart, bestGap := vals[len(vals)-1], vals[0]+360-vals[len(vals)-1]
	for i := 1; i < len(vals); i++ {
		if gap := vals[i] - vals[i-1]; gap > bestGap {
			bestStart, bestGap = vals[i-1], gap
		}
	}
	return normalizeHue(bestStart + bestGap/2)
}

func normalizeHue(h float64) float64 {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	return math.Round(h*100) / 100
}

func normalize(name string) string {
	return strings.TrimSpace(name)
}
