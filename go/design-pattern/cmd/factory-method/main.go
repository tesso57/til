package main

import "fmt"

type Product interface {
	Use() string
}

type ProductKind string

const (
	ProductA ProductKind = "A"
	ProductB ProductKind = "B"
	ProductC ProductKind = "C"
)

type A struct{}

func (a *A) Use() string {
	return "Using product A"
}

type B struct{}

func (b *B) Use() string {
	return "Using product B"
}

type C struct{}

func (c *C) Use() string {
	return "Using product C"
}

func NewProduct(kind ProductKind) Product {
	switch kind {
	case ProductA:
		return &A{}
	case ProductB:
		return &B{}
	case ProductC:
		return &C{}
	default:
		return nil
	}
}

func main() {
	fmt.Println("Factory Method Pattern ")
	fmt.Println(NewProduct("A").Use())
	fmt.Println(NewProduct("B").Use())
}
