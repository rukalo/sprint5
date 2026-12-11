package personaldata

import "fmt"

type Personal struct {
	Name   string
	Weight float64
	Height float64
}

func (p Personal) Print() {
	fmt.Printf(`Имя: %s
		Вес: %.1f
		Рост: %.1f
		`, p.Name, p.Weight, p.Height)
}
