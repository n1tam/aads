package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	mode, err := chooseMode(in, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Не удалось прочитать выбор:", err)
		os.Exit(2)
	}

	var s, t string
	fmt.Fprint(os.Stderr, "Введи исходную строку S: ")
	if _, err := fmt.Fscan(in, &s); err != nil {
		fmt.Fprintln(os.Stderr, "Ожидалась непустая строка S.")
		os.Exit(2)
	}

	if mode == "shift" {
		fmt.Fprint(os.Stderr, "Введи строку T для проверки сдвига: ")
	} else {
		fmt.Fprint(os.Stderr, "Введи подстроку T, которую нужно найти: ")
	}
	if _, err := fmt.Fscan(in, &t); err != nil {
		fmt.Fprintln(os.Stderr, "Ожидалась непустая строка T.")
		os.Exit(2)
	}

	interactive := isTerminal(os.Stdin) && isTerminal(os.Stdout)
	var steps []kmpStep
	var record func(kmpStep)
	if interactive {
		record = func(step kmpStep) { steps = append(steps, step) }
	}

	text := s
	var indices []int
	shift := -1
	if mode == "shift" {
		if len(s) == len(t) {

			text = s + s[:len(s)-1]
			indices = findOccurrences(text, t, record)
			shift = minRightShift(len(s), indices)
		}
	} else {
		indices = findOccurrences(text, t, record)
	}

	if interactive {

		_, _ = in.ReadString('\n')
		term := os.Getenv("TERM")
		ansi := os.Getenv("WT_SESSION") != "" || term != "" && term != "dumb"
		if err := runTUI(in, os.Stdout, s, t, text, mode, steps, indices, shift, ansi); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	out := bufio.NewWriter(os.Stdout)
	if mode == "shift" {
		fmt.Fprintln(out, shift)
	} else {
		printIndices(out, indices)
		fmt.Fprintln(out)
	}
	if err := out.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func chooseMode(in *bufio.Reader, out io.Writer) (string, error) {
	fmt.Fprintln(out, "1. Поиск подстроки")
	fmt.Fprintln(out, "2. Циклический сдвиг вправо")
	for {
		fmt.Fprint(out, "Выбери задачу (1 или 2): ")
		choice, err := in.ReadString('\n')
		if err != nil {
			return "", err
		}
		switch strings.TrimSpace(choice) {
		case "1":
			return "search", nil
		case "2":
			return "shift", nil
		default:
			fmt.Fprintln(out, "Введи 1 или 2.")
		}
	}
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

type stepKind int

const (
	prefixStep stepKind = iota
	matchStep
	missStep
	fallbackStep
	foundStep
)

type kmpStep struct {
	kind                 stepKind
	index, before, after int
}

func buildPrefixLengths(t string, record func(kmpStep)) []int {
	prefixLengths := make([]int, len(t))
	if record != nil {
		record(kmpStep{kind: prefixStep})
	}
	for i := 1; i < len(t); i++ {
		matched := prefixLengths[i-1]
		for matched > 0 && t[i] != t[matched] {
			matched = prefixLengths[matched-1]
		}
		if t[i] == t[matched] {
			matched++
		}
		prefixLengths[i] = matched
		if record != nil {
			record(kmpStep{kind: prefixStep, index: i, after: matched})
		}
	}
	return prefixLengths
}

func findOccurrences(s, t string, record func(kmpStep)) []int {
	if len(t) == 0 || len(t) > len(s) {
		return nil
	}
	prefixLengths := buildPrefixLengths(t, record)
	var indices []int
	matched := 0
	for i := 0; i < len(s); i++ {
		for matched > 0 && s[i] != t[matched] {
			before := matched
			matched = prefixLengths[matched-1]
			if record != nil {
				record(kmpStep{fallbackStep, i, before, matched})
			}
		}
		if s[i] == t[matched] {
			matched++
			if record != nil {
				record(kmpStep{matchStep, i, matched - 1, matched})
			}
		} else if record != nil {
			record(kmpStep{kind: missStep, index: i})
		}
		if matched == len(t) {
			indices = append(indices, i-len(t)+1)

			matched = prefixLengths[matched-1]
			if record != nil {
				record(kmpStep{foundStep, i, len(t) - 1, matched})
			}
		}
	}
	return indices
}

func minRightShift(length int, indices []int) int {
	if len(indices) > 0 && indices[0] == 0 {
		return 0
	}
	if len(indices) == 0 {
		return -1
	}

	return length - indices[len(indices)-1]
}

func runTUI(in io.Reader, out io.Writer, s, t, text, mode string, steps []kmpStep, indices []int, shift int, ansi bool) error {
	commands := bufio.NewScanner(in)
	index := 0
	status := ""
	for {
		if ansi {
			fmt.Fprint(out, "\x1b[2J\x1b[H")
		} else {
			fmt.Fprintln(out)
		}
		title := "Поиск подстроки"
		if mode == "shift" {
			title = "Циклический сдвиг вправо"
		}
		fmt.Fprintf(out, "%s · КМП · Кадр %d из %d\n\n", title, index+1, len(steps)+1)
		if index < len(steps) {
			label := "S"
			if mode == "shift" {
				label = "S+S"
			}
			if mode == "shift" && index == 0 {
				fmt.Fprintln(out, "Ищем T в удвоенной S. Так видны сдвиги, проходящие через границу строки.")
			}
			printStep(out, label, text, t, steps[index])
		} else if mode == "shift" {
			if len(s) != len(t) {
				fmt.Fprintln(out, "Строки разной длины.")
			} else if shift > 0 {
				fmt.Fprintf(out, "Крайнее правое вхождение в S+S даёт сдвиг влево на %d. Вправо: %d − %d.\n",
					len(s)-shift, len(s), len(s)-shift)
			}
			fmt.Fprintf(out, "Минимальный сдвиг вправо: %d\n", shift)
		} else if len(indices) == 0 {
			if len(t) > len(s) {
				fmt.Fprintln(out, "Подстрока T длиннее исходной строки S.")
			}
			fmt.Fprintln(out, "Вхождений нет.")
		} else {
			fmt.Fprintf(out, "Вхождений: %d. Индексы с нуля: ", len(indices))
			printIndices(out, indices[:min(len(indices), 16)])
			if len(indices) > 16 {
				fmt.Fprint(out, " …")
			}
			fmt.Fprintln(out)
		}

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
			index = min(index+1, len(steps))
		case "p":
			index = max(index-1, 0)
		case "r":
			index = 0
		case "f":
			index = len(steps)
		case "q":
			return nil
		default:
			status = "Неизвестная команда."
		}
	}
}

func printStep(out io.Writer, label, text, pattern string, step kmpStep) {
	left := max(0, step.index-22)
	if step.kind == prefixStep {
		right := min(len(pattern), left+56)
		fmt.Fprintf(out, "T    %s\n     %s^\n", pattern[left:right], strings.Repeat(" ", step.index-left))
		fmt.Fprintf(out, "Префикс-функция π[%d] = %d. Это длина самого длинного собственного префикса, совпавшего с концом T[0..%d].\n",
			step.index, step.after, step.index)
		return
	}

	right := min(len(text), left+56)
	start := step.index - step.before
	patternStart := max(start, left)
	patternEnd := min(start+len(pattern), right)
	fmt.Fprintf(out, "%-4s %s\nT    %s%s\n     %s^\n", label, text[left:right],
		strings.Repeat(" ", patternStart-left), pattern[patternStart-start:patternEnd-start],
		strings.Repeat(" ", step.index-left))
	if step.kind != foundStep {
		fmt.Fprintf(out, "Сравнение: %s[%d] = %c, T[%d] = %c.\n", label, step.index, text[step.index], step.before, pattern[step.before])
	}
	switch step.kind {
	case matchStep:
		fmt.Fprintf(out, "Совпадение. Совпало символов подряд: %d.\n", step.after)
	case missStep:
		fmt.Fprintln(out, "Буквы различаются. Переходим к следующему символу текста.")
	case fallbackStep:
		fmt.Fprintf(out, "Буквы различаются. По π[%d] сокращаем совпавшую часть с %d до %d. Символ текста проверим ещё раз.\n",
			step.before-1, step.before, step.after)
	case foundStep:
		fmt.Fprintf(out, "Найдено вхождение с индекса %d. Сохраняем %d символов для поиска перекрытий.\n", start, step.after)
	}
}

func printIndices(out io.Writer, indices []int) {
	for i, index := range indices {
		if i > 0 {
			fmt.Fprint(out, " ")
		}
		fmt.Fprint(out, index)
	}
}
