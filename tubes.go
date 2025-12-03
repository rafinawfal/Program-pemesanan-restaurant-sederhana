package main

import "fmt"

func main() {
	var pilihan, ngoreng, mgoreng, kgoreng, esj, est, esa string
	var a, b, c, d, e, f, totalharga, Nasi, Mie, Kwetiaw, EsAlpukat, EsJeruk, EsTeh int
	Nasi = 0
	Mie = 0
	Kwetiaw = 0
	EsJeruk = 0
	EsTeh = 0
	EsAlpukat = 0
	// Nama Makanan & Minnuman
	ngoreng = "Nasi Goreng"
	mgoreng = "Mie Goreng"
	kgoreng = "Kwetiaw Goreng"
	esj = "Es Jeruk"
	est = "Es Teh"
	esa = "Es Alpukat"
	// Harga Makanan
	// Harga Nasi Goreng
	a = 30000
	// Harga Mie Goreng
	b = 25000
	// Harga Kwetiaw Goreng
	c = 35000
	// Harga Minuman
	// Harga Es Teh
	d = 10000
	// Harga Es Jeruk
	e = 15000
	// Harga Es Alpukat
	f = 18000
	// Total Harga Pesanan
	totalharga = 0

	// Daftar Menu
	fmt.Println()
	fmt.Println("Selamat Datang di Restoran Raja Iblis!")
	fmt.Println("============================================================")
	fmt.Println("Makanan :")
	fmt.Println("a. Nasi Goreng     b. Mie Goreng   c. Kwetiaw Goreng ")
	fmt.Println("30.000             25.000          35.000")
	fmt.Println("Minuman :")
	fmt.Println("d. Es Teh manis    e. Es Jeruk     f. Es Alpukat ")
	fmt.Println("10.000             15.000          18.000")
	fmt.Println("============================================================")
	fmt.Print("Silahkan pilih menu yang anda inginkan : a/b/c/d/e/f : ")
	fmt.Println()
	// Pesan Makanan
	for pilihan != "udah" && pilihan != "Udah" {
		fmt.Scanln(&pilihan)
		if pilihan == "a" {
			fmt.Println(ngoreng, " : ", a)
			Nasi += 1
			totalharga += a
		} else if pilihan == "b" {
			fmt.Println(mgoreng, " : ", b)
			Mie += 1
			totalharga += b
		} else if pilihan == "c" {
			fmt.Println(kgoreng, " : ", c)
			Kwetiaw += 1
			totalharga += c
		} else if pilihan == "d" {
			fmt.Println(est, " :", d)
			EsTeh += 1
			totalharga += d
		} else if pilihan == "e" {
			fmt.Println(esj, " :", e)
			EsJeruk += 1
			totalharga += e
		} else if pilihan == "f" {
			fmt.Println(esa, " :", f)
			EsAlpukat += 1
			totalharga += f
		}
		// Jika belum selesai memesan
		if pilihan != "udah" && pilihan != "Udah" {
			fmt.Println("Mau pesan apa lagi? (Ketik 'udah' untuk selesai memesan.)")
			fmt.Print("Pesan: ")
		}
	}
	// Hasil Dari Jumlah Pemesanan
	Hasiln := Nasi * a
	Hasilm := Mie * b
	Hasilk := Kwetiaw * c
	Hasilt := EsTeh * d
	Hasilj := EsJeruk * e
	Hasila := EsAlpukat * f
	fmt.Println()
	fmt.Println("----------------------------------------------")
	fmt.Println("|             Restoran Raja Iblis            |")
	fmt.Println("|            MALL AINCRAD LANTAI 3           |")
	fmt.Println("|============================================|")
	if Nasi != 0 {
		fmt.Println("|", ngoreng, "x", Nasi, "       = ", "Rp.", Hasiln, "       |")
	}
	if Mie != 0 {
		fmt.Println("|", mgoreng, "x", Mie, "        = ", "Rp.", Hasilm, "       |")
	}
	if Kwetiaw != 0 {
		fmt.Println("|", kgoreng, "x", Kwetiaw, "    = ", "Rp.", Hasilk, "       |")
	}
	if EsTeh != 0 {
		fmt.Println("|", est, "x", EsTeh, "            = ", "Rp.", Hasilt, "       |")
	}
	if EsJeruk != 0 {
		fmt.Println("|", esj, "x", EsJeruk, "          = ", "Rp.", Hasilj, "       |")
	}
	if EsAlpukat != 0 {
		fmt.Println("|", esa, "x", EsAlpukat, "        = ", "Rp.", Hasila, "       |")
	}
	fmt.Println("|                          ------------------|")
	fmt.Println("|            Total Harga :  Rp.", totalharga, "      |")
	fmt.Println("|                                            |")
	fmt.Println("|                 Terimakasih                |")
	fmt.Println("|             atas kunjungan anda            |")
	fmt.Println("|============================================|")
	fmt.Println("|          Jika ada kekurangan dalam         |")
	fmt.Println("|                pelayanan kami              |")
	fmt.Println("|             Hubungi 081295513314           |")
	fmt.Println("----------------------------------------------")
}
