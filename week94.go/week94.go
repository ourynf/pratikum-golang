package main
import "fmt"

func main() {
  var kendaraan string
  var jam, total, max int

  const tf_mobil int = 5000 //jam pertama
  const tf2_mobil int = 3000 //jam kedua

  const tf_motor int = 2000
  const tf2_motor int = 1000
  fmt.Scanln(&kendaraan, &jam)

  total = 0
  max = 0

  if jam <= 0 {
	fmt.Println(0)
	return //ATAU,cukup satu kondisi benar
  } else if kendaraan == "mobil" {
	max = 50000
	total = tf_mobil + ((jam - 1) * tf2_mobil) //5000+(jam-1)*3000
  } else if kendaraan == "motor" { //DAN,kedua kondisi benar
	max = 25000
	total = tf_motor + ((jam - 1) * tf2_motor)
  }

  if total > max { //supaya pengendara tidak bayar lebih dri tf max
	total = max
  }
  fmt.Print(total) //biaya akhir
}