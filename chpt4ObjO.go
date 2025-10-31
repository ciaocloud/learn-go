package main

import "fmt"

type IntA interface {
	foo()
}

type IntB interface {
	bar()
}

type IntC interface {
	IntA
	IntB
}

func processA(s IntA) {
	fmt.Printf("%T\n", s)
}

type a struct {
	XX int
	YY int
}

type b struct {
	AA string
	XX int
}

type c struct {
	A a
	B b
}

func (varC c) foo() {
	fmt.Println("Foo processing", varC)
}

func (varC c) bar() {
	fmt.Println("Bar processing", varC)
}

type compose struct {
	F1 int
	a
}

func (A a) A() {
	fmt.Println("Function A() for A which is type a")
}

func (B b) A() {
	fmt.Println("Function A() for B which is type b")
}

func main() {
	var iC c = c{a{120, 12}, b{"-12", -12}}
	iC.A.A()
	iC.B.A()

	iComp := compose{123, a{456, 789}}
	fmt.Println(iComp.XX, iComp.YY, iComp.F1)

	iC.bar()
	processA(iC)
}