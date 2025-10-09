package config

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig `koanf:"db"`
}

type DatabaseConfig struct {
	Driver string
	Url    string
}

type ServerConfig struct {
	Port   int
	Host   string
	Secret string
}
