package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	info, err := os.Stdin.Stat()
	interactive := err == nil && info.Mode()&os.ModeCharDevice != 0
	if err := run(os.Stdin, os.Stdout, os.Stderr, interactive); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(input io.Reader, output, prompts io.Writer, interactive bool) error {
	in := bufio.NewReader(input)
	task := ""
	if interactive {
		fmt.Fprintln(prompts, "1. Получение правильной скобочной последовательности")
		fmt.Fprintln(prompts, "2. Ближайший меньший элемент справа")
		fmt.Fprint(prompts, "Выбери задачу (1 или 2): ")
		choice, err := in.ReadString('\n')
		if err != nil {
			return fmt.Errorf("не удалось прочитать номер задачи: %w", err)
		}
		task = strings.TrimSpace(choice)
		switch task {
		case "1":
			fmt.Fprint(prompts, "Введи строку из круглых скобок: ")
		case "2":
			fmt.Fprint(prompts, "Введи количество элементов N: ")
		default:
			return errors.New("выбери 1 или 2")
		}
	}

	line, err := in.ReadString('\n')
	if err != nil && (err != io.EOF || line == "") {
		return fmt.Errorf("не удалось прочитать входные данные: %w", err)
	}
	line = strings.TrimSpace(line)

	if task == "" {
		task = "2"
		if line == "" || line[0] == '(' || line[0] == ')' {
			task = "1"
		}
	}
	if task == "1" {
		if strings.Trim(line, "()") != "" {
			return errors.New("строка должна содержать только круглые скобки")
		}
		if interactive {
			return showBrackets(in, output, line)
		}
		_, err := fmt.Fprintln(output, minRemovals(line, nil))
		return err
	}

	n, err := strconv.Atoi(line)
	if err != nil || n < 0 {
		return errors.New("N должно быть целым неотрицательным числом")
	}
	if interactive && n > 0 {
		fmt.Fprintf(prompts, "Введи %d чисел через пробел: ", n)
	}
	var values []int
	for i := 0; i < n; i++ {
		var value int
		if _, err := fmt.Fscan(in, &value); err != nil {
			return fmt.Errorf("не удалось прочитать число %d из %d: %w", i+1, n, err)
		}
		values = append(values, value)
	}

	if interactive {
		if n > 0 {
			// Пропускаем конец строки с числами перед чтением команд.
			_, _ = in.ReadString('\n')
		}
		return showStack(in, output, values)
	}

	out := bufio.NewWriter(output)
	printIndices(out, nearestSmallerRight(values, nil))
	return out.Flush()
}

type bracketStep struct {
	open, unmatchedClose int
}

func minRemovals(sequence string, record func(bracketStep)) int {
	open, unmatchedClose := 0, 0
	for i := 0; i < len(sequence); i++ {
		switch {
		case sequence[i] == '(':
			open++
		case open > 0:
			open--
		default:
			unmatchedClose++
		}
		if record != nil {
			record(bracketStep{open, unmatchedClose})
		}
	}
	return open + unmatchedClose
}

type stackStep struct {
	index, top, removed int
}

func nearestSmallerRight(values []int, record func(stackStep)) []int {
	result := make([]int, len(values))
	stack := make([]int, 0, len(values))
	for i := len(values) - 1; i >= 0; i-- {

		for len(stack) > 0 && values[stack[len(stack)-1]] >= values[i] {
			removed := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if record != nil {
				record(stackStep{i, stackTop(stack), removed})
			}
		}
		result[i] = stackTop(stack)
		if record != nil {
			record(stackStep{i, result[i], -1})
		}
		stack = append(stack, i)
	}
	return result
}

func stackTop(stack []int) int {
	if len(stack) == 0 {
		return -1
	}
	return stack[len(stack)-1]
}

func showBrackets(in io.Reader, out io.Writer, sequence string) error {
	steps := make([]bracketStep, 0, len(sequence))
	total := minRemovals(sequence, func(step bracketStep) {
		steps = append(steps, step)
	})
	return showSteps(in, out, "Получение ПСП", len(steps), func(frame int) {
		if frame == len(steps) {
			var last bracketStep
			if len(steps) > 0 {
				last = steps[len(steps)-1]
			}
			fmt.Fprintf(out, "Закрывающих без пары: %d. Открывающих без пары: %d.\n",
				last.unmatchedClose, last.open)
			fmt.Fprintf(out, "Минимум удалений: %d + %d = %d\n", last.unmatchedClose, last.open, total)
			return
		}

		left, right := max(0, frame-20), min(len(sequence), frame+21)
		fmt.Fprintf(out, "Скобки [%d…%d]  %s[%c]%s\n\n",
			left, right-1, sequence[left:frame], sequence[frame], sequence[frame+1:right])
		step := steps[frame]
		switch {
		case sequence[frame] == '(':
			fmt.Fprintln(out, "Открывающая скобка теперь ждёт пару.")
		case frame == 0 || step.unmatchedClose > steps[frame-1].unmatchedClose:
			fmt.Fprintln(out, "Закрывающей скобке не с чем образовать пару. Удаляем её.")
		default:
			fmt.Fprintln(out, "Закрывающая скобка образует пару с одной из ожидающих.")
		}
		fmt.Fprintf(out, "Открывающих ждут пару: %d\nЗакрывающих удалено: %d\n", step.open, step.unmatchedClose)
	})
}

