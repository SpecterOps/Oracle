package main

import (
	"flag"
	"log"

	"mythicd/internal/config"
	"mythicd/internal/server"
)

func main() {
	cfg := config.DefaultServerConfig()

	flag.StringVar(&cfg.Listen, "listen", cfg.Listen, "listen address (env: MYTHICD_LISTEN)")
	flag.StringVar(&cfg.MythicCLI, "mythic-cli", cfg.MythicCLI, "path to mythic-cli binary (env: MYTHICD_MYTHIC_CLI)")
	flag.StringVar(&cfg.StagingDir, "staging-dir", cfg.StagingDir, "upload staging directory (env: MYTHICD_STAGING_DIR)")
	flag.StringVar(&cfg.MythicDir, "mythic-dir", cfg.MythicDir, "mythic working directory (env: MYTHICD_MYTHIC_DIR)")
	flag.Parse()

	if err := server.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
