package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/miekg/dns"
)

type result struct {
	IpAddress string
	HostName  string
}

type empty struct{}

func lookupA(fqdn, serverAddr string) ([]string, error) {
	var m dns.Msg
	var ips []string
	m.SetQuestion(fqdn, dns.TypeA)
	in, err := dns.Exchange(&m, serverAddr)
	if err != nil {
		panic(err)
	}

	if len(in.Answer) < 1 {
		panic(err)
	}

	for _, ans := range in.Answer {
		if a, ok := ans.(*dns.A); ok {
			ips = append(ips, a.A.String())
		}
	}

	return ips, nil
}

func lookupCNAME(fqdn, serverAddr string) ([]string, error) {
	var m dns.Msg
	var fqdns []string
	m.SetQuestion(fqdn, dns.TypeCNAME)
	in, err := dns.Exchange(&m, serverAddr)
	if err != nil {
		panic(err)
	}

	if len(in.Answer) < 1 {
		panic(err)
	}

	for _, ans := range in.Answer {
		if a, ok := ans.(*dns.A); ok {
			fqdns = append(fqdns, a.A.String())
		}
	}

	return fqdns, nil
}

func lookup(fqdn, serverAddr string) []result {
	var results []result
	var cfqdns = fqdn
	for {
		cnames, err := lookupCNAME(cfqdns, serverAddr)
		if err == nil && len(cnames) > 0 {
			cfqdns = cnames[0]
			continue
		}
		ips, err := lookupA(cfqdns, serverAddr)
		if err != nil {
			break
		}
		for _, ip := range ips {
			results = append(results, result{ip, fqdn})
		}
		break
	}

	return results
}

func worker(trancker chan empty, fqdns chan string, gather chan []result, serverAddr string) {
	for fqdn := range fqdns {
		results := lookup(fqdn, serverAddr)
		if len(results) > 0 {
			gather <- results
		}
	}

	var e empty
	trancker <- e
}

func main() {
	var (
		flDomain      = flag.String("domain", "", "The domain to performguessing against.")
		flWordlist    = flag.String("wordlist", "", "The wordlist to use for guessing.")
		flWorkerCount = flag.Int("c", 100, "The amount of workers to use.")
		flServerAddr  = flag.String("server", "8.8.8.8:53", "The DNS serverto use.")
	)
	flag.Parse()

	if *flDomain == "" || *flWordlist == "" {
		fmt.Println("-domain and -wordlist is empty")
		os.Exit(1)
	}

	var results []result

	fqdns := make(chan string, *flWorkerCount)
	gather := make(chan []result)
	tracker := make(chan empty)

	fh, err := os.Open(*flWordlist)
	if err != nil {
		panic(err)
	}
	defer fh.Close()

	scanner := bufio.Scanner(fh)

	for i := 0; i < *flWorkerCount; i++ {
		go worker(tracker, fqdns, gather, *flServerAddr)
	}

	go func() {
		for r := range gather {
			results = append(results, i)
		}
		var e empty
		tracker <- e
	}()

	for scanner.Scan() {
		fqdns <- fmt.Sprintf("%s.%s", scanner.Text(), *flDomain)
	}

	close(fqdns)

	for i := 0; i < *flWorkerCount; i++ {
		<-tracker
	}
	close(gather)
	<-tracker

	w := tabwriter.NewWriter(os.Stdout, 0, 8, ' ', 0)
	for _, r := range results {
		fmt.Fprintf(w, "%s\t%s\n", r.IpAddress, r.HostName)
	}
	w.Flush()
}
