package main 

import "fmt"  

func main() {     
	var a int     
	var b int     
	fmt.Scan(&a, &b)     
	switch (a + b) % 4  {     
	case 0:         
		fmt.Println("Hasil dari", a, "+", b, "% 4 adalah", (a + b) % 4)         
		fmt.Println("Operasi: Penjumlahan")         
		fmt.Println("Hasil:", a, "+", b, "=", a+b)     
	case 1:         
		fmt.Println("Hasil dari", a, "+", b, "% 4 adalah", (a + b) % 4)         
		fmt.Println("Operasi: Pengurangan")         
		fmt.Println("Hasil:", a, "-", b, "=", a-b)     
	case 2:         
		fmt.Println("Hasil dari", a, "+", b, "% 4 adalah", (a + b) % 4)         
		fmt.Println("Operasi: Perkalian")         
		fmt.Println("Hasil:", a, "*", b, "=", a*b)    
	case 3: 
		   fmt.Println("Hasil dari", a, "+", b, "% 4 adalah", (a + b) % 4)         
		   fmt.Println("Operasi: Pembagian")         
		   if b != 0 {             
			fmt.Println("Hasil:", a, "/", b, "=", a/b)         
		} else {             
				fmt.Println("Error: Pembagi tidak boleh nol.")         
			}     
			default:         
			fmt.Println("Error: Pilihan tidak valid.")     
			} 
		} 