package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/bcw117/late-rimiter/redis"
	"github.com/bcw117/late-rimiter/services/tokenbucket"
)

func main() {
	fmt.Println("Late Rimiter Running!")

	client := redisSerivce.InitalizeClient()
	defer client.Close()

	reader := bufio.NewReader(os.Stdin)
	context := context.Background()

	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("--init: Initalize/reset bucket")
	fmt.Println("--fetch: Get current state of bucket")
	fmt.Println("--request: Simulate sending a request related to bucket")
	fmt.Println("--exit: Exit program")
	fmt.Println("")

	for {

		input, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("Issue reading input, program terminating")
			return
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		switch input {
		case "init":
			tokenbucket.InitalizeBucket("temp", 50, client, context)
		case "fetch":
			val := tokenbucket.FetchBucket("temp", client, context)
			fmt.Println(val)
		case "refill":
			tokenbucket.RefillBucket("temp", 5, 50, client, context)
		case "request":
			tokenbucket.CheckBucket("temp", client, context)
		case "exit":
			return
		}
	}
}
