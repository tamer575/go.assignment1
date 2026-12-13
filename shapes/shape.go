package shape

import (
	"bufio"
	"fmt"
	"math"
	"strings"
)

type Shape interface {
	Perimeter() float64
	Area() float64
}
type Rectangle struct{ Length, Width float64 }
type Circle struct{ Radius float64 }
type Square struct{ Length float64 }
type Triangle struct{ A, B, C float64 }

func (r Rectangle) Area() float64      { return r.Length * r.Width }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Length + r.Width) }
func (c Circle) Area() float64         { return 3.14 * c.Radius * c.Radius }
func (c Circle) Perimeter() float64    { return 2 * 3.14 * c.Radius }
func (s Square) Area() float64         { return s.Length * s.Length }
func (s Square) Perimeter() float64    { return 4 * s.Length }
func (t Triangle) Area() float64 {
	s := (t.A + t.B + t.C) / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}
func (t Triangle) Perimeter() float64 { return t.A + t.B + t.C }

func read(sc *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	sc.Scan()
	return strings.TrimSpace(sc.Text())
}

func Run(sc *bufio.Scanner) {
	for {
		fmt.Println("\n--- Shape ---\n1. Rectangle\n2. Circle \n3. Square \n4. Triangle \n0. Back")
		var s Shape

		switch read(sc, "Choose: ") {
		case "1":
			length := read(sc, "Length: ")
			width := read(sc, "Width: ")
			s = Rectangle{Length: parseFloat(length), Width: parseFloat(width)}
			rectangle := s.(Rectangle)
			fmt.Printf("Area: %.2f, Perimeter: %.2f\n", rectangle.Area(), rectangle.Perimeter())
		case "2":
			radius := read(sc, "Radius: ")
			s = Circle{Radius: parseFloat(radius)}
			circle := s.(Circle)
			fmt.Printf("Area: %.2f, Perimeter: %.2f\n", circle.Area(), circle.Perimeter())
		case "3":
			length := read(sc, "Length: ")
			s = Square{Length: parseFloat(length)}
			square := s.(Square)
			fmt.Printf("Area: %.2f, Perimeter: %.2f\n", square.Area(), square.Perimeter())
		case "4":
			a := read(sc, "Side A: ")
			b := read(sc, "Side B: ")
			c := read(sc, "Side C: ")
			s = Triangle{A: parseFloat(a), B: parseFloat(b), C: parseFloat(c)}
			triangle := s.(Triangle)
			fmt.Printf("Area: %.2f, Perimeter: %.2f\n", triangle.Area(), triangle.Perimeter())
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}
