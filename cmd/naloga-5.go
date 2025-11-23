package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/benjamin102014/redovalnica-go/redovalnica"
	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:  "Redovalnica",
		Usage: "Upravljanje z ocenami študentov",
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:  "stOcen",
				Usage: "Najmanjše število ocen potrebnih za pozitivno oceno",
				Value: 6,
			},
			&cli.IntFlag{
				Name:  "maxOcena",
				Usage: "Najvišja možna ocena",
				Value: 10,
			},
			&cli.IntFlag{
				Name:  "minOcena",
				Usage: "Najnižja možna ocena",
				Value: 1,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			stOcen := cmd.Int("stOcen")
			maxOcena := cmd.Int("maxOcena")
			minOcena := cmd.Int("minOcena")

			redovalnica.StOcen = stOcen
			redovalnica.MaxOcena = maxOcena
			redovalnica.MinOcena = minOcena

			return runRedovalnica()
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

func runRedovalnica() error {
	studenti := map[string]redovalnica.Student{
		"63210001": {Ime: "Ana", Priimek: "Novak", Ocene: []int{10, 9, 8}},
		"63210002": {Ime: "Boris", Priimek: "Kralj", Ocene: []int{6, 7, 5, 8}},
		"63210003": {Ime: "Janez", Priimek: "Novak", Ocene: []int{4, 5, 3, 5}},
	}

	fmt.Println("Prvotno stanje radovalnice:")
	redovalnica.IzpisVsehOcen(studenti)

	fmt.Println("---------------------------------")

	fmt.Println("Dodamo oceno 8, 10, 10 Ani Novak")
	redovalnica.DodajOceno(studenti, "63210001", 8)
	redovalnica.DodajOceno(studenti, "63210001", 10)
	redovalnica.DodajOceno(studenti, "63210001", 10)
	fmt.Println("Dodamo ocene 7, 7, 6 Borisu Kralju")
	redovalnica.DodajOceno(studenti, "63210002", 7)
	redovalnica.DodajOceno(studenti, "63210002", 7)
	redovalnica.DodajOceno(studenti, "63210002", 6)
	redovalnica.IzpisVsehOcen(studenti)

	fmt.Println("---------------------------------")

	fmt.Println("Končni uspeh študentov:")
	redovalnica.IzpisKoncniUspeh(studenti)

	return nil
}
