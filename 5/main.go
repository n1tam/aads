package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

const infinity = 1 << 29

type road struct {
	from, to, length int
}

type edge struct {
	to, length int
}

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
	expectedFields := 0
	if interactive {
		fmt.Fprintln(prompts, "1. ЕГЭ")
		fmt.Fprintln(prompts, "2. Развиваем инфраструктуру")
		fmt.Fprint(prompts, "Выбери задачу (1 или 2): ")
		choice, err := in.ReadString('\n')
		if err != nil {
			return fmt.Errorf("не удалось прочитать номер задачи: %w", err)
		}
		switch strings.TrimSpace(choice) {
		case "1":
			expectedFields = 4
			fmt.Fprintln(prompts, "\nШаг 1/3. Данные о пунктах и дорогах.")
			fmt.Fprintln(prompts, "N — всего пунктов, M — дорог, K — городов, C — номер столицы.")
			fmt.Fprintln(prompts, "Например, 5 4 5 1")
			fmt.Fprint(prompts, "Введи N M K C: ")
		case "2":
			expectedFields = 2
			fmt.Fprint(prompts, "Введи N M: ")
		default:
			return errors.New("выбери 1 или 2")
		}
	}

	line, err := in.ReadString('\n')
	if err != nil && (err != io.EOF || line == "") {
		return fmt.Errorf("не удалось прочитать первую строку: %w", err)
	}
	fields := strings.Fields(line)
	if len(fields) != 2 && len(fields) != 4 || expectedFields != 0 && len(fields) != expectedFields {
		return errors.New("ожидалась строка N M или N M K C для выбранной задачи")
	}
	header := make([]int, len(fields))
	for i, field := range fields {
		header[i], err = strconv.Atoi(field)
		if err != nil {
			return fmt.Errorf("ожидалось целое число в первой строке: %w", err)
		}
	}

	n, m := header[0], header[1]
	exam := len(header) == 4
	var cities []int
	var capital int
	minLength := 0
	if exam {
		k := header[2]
		capital = header[3]
		if n < 2 || n > 1000 || m < 1 || m > 10000 || k < 1 || k > n || capital < 1 || capital > n {
			return errors.New("параметры N M K C выходят за пределы условия")
		}
		if interactive {
			fmt.Fprintln(prompts, "\nШаг 2/3. Номера городов в одной строке. Деревни пропускаем.")
			cities, err = readNumberLine(in, prompts, fmt.Sprintf("Города (%d шт.): ", k), k,
				fmt.Sprintf("Номера городов должны быть от 1 до %d.", n), func(_, value int) bool {
					return value >= 1 && value <= n
				})
			if err != nil {
				return fmt.Errorf("не удалось прочитать список городов: %w", err)
			}
		} else {
			cities = make([]int, k)
			for i := range cities {
				if _, err := fmt.Fscan(in, &cities[i]); err != nil || cities[i] < 1 || cities[i] > n {
					return fmt.Errorf("ожидался номер города от 1 до %d на позиции %d", n, i+1)
				}
			}
		}
		minLength = 1
	} else if n < 1 || n > 100 || m < 0 || m > 10000 {
		return errors.New("параметры N M выходят за пределы условия")
	}

	if interactive && m > 0 {
		if exam {
			fmt.Fprintln(prompts, "\nШаг 3/3. Одна дорога на строку: первый пункт, второй пункт, время.")
			fmt.Fprintln(prompts, "Пример: 1 2 7.")
		} else {
			fmt.Fprintln(prompts, "Формат дороги: U V W. U и V — номера двух площадок, которые соединяет дорога, W — её длина.")
			fmt.Fprintln(prompts, "Например, 1 2 5 — дорога длиной 5 между площадками 1 и 2.")
			fmt.Fprintf(prompts, "Введи %d дорог, по одной на строку:\n", m)
		}
	}
	roads := make([]road, m)
	for i := range roads {
		r := &roads[i]
		if interactive && exam {
			numbers, err := readNumberLine(in, prompts, fmt.Sprintf("Дорога %d из %d (U V T): ", i+1, m), 3,
				fmt.Sprintf("Номера пунктов должны быть от 1 до %d, время — от 1 до 100.", n), func(field, value int) bool {
					if field < 2 {
						return value >= 1 && value <= n
					}
					return value >= 1 && value <= 100
				})
			if err != nil {
				return fmt.Errorf("не удалось прочитать дорогу %d: %w", i+1, err)
			}
			*r = road{numbers[0], numbers[1], numbers[2]}
			continue
		}
		if _, err := fmt.Fscan(in, &r.from, &r.to, &r.length); err != nil {
			return fmt.Errorf("не удалось прочитать дорогу %d: %w", i+1, err)
		}
		if r.from < 1 || r.from > n || r.to < 1 || r.to > n || r.length < minLength || r.length > 100 {
			return fmt.Errorf("дорога %d содержит недопустимый номер пункта или вес", i+1)
		}
	}

	out := bufio.NewWriter(output)
	if exam {
		distance := shortestFromCapital(n, roads, capital)
		for _, city := range cities {
			if distance[city] == infinity {
				return fmt.Errorf("город %d недостижим из столицы", city)
			}
		}
		sort.Slice(cities, func(i, j int) bool {
			a, b := cities[i], cities[j]
			if distance[a] == distance[b] {
				return a < b
			}
			return distance[a] < distance[b]
		})
		for _, city := range cities {
			fmt.Fprintln(out, city, distance[city])
		}
	} else {
		site, longest := bestSchoolSite(n, roads)
		if interactive {
			printSchoolResult(out, site, longest)
		} else {
			fmt.Fprintln(out, site)
		}
	}
	return out.Flush()
}

