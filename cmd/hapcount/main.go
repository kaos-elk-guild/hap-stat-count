package main
import ("fmt"; "os"; "path/filepath"; "strings")
func main() {
	files, _ := filepath.Glob(os.Args[1])
	up, down := 0, 0
	for _, f := range files {
		b, _ := os.ReadFile(f)
		up, down = up+strings.Count(string(b), ",UP,"), down+strings.Count(string(b), ",DOWN,")
	}
	fmt.Printf("up=%d down=%d\n", up, down)
	if down > 0 { os.Exit(2) }
}