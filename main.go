package main

import (
	"flag"
	"fmt"
	"http/server/geo"
)

func main() {
	fmt.Println("New Project")

	city := flag.String("city", "", "City of user")
	// format := flag.String("format", "1", "Format of output result")

	flag.Parse()

	geoData, err := geo.GetMyLocation(*city)
	if err != nil {
		fmt.Println(err.Error())
	}

	fmt.Println(geoData)

}
