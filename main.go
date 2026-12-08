package main

import "fmt"

type User struct {
	Nama string
	Umur int
}

func main() {
	// 1. Pada Struct (paling terlihat perbedaannya)
	u := User{Nama: "LIFZ", Umur: 26}
	fmt.Println("=== 1. PADA STRUCT ===")
	fmt.Printf("%%v  : %v\n", u)
	fmt.Printf("%%+v : %+v\n", u)
	fmt.Printf("%%#v : %#v\n", u)
	fmt.Printf("%%T  : %T\n", u)

	// // 2. Pada Slice
	// buah := []string{"Apel", "Jeruk"}
	// fmt.Println("\n=== 2. PADA SLICE ===")
	// fmt.Printf("%%v  : %v\n", buah)
	// fmt.Printf("%%+v : %+v\n", buah)
	// fmt.Printf("%%#v : %#v\n", buah)
	// fmt.Printf("%%T  : %T\n", buah)

	// // 3. Pada Map
	// skor := map[string]int{"Budi": 90, "Siti": 95}
	// fmt.Println("\n=== 3. PADA MAP ===")
	// fmt.Printf("%%v  : %v\n", skor)
	// fmt.Printf("%%+v : %+v\n", skor)
	// fmt.Printf("%%#v : %#v\n", skor)
	// fmt.Printf("%%T  : %T\n", skor)

	// // 4. Pada Tipe Dasar (String & Integer)
	// teks := "Golang"
	// angka := 42
	// fmt.Println("\n=== 4. PADA TIPE DASAR ===")
	// fmt.Printf("%%v  : %v | %v\n", teks, angka)
	// fmt.Printf("%%#v : %#v | %#v\n", teks, angka)
	// fmt.Printf("%%T  : %T | %T\n", teks, angka)
}
