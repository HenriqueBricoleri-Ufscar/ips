package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"ips/internal/app"
	"ips/internal/logger"
)

const version = "0.1.0-dev"

func main() {
	if err := run(); err != nil {
		logger.New(os.Stderr).Error("falha no IPS", "evento", "erro", "erro", err.Error())
		os.Exit(1)
	}
}

func run() error {
	showVersion := flag.Bool(
		"version",
		false,
		"exibe a versão do IPS",
	)

	rulesPath := flag.String("rules", "lab/rules.yaml", "arquivo YAML de assinaturas")
	flag.Parse()

	if *showVersion {
		fmt.Printf("go-ips version %s\n", version)
		return nil
	}

	// Cria um contexto cancelado ao receber SIGINT ou SIGTERM.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	return app.Run(ctx, os.Stdout, *rulesPath)
}
