package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Fichier struct {
	Nom     string
	Taille  int
	Contenu string
}

type Dossier struct {
	Nom      string
	Fichiers map[string]*Fichier
	Dossiers map[string]*Dossier
	Parent   *Dossier
}

func nouveauDossier(nom string, parent *Dossier) *Dossier {
	return &Dossier{
		Nom:      nom,
		Fichiers: make(map[string]*Fichier),
		Dossiers: make(map[string]*Dossier),
		Parent:   parent,
	}
}

func (d *Dossier) creerFichier(nom, contenu string) {
	d.Fichiers[nom] = &Fichier{
		Nom:     nom,
		Taille:  len(contenu),
		Contenu: contenu,
	}
	fmt.Printf("Fichier '%s' créé\n", nom)
}

func (d *Dossier) lister() {
	fmt.Printf("\nContenu de %s:\n", d.Nom)

	for nomDossier := range d.Dossiers {
		fmt.Printf("%s/\n", nomDossier)
	}

	for nomFichier, fichier := range d.Fichiers {
		fmt.Printf("%s (%d octets)\n", nomFichier, fichier.Taille)
	}
}

func main() {
	racine := nouveauDossier("racine", nil)
	courant := racine
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Printf("\n%s> ", courant.Nom)
		ligne, _ := reader.ReadString('\n')
		ligne = strings.TrimSpace(ligne)
		if ligne == "" {
			continue
		}

		parties := strings.Fields(ligne)

		switch parties[0] {
		case "ls":
			courant.lister()
		case "mkdir":
			if len(parties) > 1 {
				if _, existe := courant.Dossiers[parties[1]]; existe {
					fmt.Println("Dossier déjà existant")
				} else {
					courant.Dossiers[parties[1]] = nouveauDossier(parties[1], courant)
					fmt.Printf("Dossier '%s' créé\n", parties[1])
				}
			} else {
				fmt.Println("Usage: mkdir <nom_dossier>")
			}
		case "touch":
			if len(parties) > 1 {
				contenu := ""
				if len(parties) > 2 {
					contenu = strings.Join(parties[2:], " ")
				}
				courant.creerFichier(parties[1], contenu)
			} else {
				fmt.Println("Usage: touch <nom_fichier> [contenu]")
			}
		case "cd":
			if len(parties) > 1 {
				if parties[1] == ".." {
					if courant.Parent != nil {
						courant = courant.Parent
					}
				} else if nouveau, existe := courant.Dossiers[parties[1]]; existe {
					courant = nouveau
				} else {
					fmt.Println("Dossier non trouvé")
				}
			} else {
				fmt.Println("Usage: cd <nom_dossier|..>")
			}
		case "exit":
			return
		default:
			fmt.Println("Commandes disponibles: ls, mkdir, touch, cd, exit")
		}
	}
}
