package main

func main () {
	client := &Client{}

	// print in txt format without adapter
	txtPrinter := &TxtPrinter{}
	client.PrintDocument(txtPrinter, "data.txt")

	// adapt txt -> pdf and print it
	pdfPrinter := &PDFPrinter{}
	adapter := &PDFAdapter{pdfPrinter: pdfPrinter}
	client.PrintDocument(adapter, "updated_data")
}