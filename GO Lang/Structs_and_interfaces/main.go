package main

import "fmt"


//Structs
type Person struct{
	Name string
	Age int
	is_male bool
}

//Interface
type Greeter interface{
	Greet()
	// UpdateAge() check this using comment and uncomment it
}

func (p Person) Greet(){  //this is a method which struct is used
	fmt.Println("Welcome ",p.Name)
}

func (p *Person) UpdateAge(Age int){ //here star is the pointer that point towards the updating data
	p.Age = Age
	fmt.Println("Updated Struct is ",p)
}

// func main(){
// 	p := Person{"Kalim",22,true}
// 	fmt.Println("Person Struct :",p)
// 	p.Greet()
// 	p.UpdateAge(34)

// 	var g Greeter = Person{"Dhoni",43,true}
// 	fmt.Println("This is the interface example :",g)
// }

/* Interface is the control of methods ena na ipo evlo method naama declare panirukom oru interface ku antha ella
methodyaum create panirukanum and then define panirukanum athukaga tha interface use aaguthu */


//Polymorphism --> one interface with multiple structs

type Animal interface{
	Speak() string
}

type Dog struct{}
type Cat struct{}
type Lion struct{}

func(Dog) Speak() string{
	return "Woofh..."
}

func(Cat) Speak() string{
	return "mue..."
}

func(Lion) Speak() string{
	return "Og....."
}

// func main(){
// 	animals := []Animal{Dog{},Cat{},Lion{}}

// 	for _,v := range animals{
// 		fmt.Println(v.Speak())
// 	}
// }

//Examples

type Vehicle interface{
	Drive() string
}

type Car struct{
	Name string
	No int
}

type Bike struct{
	Name string
}

func (c *Car) Drive() string{
	return c.Name
}

func (b *Bike) Drive() string{
	return b.Name
}

func main(){
	var car Vehicle = &Car{"Alto",22} //here &car we used because in Drive() we taken a pointer *Car
	var bike Vehicle = &Bike{"RX100"}
	fmt.Println(car.Drive(),bike.Drive())
}