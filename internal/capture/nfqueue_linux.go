package capture

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"syscall"
	"time"

	nfqueue "github.com/florianl/go-nfqueue/v2"
	"ips/internal/decoder"
	"ips/internal/engine"
	"ips/internal/logger"
)

const QueueNumber uint16 = 10

const (
	maxPacketLength uint32 = 0xFFFF
	maxQueueLength  uint32 = 1024
)

// verdictSetter representa a operação de emissão
// de veredito que precisamos do NFQUEUE.
type verdictSetter interface {
	SetVerdict(id uint32, verdict int) error
}

func processPacket(
	queue verdictSetter,
	log *slog.Logger,
	attr nfqueue.Attribute,
	inspector engine.Engine,
) error {

	if attr.PacketID == nil {
		return errors.New("atributo PacketID ausente no pacote NFQUEUE")
	}

	packetID := *attr.PacketID

	var decoded decoder.Packet
	var decodeErr error
	if attr.Payload != nil {
		decoded, decodeErr = decoder.Decode(*attr.Payload)
	}

	decision := inspector.Inspect(decoded)
	verdict, label := nfqueue.NfAccept, "ACCEPT"
	if decision.Drop {
		verdict, label = nfqueue.NfDrop, "DROP"
	}

	if err := queue.SetVerdict(packetID, verdict); err != nil {
		return fmt.Errorf(
			"falha ao aplicar %s ao pacote %d: %w", label,
			packetID,
			err,
		)
	}

	logger.Packet(log, packetID, decoded, decision, decodeErr)
	return nil
}

// Run abre a fila NFQUEUE e permanece ativa até
// o contexto ser cancelado ou ocorrer uma falha fatal.
func Run(ctx context.Context, log *slog.Logger, inspector engine.Engine) (runErr error) {

	if ctx == nil {
		return errors.New("contexto NFQUEUE não pode ser nil")
	}

	if log == nil {
		return errors.New("saída NFQUEUE não pode ser nil")
	}

	if err := ctx.Err(); err != nil {
		return nil
	}

	log = log.With("fila", QueueNumber)

	config := nfqueue.Config{
		NfQueue:      QueueNumber,
		MaxPacketLen: maxPacketLength,
		MaxQueueLen:  maxQueueLength,
		Copymode:     nfqueue.NfQnlCopyPacket,
		AfFamily:     uint8(syscall.AF_INET),
		WriteTimeout: time.Second,
	}

	queue, err := nfqueue.Open(&config)
	if err != nil {
		return fmt.Errorf(
			"não foi possível abrir NFQUEUE %d: %w",
			QueueNumber,
			err,
		)
	}

	defer func() {
		if err := queue.Close(); err != nil {
			runErr = errors.Join(
				runErr,
				fmt.Errorf("erro ao fechar NFQUEUE: %w", err),
			)
		}
	}()

	// Recebe erros fatais provenientes dos callbacks.
	fatalErrors := make(chan error, 1)

	reportFatal := func(err error) {
		select {
		case fatalErrors <- err:
		default:
		}
	}

	// Callback executado para cada pacote recebido.
	packetHandler := func(attr nfqueue.Attribute) int {

		if err := processPacket(queue, log, attr, inspector); err != nil {
			reportFatal(err)
			return 1
		}

		return 0
	}

	// Callback utilizado em erros de recebimento Netlink.
	errorHandler := func(receiveErr error) int {

		err := fmt.Errorf(
			"erro ao receber pacote da NFQUEUE: %w",
			receiveErr,
		)

		reportFatal(err)

		// Valor diferente de zero interrompe o recebimento.
		return 1
	}

	if err := queue.RegisterWithErrorFunc(
		ctx,
		packetHandler,
		errorHandler,
	); err != nil {

		return fmt.Errorf(
			"falha ao registrar callback NFQUEUE: %w",
			err,
		)
	}

	log.Info("NFQUEUE pronta", "evento", "fila_pronta")

	select {

	case <-ctx.Done():

		log.Info("encerramento da captura solicitado", "evento", "fim_captura")
		return nil

	case err := <-fatalErrors:

		return err
	}
}
