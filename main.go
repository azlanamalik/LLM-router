package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	firstTime := time.Now()
	fmt.Println("starting initialisation")
	go parseAndSendData("warming the model") //warm up the local model in a different thread so that we can have quicker accesss
	//if we send a data we can warm up the model on local memory and measure time to ensure model is working as intended before client use
	reader := bufio.NewReader(os.Stdin)
	prompt, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal("issue in reading from OS : ", err)
	}
	percievedHardness, err := parseAndSendData(prompt)
	if err != nil {
		log.Fatal("issue in sending data", err)
	}
	fmt.Println("program has been running for: ", time.Since(firstTime))

	switch percievedHardness {
	case 1:
		fmt.Println("we are staying local")
	case 2:
		fmt.Println("OPENAI Instant")
	case 3:
		fmt.Println("OPENAI Medium")
	case 4:
		fmt.Println("OPENAI High")
	case 5:
		fmt.Println("OPENAI Xtra High")
	}
}
