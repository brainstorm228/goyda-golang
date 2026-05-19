package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scaner := bufio.NewScanner(os.Stdin)
	fmt.Println("Введите команду")
	ok := scaner.Scan()
	if !ok {
		fmt.Println("oshibka")
		return

	}

}
