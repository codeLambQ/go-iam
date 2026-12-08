package configs

type Server struct {
	Port int    `yaml:"port"`
	Env  string `yaml:"env"`
}
