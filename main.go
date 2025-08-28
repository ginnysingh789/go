// By the end of this phase, your CLI DNS checker can:

// Take domain input from os.Args.

// Ask a real DNS resolver for different record types.

// Print all answers to the console.

// Handle network errors gracefully.

package main

import (
	"fmt"
	"os"

	"github.com/miekg/dns"
)

func main() {
	//First take input from termianl

	recordTypes := []uint16{dns.TypeA, dns.TypeAAAA, dns.TypeMX, dns.TypeCNAME, dns.TypeNS, dns.TypeTXT}
	if len(os.Args) < 2 {
		fmt.Println("Enter the Domain name ")
		os.Exit(1)
	}
	//Cretate a messagef
	for _, rt := range recordTypes {
		m := new(dns.Msg)
		//Write a query for it

		m.SetQuestion(dns.Fqdn(os.Args[1]), rt)
		//MAtch
		r, err := dns.Exchange(m, "8.8.8.8:53")
		if err != nil {
			fmt.Println(err)
			return
		}
		if len(r.Answer) == 0 {
			fmt.Println("No record for the ", dns.TypeToString[rt])

		}
		for _, ans := range r.Answer {
			fmt.Println(ans)
		}

	}
}
