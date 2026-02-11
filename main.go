package main

import "fmt"

type Mahasiswa struct {
    ID      int
    Nama    string
    Jurusan string
}

var dataMahasiswa []Mahasiswa
var nextID = 1

func main() {
    for {
        showMenu()

        var pilihan int
        fmt.Print("Pilih menu: ")
        fmt.Scanln(&pilihan)

        switch pilihan {
        case 1:
            tambahMahasiswa()
        case 2:
            lihatMahasiswa()
        case 3:
            fmt.Println("Keluar program.")
            return
        default:
            fmt.Println("Pilihan tidak valid")
        }
    }
}

func showMenu() {
    fmt.Println("\n=== MENU MAHASISWA ===")
    fmt.Println("1. Tambah Mahasiswa")
    fmt.Println("2. Lihat Mahasiswa")
    fmt.Println("3. Keluar")
}

func tambahMahasiswa() {
    var nama, jurusan string

    fmt.Print("Nama: ")
    fmt.Scanln(&nama)

    fmt.Print("Jurusan: ")
    fmt.Scanln(&jurusan)

    mahasiswa := Mahasiswa{
        ID:      nextID,
        Nama:    nama,
        Jurusan: jurusan,
    }

    dataMahasiswa = append(dataMahasiswa, mahasiswa)
    nextID++

    fmt.Println("Mahasiswa berhasil ditambahkan!")
}

func lihatMahasiswa() {
    if len(dataMahasiswa) == 0 {
        fmt.Println("Belum ada data mahasiswa.")
        return
    }

    fmt.Println("\nDaftar Mahasiswa:")
    for _, m := range dataMahasiswa {
        fmt.Printf("ID: %d | Nama: %s | Jurusan: %s\n",
            m.ID, m.Nama, m.Jurusan)
    }
}
