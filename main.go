package main

import (
	"fmt"

	gosayhello "github.com/ilhaaam24/go-say-hello/v2"
	"github.com/ilhaaam24/go-say-hello/v2/diskon"
)

func main() {
	fmt.Println(gosayhello.SayHello(" Ilham"))
	fmt.Println("Rp :",diskon.CalculateDiskon(100000, 10))
}