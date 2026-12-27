package config

type HTTPServer struct {
	Addr string
}

type Config struct {
	Env         string     `yaml:"env" env:"Env" env-required:"true" env-default:"production"`
	StoragePath string     `yaml:"storage_path" env-required:"true"`
	HTTPServer  HTTPServer `yaml:"http_server"`
}