func readNumberLine(in *bufio.Reader, out io.Writer, prompt string, count int, bounds string, valid func(int, int) bool) ([]int, error) {
	numbers := make([]int, count)
	for {
		fmt.Fprint(out, prompt)
		line, err := in.ReadString('\n')
		if err != nil {
			return nil, err
		}
		fields := strings.Fields(line)
		if len(fields) != count {
			fmt.Fprintf(out, "Нужно чисел в одной строке: %d. Сейчас введено: %d. Повтори строку.\n", count, len(fields))
			continue
		}
		accepted := true
		for i, field := range fields {
			value, err := strconv.Atoi(field)
			if err != nil || !valid(i, value) {
				fmt.Fprintf(out, "Проверь число на позиции %d. %s Повтори строку.\n", i+1, bounds)
				accepted = false
				break
			}
			numbers[i] = value
		}
		if accepted {
			return numbers, nil
		}
	}
}

func shortestFromCapital(n int, roads []road, capital int) []int {
	graph := make([][]edge, n+1)
	for _, r := range roads {
		graph[r.from] = append(graph[r.from], edge{r.to, r.length})
		graph[r.to] = append(graph[r.to], edge{r.from, r.length})
	}

	distance := make([]int, n+1)
	visited := make([]bool, n+1)
	for i := 1; i <= n; i++ {
		distance[i] = infinity
	}
	distance[capital] = 0

	for {
		nearest, best := 0, infinity
		for i := 1; i <= n; i++ {
			if !visited[i] && distance[i] < best {
				nearest, best = i, distance[i]
			}
		}
		if nearest == 0 {
			break
		}
		visited[nearest] = true
		for _, next := range graph[nearest] {
			distance[next.to] = min(distance[next.to], best+next.length)
		}
	}
	return distance
}

func printSchoolResult(out io.Writer, site int, longest []int) {
	fmt.Fprintf(out, "\nПлощадка для школы: %d\n\n", site)
	fmt.Fprintln(out, "Площадка │ До самой дальней площадки")
	tied := 0
	for i, distance := range longest[1:] {
		number := i + 1
		label := strconv.Itoa(distance)
		if distance == infinity {
			label = "∞"
		}
		if distance == longest[site] {
			tied++
		}
		fmt.Fprintf(out, "%8d │ %s", number, label)
		if number == site {
			fmt.Fprint(out, "  ← выбрана")
		}
		fmt.Fprintln(out)
	}
	if longest[site] == infinity {
		fmt.Fprintln(out, "\n∞ означает, что до одной или нескольких площадок пути нет.")
	}
	if tied > 1 {
		fmt.Fprintln(out, "При одинаковом максимальном расстоянии выбираем меньший номер.")
	}
}

func bestSchoolSite(n int, roads []road) (int, []int) {
	distance := make([][]int, n+1)
	for i := 1; i <= n; i++ {
		distance[i] = make([]int, n+1)
		for j := 1; j <= n; j++ {
			distance[i][j] = infinity
		}
		distance[i][i] = 0
	}
	for _, r := range roads {
		length := min(distance[r.from][r.to], r.length)
		distance[r.from][r.to], distance[r.to][r.from] = length, length
	}

	for via := 1; via <= n; via++ {
		for from := 1; from <= n; from++ {
			for to := 1; to <= n; to++ {
				distance[from][to] = min(distance[from][to], distance[from][via]+distance[via][to])
			}
		}
	}

	site := 1
	longest := make([]int, n+1)
	for from := 1; from <= n; from++ {
		for to := 1; to <= n; to++ {
			longest[from] = max(longest[from], distance[from][to])
		}
		if longest[from] < longest[site] {
			site = from
		}
	}
	return site, longest
}
