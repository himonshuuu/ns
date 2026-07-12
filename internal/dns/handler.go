package dns

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"os"

	"github.com/himonshuuu/ns/internal/resolver"
	"github.com/himonshuuu/ns/internal/storage"
	"github.com/miekg/dns"
)

type Handler struct {
	records  *storage.RecordStore
	cache    *storage.Cache
	resolver *resolver.Resolver
	db       *storage.DB
	verbose  bool
}

func NewHandler(db *storage.DB, verbose bool) *Handler {
	return &Handler{
		records:  storage.NewRecordStore(db),
		cache:    storage.NewCache(db),
		resolver: resolver.New(defaultRoots(), 5, 12, verbose),
		db:       db,
		verbose:  verbose,
	}
}

func defaultRoots() []string {
	return []string{
		"198.41.0.4:53",
		"170.247.170.2:53",
		"192.33.4.12:53",
		"199.7.91.13:53",
		"192.203.230.10:53",
		"192.5.5.241:53",
		"192.112.36.4:53",
		"162.159.36.1:53",
		"192.58.128.30:53",
		"193.0.14.129:53",
		"199.7.83.42:53",
		"202.12.27.33:53",
	}
}

func (h *Handler) ServeDNS(w dns.ResponseWriter, req *dns.Msg) {
	q := req.Question[0]
	cacheKey := cacheKeyFor(q)

	if cached, err := h.cache.Get(cacheKey); err == nil && cached != nil {
		var reply dns.Msg
		if err := reply.Unpack(cached); err == nil {
			reply.Id = req.Id
			w.WriteMsg(&reply)
			if h.verbose {
				slog.Info("cached response", "name", q.Name, "type", dns.TypeToString[q.Qtype])
			}
			return
		}
	}

	rtype := storage.RecordType(dns.TypeToString[q.Qtype])
	if rec, ok, _ := h.records.Get("", q.Name, rtype); ok {
		reply := new(dns.Msg)
		reply.SetReply(req)
		rr := buildRR(rec)
		if rr != nil {
			reply.Answer = append(reply.Answer, rr)
		}
		w.WriteMsg(reply)
		if h.verbose {
			slog.Info("authoritative answer", "name", q.Name, "type", rec.Type)
		}
		return
	}

	reply, err := h.resolver.Resolve(req)
	if err != nil {
		slog.Warn("resolution failed", "name", q.Name, "error", err)
		reply = new(dns.Msg)
		reply.SetReply(req)
		reply.Rcode = dns.RcodeServerFailure
		w.WriteMsg(reply)
		return
	}
	reply.Id = req.Id

	if raw, err := reply.Pack(); err == nil {
		minTTL := extractMinTTL(reply)
		if minTTL == 0 {
			minTTL = 60
		}
		h.cache.Set(cacheKey, raw, minTTL)
	}

	w.WriteMsg(reply)
	if h.verbose {
		slog.Info("recursive answer",
			"name", q.Name,
			"type", dns.TypeToString[q.Qtype],
			"answers", len(reply.Answer),
		)
	}
}

func cacheKeyFor(q dns.Question) string {
	return fmt.Sprintf("%s:%d", q.Name, q.Qtype)
}

func buildRR(rec storage.Record) dns.RR {
	hdr := dns.RR_Header{
		Name:   rec.Name,
		Rrtype: typeFromString(string(rec.Type)),
		Class:  dns.ClassINET,
		Ttl:    rec.TTL,
	}
	switch rec.Type {
	case storage.TypeA:
		return &dns.A{Hdr: hdr, A: net.ParseIP(rec.Data)}
	case storage.TypeAAAA:
		return &dns.AAAA{Hdr: hdr, AAAA: net.ParseIP(rec.Data)}
	case storage.TypeCNAME:
		return &dns.CNAME{Hdr: hdr, Target: rec.Data}
	case storage.TypeNS:
		return &dns.NS{Hdr: hdr, Ns: rec.Data}
	case storage.TypeMX:
		return &dns.MX{Hdr: hdr, Mx: rec.Data}
	case storage.TypeTXT:
		return &dns.TXT{Hdr: hdr, Txt: []string{rec.Data}}
	case storage.TypeSOA:
		return &dns.SOA{Hdr: hdr, Ns: rec.Data}
	default:
		return nil
	}
}

func typeFromString(s string) uint16 {
	switch s {
	case "A":
		return dns.TypeA
	case "AAAA":
		return dns.TypeAAAA
	case "CNAME":
		return dns.TypeCNAME
	case "MX":
		return dns.TypeMX
	case "NS":
		return dns.TypeNS
	case "TXT":
		return dns.TypeTXT
	case "SOA":
		return dns.TypeSOA
	default:
		return dns.TypeNone
	}
}

func extractMinTTL(msg *dns.Msg) uint32 {
	var min uint32 = 1<<32 - 1
	for _, rr := range msg.Answer {
		if rr.Header().Ttl < min {
			min = rr.Header().Ttl
		}
	}
	for _, rr := range msg.Ns {
		if rr.Header().Ttl < min {
			min = rr.Header().Ttl
		}
	}
	if min == 1<<32-1 {
		return 60
	}
	return min
}

func LoadZones(db *storage.DB, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var records []storage.Record
	if err := json.Unmarshal(data, &records); err != nil {
		return err
	}
	rs := storage.NewRecordStore(db)
	for _, rec := range records {
		if err := rs.Put(rec); err != nil {
			return fmt.Errorf("store %s %s: %w", rec.Name, rec.Type, err)
		}
		slog.Info("loaded record", "name", rec.Name, "type", rec.Type, "data", rec.Data)
	}
	return nil
}
