package basic

import (
	"container/list"
	"fmt"
)

func basic() {
	fmt.Println("Hello world!")
	downloader := "nozomi"
	//выборка
	switch downloader {
	case "nozomi":
		fmt.Println("Выбран загрузчик нозоми")
	}
	//слайсы
	myslice := []string{}
	fmt.Println(myslice)
	myslice = append(myslice, "hi")
	fmt.Println(myslice)
	matrix := [][]int{{1, 2}, {3, 4}}
	fmt.Println(matrix)
	//списки
	check := list.New()
	check.PushBack("apple")
	check.PushBack(10)
	check.PushBack(true)
	result := fmt.Sprint(check)
	fmt.Println(result)
	// класс и метод
	MyDog := Dog{Animal: Animal{Name: "Mylo"}}
	fmt.Println(MyDog.Speak())

	//
	data := [][]int{{1, 2, 3}, {4, 5, 6}}

	// Для Go это "более сложно", потому что нужно пройти по вложенному списку
	for _, sublist := range data {
		for _, item := range sublist {
			fmt.Println(item) // Выводим по одному
		}
	}

	// Чтобы передать в функцию, нужно сначала "развернуть" в плоский срез
	var flat []int
	for _, sublist := range data {
		flat = append(flat, sublist...)
	}
}

type Animal struct {
	Name string
}

type Dog struct {
	Animal // Встраивание (композиция)
}

func (d Dog) Speak() string {
	return d.Name + " says Woof!"
}
