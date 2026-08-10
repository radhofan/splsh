package manifest

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

const ManifestFilename = "splsh.yaml"

type Manifest struct {
	Tools    map[string]string `yaml:"tools,omitempty"`
	Services map[string]string `yaml:"services,omitempty"`
}

func NewDefaultManifest() *Manifest {
	return &Manifest{
		Tools: map[string]string{
			"node": "24",
		},
	}
}

func Load(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest file: %w", err)
	}

	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("failed to parse manifest file: %w", err)
	}

	if m.Tools == nil {
		m.Tools = make(map[string]string)
	}
	if m.Services == nil {
		m.Services = make(map[string]string)
	}

	return &m, nil
}

func Save(path string, m *Manifest) error {
	data, err := yaml.Marshal(m)
	if err != nil {
		return fmt.Errorf("failed to marshal manifest: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write manifest file: %w", err)
	}

	return nil
}
