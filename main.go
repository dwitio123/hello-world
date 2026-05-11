/*
A.9.3. Deklarasi Variabel Tanpa Tipe Data
*/

package main

import "fmt"

func main() {
	var firstName = "Ahmad"
	lastName := "Tio"
	lastName = "Jokowi"

	fmt.Printf("halo %s %s!\n", firstName, lastName)

	var first, second, third string
	first, second, third = "satu", "dua", "tiga"
	var fourth, fifth, sixth string = "empat", "lima", "enam"
}