package decoder

import (
	"net"
	"testing"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

func makePacket(t *testing.T, payload []byte) []byte {
	t.Helper()
	ip := &layers.IPv4{
		Version: 4, TTL: 64, Protocol: layers.IPProtocolTCP,
		SrcIP: net.IPv4(10, 73, 1, 10), DstIP: net.IPv4(10, 73, 2, 10),
	}
	tcp := &layers.TCP{SrcPort: 43210, DstPort: 80, Seq: 1, Ack: 1, SYN: true}
	if err := tcp.SetNetworkLayerForChecksum(ip); err != nil {
		t.Fatal(err)
	}
	buffer := gopacket.NewSerializeBuffer()
	err := gopacket.SerializeLayers(
		buffer,
		gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true},
		ip, tcp, gopacket.Payload(payload),
	)
	if err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestDecodeHTTPRequest(t *testing.T) {
	data := makePacket(t, []byte("GET /search?q=ips HTTP/1.1\r\nHost: example.test\r\n\r\n"))
	got, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got.SourceIP != "10.73.1.10" || got.DestinationIP != "10.73.2.10" {
		t.Fatalf("IPs incorretos: %+v", got)
	}
	if got.SourcePort != 43210 || got.DestinationPort != 80 {
		t.Fatalf("portas incorretas: %+v", got)
	}
	if got.Method != "GET" || got.URI != "/search?q=ips" {
		t.Fatalf("requisição HTTP incorreta: %+v", got)
	}
}

func TestDecodeNonHTTPAndIncompletePayload(t *testing.T) {
	for _, payload := range [][]byte{nil, []byte("dados incompletos"), []byte("not HTTP\r\n\r\n")} {
		got, err := Decode(makePacket(t, payload))
		if err != nil {
			t.Fatalf("Decode() error para payload %q: %v", payload, err)
		}
		if got.DestinationPort != 80 || got.Method != "" || got.URI != "" {
			t.Fatalf("resultado inesperado para payload %q: %+v", payload, got)
		}
	}
}

func TestDecodeRejectsInvalidPackets(t *testing.T) {
	for _, data := range [][]byte{nil, {0x45, 0x00, 0x00}} {
		if _, err := Decode(data); err == nil {
			t.Fatalf("Decode(%v) deveria retornar erro", data)
		}
	}
}
