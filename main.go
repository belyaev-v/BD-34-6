package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	args := os.Args
	fmt.Printf("Type of Args = %T\n", args)
	fmt.Println(args[0], args[1])
	file, err := os.Open(args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	r, _ := regexp.Compile(`\d+[-|+]\d+\=\?`)

	f, err := os.OpenFile(args[2], os.O_CREATE|os.O_RDWR, 0777)

	if err != nil {
		log.Fatal(err)
	}

	for scanner.Scan() {

		if r.MatchString(scanner.Text()) {
			str := scanner.Text()
			str = str[0 : len(str)-1]
			result := 0

			if strings.Index(str, "+") > 0 {
				//складываем
				first := str[0:strings.Index(str, "+")]
				second := str[strings.Index(str, "+")+1 : len(str)-1]
				firstDig, err := strconv.Atoi(first)
				if err != nil {
					log.Fatal(err)
				}
				secondDig, err := strconv.Atoi(second)
				if err != nil {
					log.Fatal(err)
				}
				result = firstDig + secondDig
			}
			if strings.Index(str, "-") > 0 {
				first := str[0:strings.Index(str, "-")]
				second := str[strings.Index(str, "-")+1 : len(str)-1]
				firstDig, err := strconv.Atoi(first)
				if err != nil {
					log.Fatal(err)
				}
				secondDig, err := strconv.Atoi(second)
				if err != nil {
					log.Fatal(err)
				}
				result = firstDig - secondDig
			}
			fmt.Println(str + strconv.Itoa(result))
			io.WriteString(f, str+strconv.Itoa(result)+"\n")
		}
		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}
	}
	f.Close()
}
