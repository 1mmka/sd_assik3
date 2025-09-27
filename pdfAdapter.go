package main

import "fmt"

type PDFAdapter struct {
	pdfPrinter *PDFPrinter
}

func (a *PDFAdapter) PrintTxt(filename string) {
	fmt.Println("Adapter converts TXT file to PDF")
	a.pdfPrinter.PrintPDF(filename + ".pdf")
}