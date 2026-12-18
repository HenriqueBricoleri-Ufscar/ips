package app

import (
	"context"
	"errors"
	"fmt"
	"io"

	"ips/internal/capture"
	"ips/internal/engine"
	"ips/internal/logger"
	"ips/internal/rules"
)

// Run inicializa e controla o ciclo de vida do IPS.
func Run(ctx context.Context, output io.Writer, rulesPath string) error {

	if ctx == nil {
		return errors.New("contexto de execução não pode ser nil")
	}

	if output == nil {
		return errors.New("saída da aplicação não pode ser nil")
	}

	log := logger.New(output)
	log.Info("inicializando IPS", "evento", "inicio")

	// Permite executar os testes com contexto já cancelado,
	// sem precisar abrir uma fila real no kernel.
	if ctx.Err() != nil {
		log.Info("encerramento solicitado", "evento", "fim")
		return nil
	}

	signatures, err := rules.LoadFile(rulesPath)
	if err != nil {
		return fmt.Errorf("carregar assinaturas: %w", err)
	}
	log.Info("assinaturas carregadas", "evento", "regras_carregadas", "quantidade", len(signatures))

	if err := capture.Run(ctx, log, engine.Engine(signatures)); err != nil {
		return fmt.Errorf("erro no componente de captura: %w", err)
	}

	log.Info("encerramento solicitado", "evento", "fim")

	return nil
}
