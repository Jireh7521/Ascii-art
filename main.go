package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
        fmt.Println("Usage: go run . [string] [banner]")
        return
    }

    input := os.Args[1]

    bannername := "standard"
    if len(os.Args) == 3 {
        bannername = os.Args[2]
    }

    banner, err := LoadBanner(bannername + ".txt")
    if err != nil {
        fmt.Println(err)
		return
	}

	output := GenerateArt(input, banner)

	fmt.Print(output)
}
