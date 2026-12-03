package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

type frameRow struct {
	label  string
	values []int
	marked []int
}

type sortFrame struct {
	note string
	rows []frameRow
}

type sortRecorder func(note string, rows ...frameRow)

func (record sortRecorder) show(note string, rows ...frameRow) {
	if record != nil {
		record(note, rows...)
	}
}

func bubblePass(nums []int, end int, record sortRecorder) {
	tail := frameRow{"Готовый хвост", nums[end:], nil}
	for i := 0; i+1 < end; i++ {
		left, right := nums[i], nums[i+1]
		pair := frameRow{"Текущая пара", nums[:end], []int{i, i + 1}}
		if left > right {
			record.show(fmt.Sprintf("%d > %d. Пара стоит в обратном порядке, поэтому меняем её местами.", left, right), pair, tail)
			nums[i], nums[i+1] = nums[i+1], nums[i]
			pair.label = "После обмена"
			record.show(fmt.Sprintf("%d теперь справа от %d.", left, right), pair, tail)
		} else {
			record.show(fmt.Sprintf("%d ≤ %d. Оставляем пару на месте.", left, right), pair, tail)
		}
	}
}

func bubbleSort(nums []int, record sortRecorder) {
	for end := len(nums); end > 1; end-- {
		record.show(fmt.Sprintf("Проход %d. Сравниваем соседей слева направо.", len(nums)-end+1),
			frameRow{"Текущий проход", nums[:end], nil},
			frameRow{"Готовый хвост", nums[end:], nil})
		bubblePass(nums, end, record)
		record.show(fmt.Sprintf("%d — наибольшее число этого прохода. Теперь оно на своём месте.", nums[end-1]),
			frameRow{"Ещё сортируем", nums[:end-1], nil},
			frameRow{"Готовый хвост", nums[end-1:], []int{0}})
	}
}

func mergeSort(nums []int, record sortRecorder) []int {
	if len(nums) <= 1 {
		return nums
	}

	mid := len(nums) / 2
	record.show(fmt.Sprintf("Делим участок из %d чисел. Сначала сортируем каждую часть, затем сливаем их.", len(nums)),
		frameRow{"Текущий участок", nums, nil},
		frameRow{"Левая половина", nums[:mid], nil},
		frameRow{"Правая половина", nums[mid:], nil})
	left := mergeSort(nums[:mid], record)
	right := mergeSort(nums[mid:], record)
	return merge(left, right, record)
}

func merge(left, right []int, record sortRecorder) []int {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		leftRow := frameRow{"Слева осталось", left[i:], []int{0}}
		rightRow := frameRow{"Справа осталось", right[j:], []int{0}}
		resultRow := frameRow{"Уже собрано", result, nil}
		if left[i] <= right[j] {
			record.show(fmt.Sprintf("%d ≤ %d. Добавляем %d из левой части.", left[i], right[j], left[i]), leftRow, rightRow, resultRow)
			result = append(result, left[i])
			i++
		} else {
			record.show(fmt.Sprintf("%d > %d. Добавляем %d из правой части.", left[i], right[j], right[j]), leftRow, rightRow, resultRow)
			result = append(result, right[j])
			j++
		}
	}

	record.show("Одна часть закончилась. Оставшиеся числа уже идут по порядку, добавляем их целиком.",
		frameRow{"Слева осталось", left[i:], nil},
		frameRow{"Справа осталось", right[j:], nil},
		frameRow{"Уже собрано", result, nil})
	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	record.show("Слияние закончено. Этот участок отсортирован.",
		frameRow{"Объединённый срез", result, nil})
	return result
}

