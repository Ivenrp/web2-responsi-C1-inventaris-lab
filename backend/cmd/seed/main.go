// Seeder: tanpa flag = buat 1 akun admin lewat prompt.
// Dengan --demo = isi data contoh (akun, kategori, barang, peminjaman). Aman diulang.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"inventaris-lab/internal/config"
	"inventaris-lab/internal/model"
)

func main() {
	demo := flag.Bool("demo", false, "isi data contoh")
	flag.Parse()

	cfg := config.Load()
	db := config.ConnectDB(cfg)
	config.Migrate(db)

	if *demo {
		seedDemo(db)
		return
	}
	seedAdmin(db)
}

func seedAdmin(db *gorm.DB) {
	reader := bufio.NewReader(os.Stdin)
	ask := func(label string) string {
		fmt.Print(label)
		v, _ := reader.ReadString('\n')
		return strings.TrimSpace(v)
	}
	nama, email, password := ask("Nama admin: "), ask("Email admin: "), ask("Password admin (min 6 karakter): ")
	if nama == "" || email == "" || len(password) < 6 {
		log.Fatal("Input tidak valid: nama/email tidak boleh kosong, password minimal 6 karakter")
	}
	var existing model.User
	if err := db.Where("email = ?", email).First(&existing).Error; err == nil {
		log.Fatalf("Email %s sudah terdaftar", email)
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Gagal hash password: %v", err)
	}
	admin := model.User{Nama: nama, Email: email, Password: string(hashed), Role: model.RoleAdmin}
	if err := db.Create(&admin).Error; err != nil {
		log.Fatalf("Gagal membuat admin: %v", err)
	}
	fmt.Printf("Admin berhasil dibuat: %s (%s)\n", admin.Nama, admin.Email)
}

type brg struct {
	Kode, Nama, Kat string
	Stok            int
	Kondisi         string
}

type pnj struct {
	Kode, Email, Keperluan, Status string
	Jumlah, HariLalu               int
}

