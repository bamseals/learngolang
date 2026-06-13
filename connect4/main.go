package main

func main() {
	board := board{}
	board.initBoard(5, 5)
	for !board.winner {
		board.printBoard()
		board.promptInput()
	}

}
