// Package decoder extrai os campos IPv4, TCP e HTTP usados pelo IPS.
package decoder

import (
	"bufio"
	"bytes"
	"fmt"
	"net/http"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// Packet contém os campos de rede e, quando houver uma requisição HTTP
// completa no segmento, seu método e URI.
type Packet struct {
	SourceIP        string
	DestinationIP   string
	SourcePort      uint16
	DestinationPort uint16
	Method          string
	URI             string
}

// Decode interpreta um pacote IPv4/TCP. Segmentos que ainda não contêm uma
// requisição HTTP completa retornam os campos de rede sem erro.
func Decode(data []byte) (Packet, error) {
	decoded := gopacket.NewPacket(data, layers.LayerTypeIPv4, gopacket.DecodeOptions{NoCopy: true})
	if errLayer := decoded.ErrorLayer(); errLayer != nil {
		return Packet{}, fmt.Errorf("pacote IPv4 inválido: %w", errLayer.Error())
	}

	ipLayer := decoded.Layer(layers.LayerTypeIPv4)
	if ipLayer == nil {
		return Packet{}, fmt.Errorf("pacote não contém IPv4")
	}
	tcpLayer := decoded.Layer(layers.LayerTypeTCP)
	if tcpLayer == nil {
		return Packet{}, fmt.Errorf("pacote IPv4 não contém TCP")
	}

	ip := ipLayer.(*layers.IPv4)
	tcp := tcpLayer.(*layers.TCP)
	packet := Packet{
		SourceIP:        ip.SrcIP.String(),
		DestinationIP:   ip.DstIP.String(),
		SourcePort:      uint16(tcp.SrcPort),
		DestinationPort: uint16(tcp.DstPort),
	}

	if len(tcp.Payload) == 0 {
		return packet, nil
	}

	request, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(tcp.Payload)))
	if err != nil {
		// Dados parciais são comuns quando a mensagem HTTP atravessa mais de
		// um segmento TCP. A remontagem do fluxo não faz parte desta etapa.
		return packet, nil
	}
	defer request.Body.Close()

	packet.Method = request.Method
	packet.URI = request.RequestURI
	return packet, nil
}
