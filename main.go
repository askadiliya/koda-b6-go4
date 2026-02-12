package main

import "fmt"

func main() {

	
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("\nTerjadi error:", r)
		}
	}()

	var celsius float64
	var pilihan int
	var n int
	var err error

	fmt.Println("-- konversi suhu --")

	fmt.Print("\nmasukan suhu (c) : ")
	n, err = fmt.Scanln(&celsius)
	if err != nil || n != 1 {
		panic("input suhu harus berupa angka")
	}

	fmt.Println("\npilih target konversi")
	fmt.Println("1. Fahrenheit")
	fmt.Println("2. Reamur")
	fmt.Println("3. Kelvin")

	fmt.Print("\nmasukan pilihan: ")
	n, err = fmt.Scanln(&pilihan)
	if err != nil || n != 1 {
		panic("pilihan harus berupa angka")
	}

	fmt.Println("\nHasil konversi suhu")

	switch pilihan {
	case 1:
		fahrenheit := (celsius*9/5 + 32)
		fmt.Printf("Celsius ke Fahrenheit: %.2f°F\n", fahrenheit)

	case 2:
		reamur := celsius * 4 / 5
		fmt.Printf("Celsius ke Reamur: %.2f°R\n", reamur)

	case 3:
		kelvin := celsius + 273.15
		fmt.Printf("Celsius ke Kelvin: %.2fK\n", kelvin)

	default:
		panic("error, pilihan tidak ada")
	}
}
