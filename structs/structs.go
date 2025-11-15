package structs

import "fmt"

// User demonstrates a simple struct with methods.
type User struct {
	Name string
	Age  int
}

// Greet is a method on User (value receiver)
func (u User) Greet() string {
	return fmt.Sprintf("Hello, I'm %s and I'm %d", u.Name, u.Age)
}

// IncrementAge is a method with pointer receiver to mutate the struct
func (u *User) IncrementAge() {
	u.Age++
}

// Runner shows usage and compares to Python classes
func Run() {
	u := User{Name: "Alice", Age: 30}
	fmt.Println(u.Greet())
	u.IncrementAge()
	fmt.Println("after increment:", u.Age)

	// Interfaces: any type implementing `Stringer` can be used here
	var s fmt.Stringer = u
	fmt.Println("stringer:", s.String())
}

// Ensure User implements fmt.Stringer
func (u User) String() string {
	return u.Greet()
}
