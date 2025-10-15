package main

import (
	"log"
	"net"

	dnsinternal "github.com/himonshuuu/ns/internal/dns"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp", ":53")
	if err != nil {
		log.Fatalf("Error resolving UDP address: %v", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatalf("Error listening on UDP port 53: %v", err)
	}
	handler := dnsinternal.NewDNSHandler(conn)
	log.Println("DNS server is listening on port 53")
	handler.Handle()
}
