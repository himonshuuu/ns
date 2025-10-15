package utils

import (
	"github.com/miekg/dns"
)

func DecodePacket(data []byte) (*dns.Msg, error) {
	var msg dns.Msg
	err := msg.Unpack(data)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

func EncodePacket(msg *dns.Msg) ([]byte, error) {
	data, err := msg.Pack()
	if err != nil {
		return nil, err
	}
	return data, nil
}
