package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	. "modernc.org/tk9.0"
)

const Version = "0.1.1"

func parseText(text string) []string {
	sentences := strings.SplitAfter(text, "\n")
	splits := []string{". ", "? ", "! ", "\" "}
	for _, split := range splits {
		var workslice []string
		for _, item := range sentences {
			if item != "" {
				workslice = append(workslice, strings.SplitAfter(item, split)...)
			}
		}
		sentences = workslice
	}
	return sentences
}

func readFile(filepath string) []string {
	filename := filepath
	data, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}
	return parseText(string(data))
}

func writeOutput(sentences []string, path string) {
	var stringdata string
	for ind, sentence := range sentences {
		if sentence == "" {
			stringdata += "\n"
		} else if ind == len(sentences) {
			stringdata += sentence
		} else if strings.HasSuffix(sentence, "\n"){
			stringdata += sentence
		} else {
			stringdata += sentence + " "
		}
	}
	data := []byte(stringdata)
	err := os.WriteFile(path, data, 0644)
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	currIndex := 0
	var sentences []string
	var openfile string

	menubar := Menu()

	t := Text(Font("freeserif", 24), Wrap("word"))
	fileMenu := menubar.Menu()
	// Add the Open option
	fileMenu.AddCommand(
		Lbl("Open"),
		Underline(0),
		Accelerator("Ctrl+o"),
		Command(
			func() {
				openfile = GetOpenFile()[0]
				sentences = readFile(openfile)
				currIndex = 0
				putSentence := strings.ReplaceAll(sentences[currIndex], "\n", "<br>")
				t.Clear()
				t.InsertML(putSentence)
			},
		),
	)
	Bind(App, "<Control-o>", Command(func() { fileMenu.Invoke(0) }))
	// Add the Save option
	fileMenu.AddCommand(
		Lbl("Save"),
		Underline(0),
		Accelerator("Ctrl+s"),
		Command(
			func() {
				writeOutput(sentences, openfile)
			},
		),
	)
	// Add the Save As... option
	fileMenu.AddCommand(
		Lbl("Save As..."),
		Underline(0),
		Accelerator("Ctrl+s"),
		Command(
			func() {
				openfile = GetSaveFile()
				writeOutput(sentences, openfile)
			},
		),
	)
	Bind(App, "<Control-s>", Command(func() { fileMenu.Invoke(1) }))
	// Add the Exit option
	fileMenu.AddSeparator()
	fileMenu.AddCommand(
		Lbl("Exit"),
		Underline(0),
		Accelerator("Ctrl+q"),
		Command(
			func() {
				if len(t.Text()) > 0 {
					sentences[currIndex] = t.Text()
				}
				Destroy(App)
			},
		),
	)
	Bind(App, "<Control-q>", Command(func() { fileMenu.Invoke(1) }))

	menubar.AddCascade(Lbl("File"), Underline(0), Mnu(fileMenu))
	Grid(t, Sticky("news"), Columnspan(5), Pady("2m"))
	GridRowConfigure(App, 0, Weight(1))
	GridColumnConfigure(App, 0, Weight(1))
	Grid(
		TButton(
			Txt("PREV"),
			Command(
				func() {
					if currIndex > 0 {
						saveSentence := strings.ReplaceAll(t.Text(), "<br>", "\n")
						sentences[currIndex] = saveSentence
						t.Clear()
						currIndex = currIndex - 1
						putSentence := strings.ReplaceAll(sentences[currIndex], "\n", "<br>")
						t.InsertML(putSentence)
					}
				},
			),
		),
		Row(1),
		Column(1),
		Padx("1m"),
		Pady("2m"),
		Ipadx("1m"),
		Ipady("1m"),
	)
	Grid(
		TButton(
			Txt("NEXT"),
			Command(
				func() {
					if currIndex < len(sentences)-1 {
						saveSentence := strings.ReplaceAll(t.Text(), "<br>", "\n")
						sentences[currIndex] = saveSentence
						t.Clear()
						currIndex = currIndex + 1
						putSentence := strings.ReplaceAll(sentences[currIndex], "\n", "<br>")
						t.InsertML(putSentence)
					}
				},
			),
		),
		Row(1),
		Column(2),
		Padx("1m"),
		Pady("2m"),
		Ipadx("1m"),
		Ipady("1m"),
	)
	App.Configure(Mnu(menubar), Width("8c"), Height("6c")).Wait()
	fmt.Println("done!")
}
