//go:build ignore

// Generate currency_data.go from a reviewed local ISO 4217 List One XML file.
// Usage: go run scripts/currency-registry.go list-one.xml > currency_data.go
package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
)

type entry struct {
	Code   string `xml:"Ccy"`
	Number string `xml:"CcyNbr"`
	Units  string `xml:"CcyMnrUnts"`
}
type table struct {
	XMLName xml.Name `xml:"ISO_4217"`
	Version string   `xml:"Pblshd,attr"`
	Entries []entry  `xml:"CcyTbl>CcyNtry"`
}

func main() {
	if len(os.Args) != 2 {
		panic("provide a reviewed List One XML file")
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 2<<20))
	if err != nil {
		panic(err)
	}
	var input table
	if err := xml.Unmarshal(data, &input); err != nil {
		panic(err)
	}
	if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(input.Version) {
		panic("invalid publication date")
	}
	codes := map[string]entry{}
	for _, e := range input.Entries {
		if e.Code == "" || e.Code == "XXX" || e.Code == "XTS" {
			continue
		}
		if !regexp.MustCompile(`^[A-Z]{3}$`).MatchString(e.Code) || !regexp.MustCompile(`^[0-9]{3}$`).MatchString(e.Number) {
			panic("invalid code")
		}
		if e.Units != "N.A." && !regexp.MustCompile(`^[0-9]$`).MatchString(e.Units) {
			panic("invalid units")
		}
		if old, ok := codes[e.Code]; ok && old != e {
			panic("conflicting code " + e.Code)
		}
		codes[e.Code] = e
	}
	if len(codes) < 150 || len(codes) > 250 {
		panic("unexpected registry size")
	}
	keys := make([]string, 0, len(codes))
	for k := range codes {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	fmt.Println("// Code generated from reviewed ISO 4217 List One XML; DO NOT EDIT.")
	fmt.Println("package registry")
	fmt.Printf("\nconst CurrencyVersion = %q\n", input.Version)
	fmt.Println("\ntype currencyRecord struct { numeric string; units int }")
	fmt.Println("\nvar currencyTable = map[string]currencyRecord{")
	for _, k := range keys {
		e := codes[k]
		n := -1
		if e.Units != "N.A." {
			n, _ = strconv.Atoi(e.Units)
		}
		fmt.Printf("\t%q: {%q, %d},\n", k, e.Number, n)
	}
	fmt.Println("}")
}
