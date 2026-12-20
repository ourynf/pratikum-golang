package main 

import "fmt" 

func main() {      
	var number int      
	for selesai := false; !selesai; {
		fmt.Scan(&number)          
		selesai = number > 0 
	}     
	fmt.Print(number, " adalah bilangan bulat positif")
} 