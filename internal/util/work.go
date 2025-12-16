package util

import (
	"bufio"
	"fmt"
	"os"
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
