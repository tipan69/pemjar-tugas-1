package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ===== Struct =====
type Product struct {
	ID    int
	Name  string
	Price float64
}

type CartItem struct {
	ProductName string
	Quantity    int
	Subtotal    float64
}

// ===== Variabel Global =====
var products []Product
var cart []CartItem
var productCounter int = 1

// ===== Fungsi Produk =====
func AddProduct(name string, price float64) {
	product := Product{ID: productCounter, Name: name, Price: price}
	products = append(products, product)
	productCounter++
	fmt.Println("Produk berhasil ditambahkan!")
}

func ListProducts() {
	if len(products) == 0 {
		fmt.Println("Belum ada produk.")
		return
	}
	fmt.Println("=== Daftar Produk ===")
	for _, p := range products {
		fmt.Printf("%d. %s - Rp%.2f\n", p.ID, p.Name, p.Price)
	}
}

func GetProductByID(id int) *Product {
	for i, p := range products {
		if p.ID == id {
			return &products[i]
		}
	}
	return nil
}

// ===== Fungsi Transaksi =====
func AddToCart(productName string, price float64, qty int) {
	subtotal := price * float64(qty)
	item := CartItem{ProductName: productName, Quantity: qty, Subtotal: subtotal}
	cart = append(cart, item)
	fmt.Println("Produk ditambahkan ke keranjang!")
}

func ShowCart() {
	if len(cart) == 0 {
		fmt.Println("Keranjang kosong.")
		return
	}
	fmt.Println("=== Keranjang Belanja ===")
	total := 0.0
	for _, item := range cart {
		fmt.Printf("%s x%d - Rp%.2f\n", item.ProductName, item.Quantity, item.Subtotal)
		total += item.Subtotal
	}
	fmt.Printf("Total: Rp%.2f\n", total)
}

// ===== Main Program =====
func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Aplikasi Kasir Sederhana ===")
		fmt.Println("1. Tambah Produk")
		fmt.Println("2. Lihat Daftar Produk")
		fmt.Println("3. Tambah ke Keranjang")
		fmt.Println("4. Lihat Keranjang")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			fmt.Print("Nama produk: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)

			fmt.Print("Harga produk: ")
			priceStr, _ := reader.ReadString('\n')
			price, _ := strconv.ParseFloat(strings.TrimSpace(priceStr), 64)

			AddProduct(name, price)

		case "2":
			ListProducts()

		case "3":
			ListProducts()
			if len(products) == 0 {
				break
			}
			fmt.Print("Masukkan ID produk: ")
			idStr, _ := reader.ReadString('\n')
			id, _ := strconv.Atoi(strings.TrimSpace(idStr))

			product := GetProductByID(id)
			if product == nil {
				fmt.Println("Produk tidak ditemukan.")
				break
			}

			fmt.Print("Jumlah beli: ")
			qtyStr, _ := reader.ReadString('\n')
			qty, _ := strconv.Atoi(strings.TrimSpace(qtyStr))

			AddToCart(product.Name, product.Price, qty)

		case "4":
			ShowCart()

		case "0":
			fmt.Println("Keluar...")
			return

		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
