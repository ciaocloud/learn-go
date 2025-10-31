package main

import (
	"fmt"
	"os"
	"os/exec"
)

func run(cmd_name string, args ...string) {
	command := exec.Command(cmd_name, args...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	err := command.Run()
	if err != nil {
		fmt.Println(err)
		//var exitErr *exec.ExitError
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode := exitErr.ExitCode()
			fmt.Println("Exit Error:", exitCode)
			os.Exit(exitCode)
			return
		}
		os.Exit(1)
	}
}

// Usage: your_docker.sh run <image> <command> <arg1> <arg2> ...
func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment this block to pass the first stage!
	//
	command_name := os.Args[3]

	args := os.Args[4:len(os.Args)]

	run(command_name, args...)

	//cmd := exec.Command(command, args...)
	//cmd.Stdin = os.Stdin
	//cmd.Stdout = os.Stdout
	//cmd.Stderr = os.Stderr
	//
	//output, err := cmd.Output()
	//if err != nil {
	//	fmt.Printf("Err: %v", err)
	//	os.Exit(1)
	//}
	//
	//fmt.Println(string(output))
}