func seedDemo(db *gorm.DB) {
	pw := os.Getenv("SEED_PASSWORD")
	if pw == "" {
		pw = "password123"
	}
	hashed, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)

	users := []model.User{
		{Nama: "Admin Lab", Email: "admin@unsoed.ac.id", Role: model.RoleAdmin},
		{Nama: "Rizky Pratama", Email: "mahasiswa@unsoed.ac.id", Role: model.RoleMahasiswa},
		{Nama: "Salsabila Putri", Email: "salsabila@unsoed.ac.id", Role: model.RoleMahasiswa},
		{Nama: "Dimas Anggara", Email: "dimas@unsoed.ac.id", Role: model.RoleMahasiswa},
	}
	uid := map[string]uint{}
	for _, u := range users {
		u.Password = string(hashed)
		db.Where("email = ?", u.Email).FirstOrCreate(&u)
		uid[u.Email] = u.ID
	}

	kid := map[string]uint{}
	for _, n := range []string{"Mikrokontroler & IoT", "Elektronik Dasar", "Alat Ukur", "Jaringan", "Kabel & Konektor", "Perkakas", "Komputer & Periferal", "Perlengkapan Lab"} {
		k := model.Kategori{Nama: n}
		db.Where("nama = ?", n).FirstOrCreate(&k)
		kid[n] = k.ID
	}

	items := []brg{
		{"MCU-001", "ESP32 DevKit V1", "Mikrokontroler & IoT", 15, "baik"},
		{"MCU-002", "ESP32-S Mini", "Mikrokontroler & IoT", 8, "baik"},
		{"MCU-003", "Arduino Uno R3", "Mikrokontroler & IoT", 12, "baik"},
		{"MCU-004", "Raspberry Pi 4 Model B 4GB", "Mikrokontroler & IoT", 4, "baik"},
		{"MCU-005", "NodeMCU ESP8266", "Mikrokontroler & IoT", 10, "rusak ringan"},
		{"SNS-001", "Sensor Ultrasonik HC-SR04", "Elektronik Dasar", 25, "baik"},
		{"SNS-002", "Sensor Suhu DHT22", "Elektronik Dasar", 18, "baik"},
		{"SNS-003", "OLED I2C 0.96 inch", "Elektronik Dasar", 14, "baik"},
		{"ELK-001", "Breadboard 830 Titik", "Elektronik Dasar", 30, "baik"},
		{"ELK-002", "Motor Stepper NEMA 17", "Elektronik Dasar", 6, "baik"},
		{"ELK-003", "Servo SG90", "Elektronik Dasar", 20, "rusak ringan"},
		{"UKR-001", "Multimeter Digital", "Alat Ukur", 10, "baik"},
		{"UKR-002", "Osiloskop Digital 2 Channel", "Alat Ukur", 3, "baik"},
		{"UKR-003", "Power Supply DC 30V 5A", "Alat Ukur", 5, "baik"},
		{"UKR-004", "Logic Analyzer 8 Channel", "Alat Ukur", 4, "rusak ringan"},
		{"NET-001", "Router TP-Link Archer C6", "Jaringan", 6, "baik"},
		{"NET-002", "Switch 8 Port Gigabit", "Jaringan", 5, "baik"},
		{"NET-003", "Crimping Tool RJ45", "Jaringan", 8, "baik"},
		{"NET-004", "LAN Tester", "Jaringan", 6, "rusak berat"},
		{"KBL-001", "Kabel Jumper Male-Female (40 pcs)", "Kabel & Konektor", 40, "baik"},
		{"KBL-002", "Kabel USB Micro", "Kabel & Konektor", 22, "baik"},
		{"KBL-003", "Kabel UTP Cat6 (roll 5 m)", "Kabel & Konektor", 12, "baik"},
		{"PKK-001", "Solder Station 60W", "Perkakas", 7, "baik"},
		{"PKK-002", "Obeng Presisi Set", "Perkakas", 9, "baik"},
		{"PKK-003", "Tang Potong & Tang Lancip", "Perkakas", 8, "rusak ringan"},
		{"KMP-001", "Laptop Praktikum Lenovo", "Komputer & Periferal", 10, "baik"},
		{"KMP-002", "Monitor 21 inch", "Komputer & Periferal", 6, "baik"},
		{"KMP-003", "Keyboard & Mouse USB", "Komputer & Periferal", 12, "baik"},
		{"LAB-001", "Kacamata Safety", "Perlengkapan Lab", 20, "baik"},
		{"LAB-002", "Anti-Static Wrist Strap", "Perlengkapan Lab", 15, "baik"},
	}
	for _, it := range items {
		b := model.Barang{Nama: it.Nama, KodeBarang: it.Kode, Stok: it.Stok, Kondisi: it.Kondisi, KategoriID: kid[it.Kat]}
		db.Where("kode_barang = ?", it.Kode).FirstOrCreate(&b)
	}

	var n int64
	db.Model(&model.Peminjaman{}).Count(&n)
	if n == 0 {
		loans := []pnj{
			{"MCU-001", "mahasiswa@unsoed.ac.id", "Proyek akhir Sistem Digital", "diajukan", 2, 0},
			{"SNS-001", "mahasiswa@unsoed.ac.id", "Praktikum sensor jarak", "disetujui", 3, 2},
			{"UKR-001", "salsabila@unsoed.ac.id", "Pengukuran rangkaian dasar elektronika", "disetujui", 1, 3},
			{"MCU-004", "dimas@unsoed.ac.id", "Eksperimen server MQTT lokal", "diajukan", 1, 1},
			{"NET-001", "salsabila@unsoed.ac.id", "Praktikum konfigurasi jaringan", "dikembalikan", 1, 14},
			{"ELK-002", "dimas@unsoed.ac.id", "Prototipe lift otomatis Smart Warehouse", "disetujui", 2, 5},
			{"UKR-002", "mahasiswa@unsoed.ac.id", "Analisis sinyal PWM", "ditolak", 1, 9},
			{"KBL-001", "salsabila@unsoed.ac.id", "Perakitan rangkaian IoT", "dikembalikan", 2, 20},
			{"MCU-003", "dimas@unsoed.ac.id", "Latihan pemrograman embedded", "dikembalikan", 2, 30},
			{"PKK-001", "mahasiswa@unsoed.ac.id", "Menyolder PCB proyek kelompok", "diajukan", 1, 0},
		}
		for _, l := range loans {
			var b model.Barang
			if err := db.Where("kode_barang = ?", l.Kode).First(&b).Error; err != nil {
				continue
			}
			p := model.Peminjaman{
				BarangID: b.ID, UserID: uid[l.Email], Jumlah: l.Jumlah, Keperluan: l.Keperluan,
				Status: l.Status, TanggalPinjam: time.Now().AddDate(0, 0, -l.HariLalu),
			}
			if l.Status == model.StatusDikembalikan {
				t := p.TanggalPinjam.AddDate(0, 0, 3)
				p.TanggalKembali = &t
			}
			db.Create(&p)
			if l.Status == model.StatusDisetujui { // stok berkurang selama masih dipinjam
				db.Model(&model.Barang{}).Where("id = ?", b.ID).Update("stok", gorm.Expr("stok - ?", l.Jumlah))
			}
		}
	}

	fmt.Println("Data contoh siap. Login dengan password:", pw)
	fmt.Println("  admin     : admin@unsoed.ac.id")
	fmt.Println("  mahasiswa : mahasiswa@unsoed.ac.id, salsabila@unsoed.ac.id, dimas@unsoed.ac.id")
}
