package memory

import (
	"encoding/json"
	"os"
	"path/filepath"

	"helix/internal/domain"
)

type Store struct {
	Path string
	Data domain.ResolutionMemory
}

func New(path string) (*Store, error) {
	s := &Store{
		Path: path,
		Data: domain.ResolutionMemory{
			Resolutions: make(map[string]map[string]domain.Resolution),
		},
	}
	if err := s.Load(); err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	return s, nil
}

func (s *Store) Load() error {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &s.Data)
}

func (s *Store) Save() error {
	data, err := json.MarshalIndent(s.Data, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(s.Path, data, 0644)
}

func (s *Store) GetResolution(file, variable string) (domain.Resolution, bool) {
	if vars, ok := s.Data.Resolutions[file]; ok {
		if res, ok := vars[variable]; ok {
			return res, true
		}
	}
	return domain.Resolution{}, false
}

func (s *Store) SetResolution(file, variable string, res domain.Resolution) {
	if s.Data.Resolutions == nil {
		s.Data.Resolutions = make(map[string]map[string]domain.Resolution)
	}
	if _, ok := s.Data.Resolutions[file]; !ok {
		s.Data.Resolutions[file] = make(map[string]domain.Resolution)
	}
	s.Data.Resolutions[file][variable] = res
}

