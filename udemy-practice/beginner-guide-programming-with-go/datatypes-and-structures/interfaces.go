package main

import (
	"fmt"
)

type Car interface {
	Drive()
	Stop()
}

func NewModel(arg string) Car {
	return &Lambo{arg}
}

type Lambo struct {
	LamboModel string
}

type Chevy struct {
	ChevyModel string
}

// Lambo struct implements/follows the "Car" Interface, as it implements both the Interface methods.
func (l *Lambo) Drive() {
	fmt.Println("Lambo on the move")
	fmt.Println(l.LamboModel)
}

func (l *Lambo) Stop() {
	fmt.Println("Stopping Lambo")
}

// Chevy struct  doesn't implements/follows the "Car" Interface
func (c *Chevy) Drive() {
	fmt.Println("Chevy on the move")
	fmt.Println(c.ChevyModel)
}

func main() {
	l := Lambo{"Gallardo"}
	l1 := NewModel("Gallardo")

	c := Chevy{"C369"}

	l.Drive()
	l1.Drive()

	c.Drive()

}

/*
When you call l.Drive(), Go automatically converts l (a value of type Lambo) to a pointer (&l) because the Drive method is defined with a pointer receiver.
When you call l1.Drive(), the method is called directly on the pointer (*Lambo) stored in the Car interface.

l is a struct value, but Go automatically takes its address to call methods with pointer receivers.
l1 is an interface holding a pointer to a Lambo, so it directly calls methods on the pointer.
Both can access the Drive and Stop methods seamlessly due to Go's automatic handling of pointer conversions for method calls.
*/
