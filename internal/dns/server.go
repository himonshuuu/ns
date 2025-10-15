package dns

import (
	"log"
	"net"
)

type DNSServer struct {
	Addr string
	Conn *net.UDPConn
}

func NewServer(addr string) (*DNSServer, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		return nil, err
	}
	return &DNSServer{
		Addr: addr,
		Conn: conn,
	}, nil
}

func (s *DNSServer) Start() {
	defer s.Conn.Close()
	log.Printf("DNS server is listening on %s", s.Addr)

	buf := make([]byte, 512)
	for {
		n, clientAddr, err := s.Conn.ReadFromUDP(buf)
		if err != nil {
			log.Printf("Error reading from UDP: %v", err)
			continue
		}

		log.Printf("Received %d bytes from %s", n, clientAddr)

		_, err = s.Conn.WriteToUDP(buf[:n], clientAddr)
		if err != nil {
			log.Printf("Error writing to UDP: %v", err)
			continue
		}

		log.Printf("Sent %d bytes back to %s", n, clientAddr)
	}
}
