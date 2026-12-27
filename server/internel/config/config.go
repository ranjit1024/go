package config

type HTTPServer struct {
	Addr string
}

type Config struct {
	Env         string `env:string`
	StoragePath string
	HTTPServer  HTTPServer
}
