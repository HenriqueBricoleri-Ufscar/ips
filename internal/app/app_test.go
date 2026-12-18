package app

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRunStopsWhenContextIsCanceled(t *testing.T) {

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var output bytes.Buffer

	err := Run(ctx, &output, "")

	if err != nil {
		t.Fatalf("Run retornou erro inesperado: %v", err)
	}

	logOutput := output.String()

	if !strings.Contains(logOutput, "inicializando IPS") {
		t.Error("mensagem de inicialização não encontrada")
	}

	if !strings.Contains(logOutput, "encerramento solicitado") {
		t.Error("mensagem de encerramento não encontrada")
	}
}

func TestRunRejectsNilContext(t *testing.T) {

	var output bytes.Buffer

	err := Run(nil, &output, "")

	if err == nil {
		t.Fatal("esperava erro para contexto nil")
	}
}

func TestRunRejectsNilOutput(t *testing.T) {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := Run(ctx, nil, "")

	if err == nil {
		t.Fatal("esperava erro para saída nil")
	}
}
