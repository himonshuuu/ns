package resolver

import (
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"net"
	"time"

	"github.com/miekg/dns"
)

var errNoServers = errors.New("no nameservers available")

type Resolver struct {
	rootServers []string
	client      *dns.Client
	maxDepth    int
	verbose     bool
}

func New(rootServers []string, timeoutSec int, maxDepth int, verbose bool) *Resolver {
	return &Resolver{
		rootServers: rootServers,
		client: &dns.Client{
			Net:            "udp",
			ReadTimeout:    time.Duration(timeoutSec) * time.Second,
			WriteTimeout:   time.Duration(timeoutSec) * time.Second,
			UDPSize:        4096,
		},
		maxDepth: maxDepth,
		verbose:  verbose,
	}
}

func (r *Resolver) Resolve(query *dns.Msg) (*dns.Msg, error) {
	if len(query.Question) == 0 {
		return nil, errors.New("empty question")
	}
	q := query.Question[0]
	msg, err := r.resolveIterative(q.Name, q.Qtype)
	if err != nil {
		return nil, err
	}
	if msg == nil {
		return nil, errors.New("resolution returned nil")
	}
	return msg, nil
}

func (r *Resolver) resolveIterative(name string, qtype uint16) (*dns.Msg, error) {
	servers := make([]string, len(r.rootServers))
	copy(servers, r.rootServers)
	seen := make(map[string]bool)

	for depth := 0; depth < r.maxDepth; depth++ {
		if len(servers) == 0 {
			return nil, errNoServers
		}
		idx := rand.Intn(len(servers))
		server := servers[idx]
		host, port, err := net.SplitHostPort(server)
		if err != nil {
			host = server
			port = "53"
		}
		addr := net.JoinHostPort(host, port)

		msg := new(dns.Msg)
		msg.SetQuestion(name, qtype)
		msg.SetEdns0(4096, false)
		msg.RecursionDesired = false

		reply, _, err := r.client.Exchange(msg, addr)
		if err != nil {
			if r.verbose {
				slog.Debug("exchange error", "server", addr, "error", err)
			}
			servers = remove(servers, idx)
			continue
		}

		if r.verbose {
			slog.Debug("response",
				"server", addr,
				"depth", depth,
				"rcode", dns.RcodeToString[reply.Rcode],
				"answer", len(reply.Answer),
				"ns", len(reply.Ns),
				"extra", len(reply.Extra),
			)
		}

		referral := containsNS(reply)

		switch {
		case reply.Rcode == dns.RcodeNameError || reply.Rcode == dns.RcodeSuccess:
			if len(reply.Answer) > 0 || reply.Rcode == dns.RcodeNameError {
				return reply, nil
			}
			if !referral {
				return reply, nil
			}

		case reply.Rcode == dns.RcodeRefused:
			servers = remove(servers, idx)
			continue
		}

		if !referral {
			if reply.Rcode == dns.RcodeSuccess && len(reply.Answer) == 0 {
				return reply, nil
			}
			servers = remove(servers, idx)
			continue
		}

		nextServers := extractNameservers(reply)
		if len(nextServers) == 0 {
			servers = remove(servers, idx)
			continue
		}

		filtered := nextServers[:0]
		for _, s := range nextServers {
			k := addrKey(s)
			if !seen[k] {
				seen[k] = true
				filtered = append(filtered, s)
			}
		}
		if len(filtered) == 0 {
			return nil, fmt.Errorf("loop detected at depth %d", depth)
		}

		servers = filtered
	}

	return nil, fmt.Errorf("max depth %d exceeded", r.maxDepth)
}

func containsNS(reply *dns.Msg) bool {
	for _, rr := range reply.Ns {
		if _, ok := rr.(*dns.NS); ok {
			return true
		}
	}
	return false
}

func extractNameservers(reply *dns.Msg) []string {
	nsNames := make(map[string]bool)
	for _, rr := range reply.Ns {
		if ns, ok := rr.(*dns.NS); ok {
			nsNames[ns.Ns] = true
		}
	}
	glue := make(map[string]string)
	for _, rr := range reply.Extra {
		switch v := rr.(type) {
		case *dns.A:
			glue[v.Hdr.Name+"4"] = v.A.String() + ":53"
		case *dns.AAAA:
			glue[v.Hdr.Name+"6"] = net.JoinHostPort(v.AAAA.String(), "53")
		}
	}
	var out []string
	seen := make(map[string]bool)
	for name := range nsNames {
		for _, suffix := range []string{"4", "6"} {
			if ip, ok := glue[name+suffix]; ok && !seen[ip] {
				seen[ip] = true
				out = append(out, ip)
			}
		}
	}
	if len(out) > 0 {
		return out
	}
	for name := range nsNames {
		ips, err := net.LookupIP(name)
		if err != nil {
			continue
		}
		for _, ip := range ips {
			if ip == nil {
				continue
			}
			addr := net.JoinHostPort(ip.String(), "53")
			if !seen[addr] {
				seen[addr] = true
				out = append(out, addr)
			}
		}
	}
	return out
}

func remove(ss []string, i int) []string {
	ss[i] = ss[len(ss)-1]
	return ss[:len(ss)-1]
}

func addrKey(s string) string {
	host, _, err := net.SplitHostPort(s)
	if err != nil {
		return s
	}
	return host
}
