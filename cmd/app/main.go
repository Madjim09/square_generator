package main

import (
	"bufio"
	"fmt"
	"os"
	"square_generator/internal/util"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	var k, n int
	for {
		fmt.Print("Введите первое число: ")
		_, err := fmt.Fscan(reader, &k)
		if err != nil {
			reader.ReadString('\n')
			fmt.Println("Ошибка ввода: ", err)
			fmt.Println()
			continue
		}
		fmt.Print("Введите второе число: ")
		_, err = fmt.Fscan(reader, &n)
		if err != nil {
			reader.ReadString('\n')
			fmt.Println("Ошибка ввода: ", err)
			fmt.Println()
			continue
		}
		ch := util.LaunchingGoroutines(k, n)
		if ch == nil {
			fmt.Print("Пустой вывод\n\n")
			continue
		}
		fmt.Print("Ответ: ")
		for v := range ch {
			fmt.Printf("%d ", v)
		}
		fmt.Print("\n\n")
	}
}
