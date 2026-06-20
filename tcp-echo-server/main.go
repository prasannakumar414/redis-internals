package main

import "flag"

func setupFlags() Config {
	host := flag.String("host", "127.0.0.1", "host ip")
	port := flag.Int("port", 5150, "port to connect")
	return Config{
		Host: *host,
		Port: *port,
	}
}

func main() {
	config := setupFlags()
	server := NewServer(&config)
	server.RunSyncTCPServer()
}
