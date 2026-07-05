package main
import "fmt"

type Employee struct { // like a class
	  FirstName string
	  LastName  string
	  Age int
}


func main() {
 
	emp := Employee{
		FirstName: "John",
		LastName:  "Doe",
		Age:       30,
	}

	fmt.Println("Employee Details:")
	fmt.Println("First Name:", emp.FirstName)
	fmt.Println("Last Name:", emp.LastName)
	fmt.Println("Age:", emp.Age)
}