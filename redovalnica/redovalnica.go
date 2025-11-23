// Paket redovalnica vsebuje funkcionalnosti za upravljanje z redovalnico študentov.
package redovalnica

import (
	"fmt"
)

// Student predstavlja študenta z imenom, priimkom in seznamom ocen.
type Student struct {
	Ime     string
	Priimek string
	Ocene   []int
}

// StOcen predstavlja najmanjše število ocen potrebnih za pozitivno oceno.
var StOcen int = 6

// MaxOcena predstavlja najvišjo možno oceno.
var MaxOcena int = 10

// MinOcena predstavlja najnižjo možno oceno.
var MinOcena int = 1

// DodajOceno doda oceno študentu z dano vpisno številko v redovalnico.
func DodajOceno(studenti map[string]Student, vpisnaStevilka string, ocena int) {
	if ocena < MinOcena || ocena > MaxOcena {
		fmt.Printf("Dodajana ocena: '%d' ni na intervalu [%d, %d]\n", ocena, MinOcena, MaxOcena)
		return
	}

	if student, obstaja := studenti[vpisnaStevilka]; !obstaja {
		fmt.Printf("Študent z vpisno številko: '%s' ne obstaja.\n", vpisnaStevilka)
		return
	} else {
		student.Ocene = append(student.Ocene, ocena)
		studenti[vpisnaStevilka] = student
	}
}

// povprecje izračuna povprečje ocen študenta z dano vpisno številko.
func povprecje(studenti map[string]Student, vpisnaStevilka string) float64 {
	if student, obstaja := studenti[vpisnaStevilka]; !obstaja {
		fmt.Printf("Študent z vpisno številko: '%s' ne obstaja.\n", vpisnaStevilka)
		return -1.0
	} else {
		if len(student.Ocene) < StOcen {
			return 0.0
		}
		sum := 0
		for _, ocena := range student.Ocene {
			sum += ocena
		}
		avg := float64(sum) / float64(len(student.Ocene))
		return avg
	}
}

// IzpisVsehOcen izpiše vse ocene vseh študentov v redovalnici.
func IzpisVsehOcen(studenti map[string]Student) {
	fmt.Println("REDOVALNICA:")
	for vpisnaStevilka, student := range studenti {
		fmt.Printf("%s - %s %s: %v\n", vpisnaStevilka, student.Ime, student.Priimek, student.Ocene)
	}
}

// IzpisKoncniUspeh izpiše končni uspeh vseh študentov v redovalnici.
func IzpisKoncniUspeh(studenti map[string]Student) {
	normalisedMax := float64(MaxOcena - MinOcena + 1)
	pass := float64(0.6)*normalisedMax + float64(MinOcena-1)
	excellent := float64(0.9)*normalisedMax + float64(MinOcena-1)
	for vpisnaStevilka, student := range studenti {
		avg := povprecje(studenti, vpisnaStevilka)
		info := fmt.Sprintf("%s %s: povprečna ocena %0.2f", student.Ime, student.Priimek, avg)
		switch {
		case avg < pass:
			fmt.Printf("%s -> Neuspešen študent\n", info)
		case avg >= pass && avg < excellent:
			fmt.Printf("%s -> Povprečen študent\n", info)
		case avg >= excellent:
			fmt.Printf("%s -> Odličen študent!\n", info)
		}
	}
}
