package printer

// printIndentation prints the indentation as per the provided depth
func printIndentation(depth int) {
	for range depth {
		print("    ")
	}
}
