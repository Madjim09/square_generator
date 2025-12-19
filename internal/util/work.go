package util

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

// InputUser считывает два целых числа, введённых пользователем с клавиатуры
func InputUser() (int, int, error) {
	reader := bufio.NewReader(os.Stdin)
	var n, m int
	_, err := fmt.Fscan(reader, &n, &m)
	if err != nil {
		return -1, -1, err
	}
	return n, m, nil
}

// LaunchingGoroutines запускает параллельную обработку чисел в диапазоне [k, n] с использованием двух каналов.
func LaunchingGoroutines(k, n int) <-chan int {
	var wg sync.WaitGroup

	c1 := make(chan int)
	c2 := make(chan int)
	if k <= n {
		wg.Add((n - k + 1) * 2)
	} else {
		return nil
	}

	for i := k; i <= n; i++ {
		go func(val int) {
			defer wg.Done()
			c1 <- val
		}(i)

		go func() {
			defer wg.Done()
			val := <-c1
			c2 <- val * val
		}()
	}

	go func() {
		wg.Wait()
		close(c2)
	}()

	return c2
}
