package main

import "fmt"
type Mahasiswa struct {
    Nama string
    Umur int
}

func (m *Mahasiswa) UbahNamaBaru(nama string) {
    m.Nama = nama
}

func main() {
    mhs := Mahasiswa{Nama: "fardan", Umur: 22}
    mhs.UbahNamaBaru("fardans")
    fmt.Println(mhs.Nama) // Output: Santi
}