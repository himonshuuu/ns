package dns

import (
	"log"
	"net"

	"github.com/himonshuuu/ns/pkg/utils"
	"github.com/miekg/dns"
)

type DNSHandler struct {
	Conn *net.UDPConn
}

func NewDNSHandler(conn *net.UDPConn) *DNSHandler {
	return &DNSHandler{Conn: conn}
}

var dummyARecords = map[string]string{
	"example.com.": "1.2.3.4",
	"localhost.":   "5.6.7.8",
	"test.local.":  "8.9.1.2",
}

func (h *DNSHandler) Handle() {
	defer h.Conn.Close()
	log.Printf("DNS handler is active")

	buf := make([]byte, 512)
	for {
		n, clientAddr, err := h.Conn.ReadFromUDP(buf)
		if err != nil {
			log.Printf("Error reading from UDP: %v", err)
			continue
		}

		msg, err := utils.DecodePacket(buf[:n])
		if err != nil {
			log.Printf("Error decoding packet: %v", err)
			continue
		}
		log.Printf("Received DNS query: %v", msg)

		log.Printf("Received %d bytes from %s", n, clientAddr)
		response := new(dns.Msg)
		response.SetReply(msg)

		for _, q := range msg.Question {
			if q.Qtype != dns.TypeA || q.Qclass != dns.ClassINET {
				continue
			}
			if ipStr, ok := dummyARecords[q.Name]; ok {
				parsedIP := net.ParseIP(ipStr)
				if parsedIP != nil {
					rr := &dns.A{
						Hdr: dns.RR_Header{
							Name:   q.Name,
							Rrtype: dns.TypeA,
							Class:  dns.ClassINET,
							Ttl:    60,
						},
						A: parsedIP,
					}
					response.Answer = append(response.Answer, rr)
				}
			}
		}

		if len(response.Answer) == 0 {
			response.Rcode = dns.RcodeNameError
		}

		encoded, err := utils.EncodePacket(response)
		if err != nil {
			log.Printf("Error encoding DNS response: %v", err)
			continue
		}

		_, err = h.Conn.WriteToUDP(encoded, clientAddr)
		if err != nil {
			log.Printf("Error writing to UDP: %v", err)
			continue
		}

		log.Printf("Sent %d bytes back to %s", len(encoded), clientAddr)
	}
}
