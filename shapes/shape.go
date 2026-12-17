package shapes

import (
	"bufio"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct{ Width, Height float64 }
type Circle struct{ Radius float64 }
type Square struct{ Side float64 }
type Triangle struct{ SideA, SideB, SideC float64 }

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

func (s Square) Area() float64      { return s.Side * s.Side }
func (s Square) Perimeter() float64 { return 4 * s.Side }

func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	return math.Sqrt(p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC))
}
func (t Triangle) Perimeter() float64 { return t.SideA + t.SideB + t.SideC }

func shapeName(s Shape) string {
	switch s.(type) {
	case Rectangle:
		return "Rectangle"
	case Circle:
		return "Circle"
	case Square:
		return "Square"
	case Triangle:
		return "Triangle"
	default:
		return "Unknown"
	}
}

func printShapes(list []Shape) {
	for _, s := range list {
		fmt.Printf("%-10s area: %6.2f  perimeter: %6.2f\n", shapeName(s), s.Area(), s.Perimeter())
	}
}

func read(sc *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	if !sc.Scan() {
		return ""
	}
	return strings.TrimSpace(sc.Text())
}

func readFloat(sc *bufio.Scanner, prompt string) (float64, bool) {
	f, err := strconv.ParseFloat(read(sc, prompt), 64)
	if err != nil || f <= 0 {
		fmt.Println("Error: enter a positive number")
		return 0, false
	}
	return f, true
}

func Run(sc *bufio.Scanner) {
	list := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	for {
		fmt.Println("\n=== Shapes ===")
		fmt.Println("1. Show all shapes  2. Add rectangle  3. Add circle  4. Add square  5. Add triangle  0. Back")
		switch read(sc, "> ") {
		case "1":
			printShapes(list)
		case "2":
			w, ok1 := readFloat(sc, "Width: ")
			h, ok2 := readFloat(sc, "Height: ")
			if ok1 && ok2 {
				list = append(list, Rectangle{Width: w, Height: h})
				fmt.Println("Shape added.")
			}
		case "3":
			if r, ok := readFloat(sc, "Radius: "); ok {
				list = append(list, Circle{Radius: r})
				fmt.Println("Shape added.")
			}
		case "4":
			if s, ok := readFloat(sc, "Side: "); ok {
				list = append(list, Square{Side: s})
				fmt.Println("Shape added.")
			}
		case "5":
			a, ok1 := readFloat(sc, "Side A: ")
			b, ok2 := readFloat(sc, "Side B: ")
			c, ok3 := readFloat(sc, "Side C: ")
			if !(ok1 && ok2 && ok3) {
				continue
			}
			if a+b <= c || a+c <= b || b+c <= a {
				fmt.Println("Error: these sides do not form a triangle")
				continue
			}
			list = append(list, Triangle{SideA: a, SideB: b, SideC: c})
			fmt.Println("Shape added.")
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
