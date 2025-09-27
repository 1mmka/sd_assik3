package main

import "fmt"

type Client struct {}

func (c *Client) PrintDocument(p IPrinter, filename string) {
	fmt.Println("client sends document to print")
	p.PrintTxt(filename)
}