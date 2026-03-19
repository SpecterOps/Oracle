package config

import "os"

type ServerConfig struct {
	Listen     string
	MythicCLI  string
	StagingDir string
	MythicDir  string
}

type ClientConfig struct {
	Server  string
	Timeout int
}

func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Listen:     envOr("MYTHICD_LISTEN", ":50051"),
		MythicCLI:  envOr("MYTHICD_MYTHIC_CLI", "mythic-cli"),
		StagingDir: envOr("MYTHICD_STAGING_DIR", "/tmp/mythicd-staging"),
		MythicDir:  envOr("MYTHICD_MYTHIC_DIR", "/opt/Mythic"),
	}
}

func DefaultClientConfig() ClientConfig {
	return ClientConfig{
		Server:  envOr("MYTHICD_SERVER", "localhost:50051"),
		Timeout: 300,
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
