package main

import "fmt"

type TxtPrinter struct {}

func (t *TxtPrinter) PrintTxt(filename string) {
	fmt.Printf("Printing TXT file: %s\n", filename)
}