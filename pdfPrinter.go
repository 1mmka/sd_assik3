package main

import "fmt"

type PDFPrinter struct {}

func (p *PDFPrinter) PrintPDF(filename string) {
	fmt.Printf("Printing PDF file: %s\n", filename)
}