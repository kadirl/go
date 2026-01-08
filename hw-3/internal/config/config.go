package config

type Config struct {
	Server      *ServerConfig `json:"server"`
	PostgreSQL  *Database     `json:"postgresql"`
}

func NewAppConfig() (*Config, error) {
	// Hardcoding this for now.
	cfg := &Config{
		Server: &ServerConfig{
			Addr:    ":8080",
			Name:    "hw3",
			Version: "1.0.0",
			Timeout: "30s",
		},
		PostgreSQL: &Database{
			Host:     "localhost",
			Port:     "5432",
			User:     "macbookair",
			Password: "",
			Database: "go",
		},
	}

	return cfg, nil
}

type ServerConfig struct {
	Addr    string `json:"addr"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Timeout string `json:"timeout"`
}

type Database struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
}

// GetDSN returns the PostgreSQL connection string
func (d *Database) GetDSN() string {
	return "postgres://" + d.User + ":" + d.Password + "@" + d.Host + ":" + d.Port + "/" + d.Database + "?sslmode=disable"
}
