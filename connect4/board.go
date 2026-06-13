package main

import "fmt"

type board struct {
	layout  [][]string
	turn    bool //true = player 1, false = player 2
	numRows int
	numCols int
	winner  bool
}

func (b *board) initBoard(r int, c int) {
	b.layout = make([][]string, r)
	for row := range b.layout {
		b.layout[row] = make([]string, c)
	}

	for row := range r {
		for col := range c {
			b.layout[row][col] = "_"
		}
	}

	b.turn = true
	b.numRows = r
	b.numCols = c
}

func (b *board) printBoard() {
	for rowindex, row := range b.layout {
		fmt.Print(len(row)-(rowindex+1), " ")
		for _, col := range row {
			fmt.Print(" ", col, " ")
		}
		fmt.Print("\n")
	}
	fmt.Print("  ")
	for colLabel := range b.numCols {
		fmt.Print(" ", colLabel, " ")
	}
	fmt.Print("\n")
}

func (b *board) promptInput() {
	player := "1"
	if !b.turn {
		player = "2"
	}
	fmt.Println("Player", player, "input a row and column")
	var inputRow int
	var inputCol int
	fmt.Scanln(&inputRow, &inputCol)
}

func (b *board) processInput(row int, col int) {
	cell := b.layout[row][col]
	marker := "X"
	if !b.turn {
		marker = "O"
	}
	if cell == "_" {
		cell = marker
	}
}
