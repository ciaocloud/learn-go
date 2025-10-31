// +build linux
package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

//func run(cmd_in ...string) {
func parent() {
	fmt.Printf("Running %v from run in process %d as user %d\n", os.Args[2:], os.Getpid(), os.Getuid())
	//fmt.Printf("Running %v from run\n", cmd_in)
	//cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	//Cloneflags only available in Linux
	cmd.SysProcAttr = &syscall.SysProcAttr{
		//Cloneflags: syscall.CLONE_NEWUTS,
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWUSER | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
	}

	if err := cmd.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

func child() {
	fmt.Printf("Running %v from child\n", os.Args[2:])
	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	//cmd := exec.Command(cmd_in[0], cmd_in[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
//
	must(syscall.Sethostname([]byte("my-container")))
	must(syscall.Mount())


	must(cmd.Run())
//
}

// go run main.go run <cmd> <args>
func main() {
	switch os.Args[1] {
	case "run":
		parent()
	case "child":
		child()
	default:
		panic("Unknown command")
	}
}
