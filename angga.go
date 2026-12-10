package main

import "fmt"

func main() {

	var suhu float64
	var pilihan int
	fmt.Println("=== konvert suhu ===")
	fmt.Println("1. Celcius ke Fahrenheit")
	fmt.Println("2. Celcius ke Kelvin")
	fmt.Println("3. Fahrenheit ke Celcius")
	fmt.Println("4. Fahrenheit ke Kelvin")
	fmt.Print("Pilihan (1/2/3/4): ")
	fmt.Scan(&pilihan)
	fmt.Print("Masukkan suhu: ")
	fmt.Scan(&suhu)
	switch pilihan {
	case 1:
		hasil := (suhu * 9 / 5) + 32
		fmt.Println("Hasil Fahrenheit:", hasil)
	case 2:
		hasil := suhu + 273.15
		fmt.Println("Hasil Kelvin:", hasil)
	case 3:
		hasil := (suhu - 32) * 5 / 9
		fmt.Println("Hasil Celsius:", hasil)
	case 4:
		hasil := (suhu-32)*5/9 + 273.15
		fmt.Println("Hasil Kelvin:", hasil)
	default:
		fmt.Println("Pilihan tidak tersedia!")
	}

}
