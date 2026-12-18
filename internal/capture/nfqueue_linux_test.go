package capture

import (
	"bytes"
	"errors"
	"ips/internal/logger"
	"strings"
	"testing"

	nfqueue "github.com/florianl/go-nfqueue/v2"
)

type fakeQueue struct {
	packetID uint32
	verdict  int
	err      error
	calls    int
}

func (f *fakeQueue) SetVerdict(id uint32, verdict int) error {
	f.packetID = id
	f.verdict = verdict
	f.calls++

	return f.err
}

func TestProcessPacket(t *testing.T) {

	queue := &fakeQueue{}

	var output bytes.Buffer

	log := logger.New(&output)

	packetID := uint32(123)

	attr := nfqueue.Attribute{
		PacketID: &packetID,
	}

	err := processPacket(queue, log, attr, nil)

	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if queue.calls != 1 {
		t.Fatalf(
			"esperava uma chamada SetVerdict, recebi %d",
			queue.calls,
		)
	}

	if queue.packetID != packetID {
		t.Errorf(
			"PacketID incorreto: esperado %d, recebido %d",
			packetID,
			queue.packetID,
		)
	}

	if queue.verdict != nfqueue.NfAccept {
		t.Errorf(
			"veredito incorreto: esperado NfAccept, recebido %d",
			queue.verdict,
		)
	}

	if !strings.Contains(output.String(), `"veredito":"ACCEPT"`) {
		t.Error("log de aceitação não encontrado")
	}
}

func TestProcessPacketWithoutPacketID(t *testing.T) {

	queue := &fakeQueue{}

	var output bytes.Buffer

	log := logger.New(&output)

	attr := nfqueue.Attribute{}

	err := processPacket(queue, log, attr, nil)

	if err == nil {
		t.Fatal("esperava erro para PacketID ausente")
	}

	if queue.calls != 0 {
		t.Error("SetVerdict não deveria ser executado")
	}
}

func TestProcessPacketVerdictError(t *testing.T) {

	expectedErr := errors.New("falha simulada no Netlink")

	queue := &fakeQueue{
		err: expectedErr,
	}

	var output bytes.Buffer

	log := logger.New(&output)

	packetID := uint32(456)

	attr := nfqueue.Attribute{
		PacketID: &packetID,
	}

	err := processPacket(queue, log, attr, nil)

	if output.Len() != 0 {
		t.Fatal("veredito não aplicado foi registrado como sucesso")
	}
	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"esperava erro original preservado, recebido: %v",
			err,
		)
	}

	if queue.calls != 1 {
		t.Error("SetVerdict deveria ser executado uma vez")
	}
}