func quickSort(nums []int, record sortRecorder) {
	if len(nums) <= 1 {
		return
	}

	mid := len(nums) / 2
	pivot := nums[mid]
	record.show(fmt.Sprintf("Опорное число — %d. Делим участок на три группы: меньше, равно и больше опорного.", pivot),
		frameRow{"Текущий участок", nums, []int{mid}})
	less, current, greater := 0, 0, len(nums)

	for current < greater {
		value := nums[current]
		var note string
		switch {
		case value < pivot:
			nums[less], nums[current] = nums[current], nums[less]
			less++
			current++
			note = fmt.Sprintf("%d < %d. Число %d теперь в левой группе.", value, pivot, value)
		case value > pivot:
			greater--
			nums[current], nums[greater] = nums[greater], nums[current]
			note = fmt.Sprintf("%d > %d. Число %d теперь справа.", value, pivot, value)
			if current < greater {
				note += fmt.Sprintf(" На его месте теперь %d, проверим его следующим.", nums[current])
			}
		default:
			current++
			note = fmt.Sprintf("%d = %d. Число остаётся в средней группе.", value, pivot)
		}
		if record != nil {
			var marked []int
			if current < greater {
				marked = []int{0}
			}
			record(note,
				frameRow{"Меньше", nums[:less], nil},
				frameRow{"Равны", nums[less:current], nil},
				frameRow{"Следующее [ ]", nums[current:greater], marked},
				frameRow{"Больше", nums[greater:], nil})
		}
	}

	record.show("Разбиение готово. Отдельно сортируем левую и правую группы, если в них больше одного числа.",
		frameRow{"Левая группа", nums[:less], nil},
		frameRow{"На своих местах", nums[less:greater], nil},
		frameRow{"Правая группа", nums[greater:], nil})
	quickSort(nums[:less], record)
	quickSort(nums[greater:], record)
}

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}

	nums := []int{5, 3, 8, 1}
	if len(args) > 0 {
		nums = make([]int, 0, len(args))
		for _, arg := range args {
			number, err := strconv.Atoi(arg)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Ожидалось целое число, получено %q.\n", arg)
				os.Exit(2)
			}
			nums = append(nums, number)
		}
	}

	info, err := os.Stdout.Stat()
	term := os.Getenv("TERM")
	ansi := err == nil && info.Mode()&os.ModeCharDevice != 0 &&
		(os.Getenv("WT_SESSION") != "" || term != "" && term != "dumb")
	if err := runTUI(os.Stdin, os.Stdout, nums, ansi); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var sortNames = [...]string{"Bubble sort", "Merge sort", "Quick sort"}

var sortIntroductions = [...]string{
	"Сравниваем соседей. После каждого прохода самое большое из оставшихся чисел окажется справа.",
	"Делим список до отдельных чисел, затем собираем его обратно, сливая части в порядке возрастания.",
	"Группируем числа по отношению к опорному. Повторяем это для левой и правой групп.",
}

func recordFrames(algorithm int, input []int) []sortFrame {
	nums := slices.Clone(input)
	var frames []sortFrame
	record := func(note string, rows ...frameRow) {
		for i := range rows {
			rows[i].values = slices.Clone(rows[i].values)
			rows[i].marked = slices.Clone(rows[i].marked)
		}
		frames = append(frames, sortFrame{note: note, rows: rows})
	}

	record(sortIntroductions[algorithm], frameRow{"Исходный срез", nums, nil})
	switch algorithm {
	case 0:
		bubbleSort(nums, record)
	case 1:
		nums = mergeSort(nums, record)
	case 2:
		quickSort(nums, record)
	}
	record("Сортировка завершена.", frameRow{"Результат", nums, nil})
	return frames
}

func runTUI(in io.Reader, out io.Writer, nums []int, ansi bool) error {
	commands := bufio.NewScanner(in)
	algorithm, index := 0, 0
	frames := recordFrames(algorithm, nums)
	status := ""

	for {
		if ansi {
			fmt.Fprint(out, "\x1b[2J\x1b[H")
		} else {
			fmt.Fprintln(out)
		}
		frame := frames[index]
		fmt.Fprintf(out, "%s  ·  Кадр %d из %d\n\n", sortNames[algorithm], index+1, len(frames))
		fmt.Fprintf(out, "%s\n\n", frame.note)
		for _, row := range frame.rows {
			fmt.Fprintf(out, "  %-18s │", row.label)
			if len(row.values) == 0 {
				fmt.Fprint(out, " —")
			}
			for i, value := range row.values {
				switch {
				case slices.Contains(row.marked, i) && ansi:
					fmt.Fprintf(out, " \x1b[1;33m[%d]\x1b[0m", value)
				case slices.Contains(row.marked, i):
					fmt.Fprintf(out, " [%d]", value)
				default:
					fmt.Fprintf(out, "  %d ", value)
				}
			}
			fmt.Fprintln(out)
		}

		if status != "" {
			fmt.Fprintln(out, status)
		}
		fmt.Fprintln(out, "\n1 Bubble  ·  2 Merge  ·  3 Quick")
		fmt.Fprint(out, "Enter/n вперёд  ·  p назад  ·  r сначала  ·  f результат  ·  q выход > ")
		if !commands.Scan() {
			fmt.Fprintln(out)
			return commands.Err()
		}

		status = ""
		switch command := strings.ToLower(strings.TrimSpace(commands.Text())); command {
		case "", "n":
			index = min(index+1, len(frames)-1)
		case "p":
			index = max(index-1, 0)
		case "r":
			index = 0
		case "f":
			index = len(frames) - 1
		case "1", "2", "3":
			algorithm, index = int(command[0]-'1'), 0
			frames = recordFrames(algorithm, nums)
		case "q":
			return nil
		default:
			status = "Неизвестная команда. Используй клавиши из подсказки."
		}
	}
}
