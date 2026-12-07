package configs

type Logger struct {
	Level    string `yaml:"level"`
	Path     string `yaml:"path"`
	Filename string `yaml:"filename"`
}
