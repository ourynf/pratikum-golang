package main  

import "fmt"  

func main() {    
	 var kata string     
	 var pengulangan int     
	 fmt.Scan(&kata, &pengulangan)     
	 counter := 0     
	 for done := false; !done; {         
		fmt.Println(kata)         
		counter++         
		done = (counter >= pengulangan)     
		} 
	} 