func showStack(in io.Reader, out io.Writer, values []int) error {
	var steps []stackStep
	// У каждого индекса сохраняем элемент под ним в момент добавления.
	// По этим ссылкам можно показать прежний стек без копии для каждого кадра.
	below := make([]int, len(values))
	result := nearestSmallerRight(values, func(step stackStep) {
		steps = append(steps, step)
		if step.removed == -1 {
			below[step.index] = step.top
		}
	})
	return showSteps(in, out, "Ближайший меньший справа", len(steps), func(frame int) {
		if frame == len(steps) {
			fmt.Fprintln(out, "Ответ — индексы с нуля. −1 означает, что справа нет меньшего числа.")
			printIndices(out, result)
			return
		}

		step := steps[frame]
		i := step.index
		fmt.Fprintf(out, "Проход справа налево. Сейчас a[%d] = %d.\n", i, values[i])
		printArrayStep(out, values, result, step)
		fmt.Fprintln(out, "\nСтек: вершина слева, элементы в формате индекс:значение.")
		if step.removed != -1 {
			printStack(out, "До удаления", step.removed, values, below)
			printStack(out, "После удаления", step.top, values, below)
			fmt.Fprintf(out, "\nУбрали a[%d]: %d ≥ %d. Продолжаем искать для a[%d].\n",
				step.removed, values[step.removed], values[i], i)
			return
		}
		printStack(out, "До добавления", step.top, values, below)
		printStack(out, "После добавления", i, values, below)
		if step.top == -1 {
			fmt.Fprintf(out, "\nСтек был пуст. Записали ответ[%d] = -1 и добавили a[%d] в стек.\n", i, i)
		} else {
			fmt.Fprintf(out, "\n%d < %d. Вершина дала ответ[%d] = %d. Затем добавили a[%d] в стек.\n",
				values[step.top], values[i], i, step.top, i)
		}
	})
}

func printArrayStep(out io.Writer, values, result []int, step stackStep) {
	const visible = 10
	left := max(0, min(step.index-3, len(values)-visible))
	right := min(len(values), left+visible)
	if len(values) > visible {
		fmt.Fprintf(out, "Показаны индексы %d…%d из %d элементов.\n", left, right-1, len(values))
	}
	rows := [][]string{{"Индекс"}, {"Число"}, {"Ответ"}}
	width := 3
	for i := left; i < right; i++ {
		index, value, answer := strconv.Itoa(i), strconv.Itoa(values[i]), "·"
		if i == step.index {
			value = "[" + value + "]"
		}
		if i > step.index || i == step.index && step.removed == -1 {
			answer = strconv.Itoa(result[i])
		}
		rows[0] = append(rows[0], index)
		rows[1] = append(rows[1], value)
		rows[2] = append(rows[2], answer)
		width = max(width, len(index), len(value), len(answer))
	}
	fmt.Fprintln(out, "[ ] — текущий элемент, · — ответ ещё не найден.")
	for _, row := range rows {
		fmt.Fprintf(out, "  %-6s │", row[0])
		for _, cell := range row[1:] {
			fmt.Fprintf(out, " %*s", width, cell)
		}
		fmt.Fprintln(out)
	}
}

func printStack(out io.Writer, label string, top int, values, below []int) {
	fmt.Fprintf(out, "  %-16s │", label)
	if top == -1 {
		fmt.Fprint(out, " пусто")
	}
	for shown := 0; top != -1 && shown < 6; shown++ {
		if shown == 0 {
			fmt.Fprintf(out, " [%d:%d]", top, values[top])
		} else {
			fmt.Fprintf(out, " → %d:%d", top, values[top])
		}
		top = below[top]
	}
	if top != -1 {
		fmt.Fprint(out, " → …")
	}
	fmt.Fprintln(out)
}

func printIndices(out io.Writer, indices []int) {
	for i, index := range indices {
		if i > 0 {
			fmt.Fprint(out, " ")
		}
		fmt.Fprint(out, index)
	}
	fmt.Fprintln(out)
}

func showSteps(in io.Reader, out io.Writer, title string, last int, draw func(int)) error {
	commands := bufio.NewScanner(in)
	term := os.Getenv("TERM")
	info, err := os.Stdout.Stat()
	ansi := err == nil && info.Mode()&os.ModeCharDevice != 0 &&
		(os.Getenv("WT_SESSION") != "" || term != "" && term != "dumb")
	frame := 0
	status := ""
	for {
		if ansi {
			fmt.Fprint(out, "\x1b[2J\x1b[H")
		} else {
			fmt.Fprintln(out)
		}
		fmt.Fprintf(out, "%s · Кадр %d из %d\n\n", title, frame+1, last+1)
		draw(frame)
		if status != "" {
			fmt.Fprintln(out, status)
		}
		fmt.Fprint(out, "\nEnter/n вперёд · p назад · r сначала · f результат · q выход > ")
		if !commands.Scan() {
			fmt.Fprintln(out)
			return commands.Err()
		}
		status = ""
		switch strings.ToLower(strings.TrimSpace(commands.Text())) {
		case "", "n":
			frame = min(frame+1, last)
		case "p":
			frame = max(frame-1, 0)
		case "r":
			frame = 0
		case "f":
			frame = last
		case "q":
			return nil
		default:
			status = "Неизвестная команда."
		}
	}
}
