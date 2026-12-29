package filestore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Store is a thread-safe file-based JSON database.
// Each "database" maps to a single .json file on disk.
type Store struct {
	mu   sync.RWMutex
	dir  string // directory where JSON files live
}

// NewStore creates a new Store. dir is the folder containing .json files.
func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

// ──────────────────────────────────────────────
// Generic CRUD
// ──────────────────────────────────────────────

// ReadAll reads all records from a JSON file.
func (s *Store) ReadAll(filename string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return os.ReadFile(s.path(filename))
}

// WriteAll writes all records to a JSON file.
func (s *Store) WriteAll(filename string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.WriteFile(s.path(filename), data, 0644)
}

// path returns the full path to a data file.
func (s *Store) path(filename string) string {
	return filepath.Join(s.dir, filename)
}

// EnsureFile creates the file with an empty array if it doesn't exist.
func (s *Store) EnsureFile(filename string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	p := s.path(filename)
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return os.WriteFile(p, []byte("[]"), 0644)
	}
	return nil
}

// ──────────────────────────────────────────────
// Typed helpers for each database
// ──────────────────────────────────────────────

// ── Brand ─────────────────────────────────────

func (s *Store) GetBrands() ([]Brand, error) {
	data, err := s.ReadAll("brand.json")
	if err != nil {
		return nil, fmt.Errorf("read brand: %w", err)
	}
	var records []Brand
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal brand: %w", err)
	}
	return records, nil
}

func (s *Store) SaveBrands(records []Brand) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal brand: %w", err)
	}
	return s.WriteAll("brand.json", data)
}

// ── Products ──────────────────────────────────

func (s *Store) GetProducts() ([]Product, error) {
	data, err := s.ReadAll("products.json")
	if err != nil {
		return nil, fmt.Errorf("read products: %w", err)
	}
	var records []Product
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal products: %w", err)
	}
	return records, nil
}

func (s *Store) SaveProducts(records []Product) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal products: %w", err)
	}
	return s.WriteAll("products.json", data)
}

// ── Persona ───────────────────────────────────

func (s *Store) GetPersonas() ([]Persona, error) {
	data, err := s.ReadAll("persona.json")
	if err != nil {
		return nil, fmt.Errorf("read persona: %w", err)
	}
	var records []Persona
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal persona: %w", err)
	}
	return records, nil
}

func (s *Store) SavePersonas(records []Persona) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal persona: %w", err)
	}
	return s.WriteAll("persona.json", data)
}

// ── Pain ──────────────────────────────────────

func (s *Store) GetPains() ([]Pain, error) {
	data, err := s.ReadAll("pain.json")
	if err != nil {
		return nil, fmt.Errorf("read pain: %w", err)
	}
	var records []Pain
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal pain: %w", err)
	}
	return records, nil
}

func (s *Store) SavePains(records []Pain) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal pain: %w", err)
	}
	return s.WriteAll("pain.json", data)
}

// ── Evidence ──────────────────────────────────

func (s *Store) GetEvidences() ([]Evidence, error) {
	data, err := s.ReadAll("evidence.json")
	if err != nil {
		return nil, fmt.Errorf("read evidence: %w", err)
	}
	var records []Evidence
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal evidence: %w", err)
	}
	return records, nil
}

func (s *Store) SaveEvidences(records []Evidence) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal evidence: %w", err)
	}
	return s.WriteAll("evidence.json", data)
}

// ── Content ───────────────────────────────────

func (s *Store) GetContents() ([]Content, error) {
	data, err := s.ReadAll("content.json")
	if err != nil {
		return nil, fmt.Errorf("read content: %w", err)
	}
	var records []Content
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal content: %w", err)
	}
	return records, nil
}

func (s *Store) SaveContents(records []Content) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal content: %w", err)
	}
	return s.WriteAll("content.json", data)
}

// ── Assets ────────────────────────────────────

func (s *Store) GetAssets() ([]Asset, error) {
	data, err := s.ReadAll("assets.json")
	if err != nil {
		return nil, fmt.Errorf("read assets: %w", err)
	}
	var records []Asset
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal assets: %w", err)
	}
	return records, nil
}

func (s *Store) SaveAssets(records []Asset) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal assets: %w", err)
	}
	return s.WriteAll("assets.json", data)
}

// ── Tasks ─────────────────────────────────────

func (s *Store) GetTasks() ([]Task, error) {
	data, err := s.ReadAll("tasks.json")
	if err != nil {
		return nil, fmt.Errorf("read tasks: %w", err)
	}
	var records []Task
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal tasks: %w", err)
	}
	return records, nil
}

func (s *Store) SaveTasks(records []Task) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal tasks: %w", err)
	}
	return s.WriteAll("tasks.json", data)
}

// ── BrandTone ─────────────────────────────────

func (s *Store) GetBrandTones() ([]BrandTone, error) {
	data, err := s.ReadAll("brand-tone.json")
	if err != nil {
		return nil, fmt.Errorf("read brand-tone: %w", err)
	}
	var records []BrandTone
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal brand-tone: %w", err)
	}
	return records, nil
}

func (s *Store) SaveBrandTones(records []BrandTone) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal brand-tone: %w", err)
	}
	return s.WriteAll("brand-tone.json", data)
}

// ── BrandValue ────────────────────────────────

func (s *Store) GetBrandValues() ([]BrandValue, error) {
	data, err := s.ReadAll("brand-values.json")
	if err != nil {
		return nil, fmt.Errorf("read brand-values: %w", err)
	}
	var records []BrandValue
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal brand-values: %w", err)
	}
	return records, nil
}

func (s *Store) SaveBrandValues(records []BrandValue) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal brand-values: %w", err)
	}
	return s.WriteAll("brand-values.json", data)
}

// ── BrandKeyword ──────────────────────────────

func (s *Store) GetBrandKeywords() ([]BrandKeyword, error) {
	data, err := s.ReadAll("brand-keywords.json")
	if err != nil {
		return nil, fmt.Errorf("read brand-keywords: %w", err)
	}
	var records []BrandKeyword
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal brand-keywords: %w", err)
	}
	return records, nil
}

func (s *Store) SaveBrandKeywords(records []BrandKeyword) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal brand-keywords: %w", err)
	}
	return s.WriteAll("brand-keywords.json", data)
}

// ── BrandForbidden ─────────────────────────────

func (s *Store) GetBrandForbiddens() ([]BrandForbidden, error) {
	data, err := s.ReadAll("brand-forbidden.json")
	if err != nil {
		return nil, fmt.Errorf("read brand-forbidden: %w", err)
	}
	var records []BrandForbidden
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal brand-forbidden: %w", err)
	}
	return records, nil
}

func (s *Store) SaveBrandForbiddens(records []BrandForbidden) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal brand-forbidden: %w", err)
	}
	return s.WriteAll("brand-forbidden.json", data)
}