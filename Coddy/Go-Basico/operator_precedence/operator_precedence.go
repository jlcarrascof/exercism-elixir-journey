package main
import (
    "bufio"
    "fmt"
    "os"
    "strconv"
)
var scanner = bufio.NewScanner(os.Stdin)
func readLine() string {
    scanner.Scan()
    return scanner.Text()
}
func readInt() int {
    n, _ := strconv.Atoi(readLine())
    return n
}
func main() {
    a := readInt()
    b := readInt()
    c := readInt()

    // TODO: Imprime las dos expresiones, un resultado por línea.
    fmt.Println(a + b * c)
    fmt.Println((a + b) * c)
}
