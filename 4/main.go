package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type node struct {
	value       int
	left, right *node
}

func main() {
	interactive := isTerminal(os.Stdin) && isTerminal(os.Stdout)
	if err := run(os.Stdin, os.Stdout, os.Stderr, interactive); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func run(input io.Reader, output, prompts io.Writer, interactive bool) error {
	in := bufio.NewReader(input)
	fmt.Fprintln(prompts, "1. Вершины с одним ребёнком")
	fmt.Fprintln(prompts, "2. Проверка сбалансированности")
	fmt.Fprint(prompts, "Выбери задачу (1 или 2): ")
	var choice string
	if _, err := fmt.Fscan(in, &choice); err != nil {
		return fmt.Errorf("не удалось прочитать номер задачи: %w", err)
	}
	if choice != "1" && choice != "2" {
		return errors.New("выбери 1 или 2")
	}

	fmt.Fprint(prompts, "Введи числа для дерева. Заверши последовательность нулём: ")
	var root *node
	var inputValues []int
	for {
		var value int
		if _, err := fmt.Fscan(in, &value); err != nil {
			return fmt.Errorf("ожидалось целое число или завершающий ноль: %w", err)
		}
		if value == 0 {
			break
		}
		root = insert(root, value)
		if interactive {
			inputValues = append(inputValues, value)
		}
	}

	if interactive {
		
		_, _ = in.ReadString('\n')
		return showTreeSteps(in, output, root, inputValues, choice)
	}

	out := bufio.NewWriter(output)
	if choice == "1" {
		err := walkInOrder(root, func(current *node) error {
			if hasOneChild(current) {
				_, err := fmt.Fprintln(out, current.value)
				return err
			}
			return nil
		})
		if err != nil {
			return err
		}
	} else {
		_, balanced := checkBalance(root, nil)
		fmt.Fprintln(out, yesNo(balanced))
	}
	return out.Flush()
}

func insert(root *node, value int) *node {
	if root == nil {
		return &node{value: value}
	}
	switch {
	case value < root.value:
		root.left = insert(root.left, value)
	case value > root.value:
		root.right = insert(root.right, value)
	}
	return root
}

func hasOneChild(current *node) bool {
	return (current.left == nil) != (current.right == nil)
}

func walkInOrder(root *node, visit func(*node) error) error {
	if root == nil {
		return nil
	}
	if err := walkInOrder(root.left, visit); err != nil {
		return err
	}
	if err := visit(root); err != nil {
		return err
	}
	return walkInOrder(root.right, visit)
}

func checkBalance(root *node, visit func(*node, int, int, bool)) (height int, balanced bool) {
	if root == nil {
		return 0, true
	}
	left, leftBalanced := checkBalance(root.left, visit)
	right, rightBalanced := checkBalance(root.right, visit)
	balanced = leftBalanced && rightBalanced && left-right <= 1 && right-left <= 1
	if visit != nil {
		visit(root, left, right, balanced)
	}
	return max(left, right) + 1, balanced
}

func yesNo(balanced bool) string {
	if balanced {
		return "YES"
	}
	return "NO"
}

type visitFrame struct {
	current     *node
	found       int
	left, right int
	balanced    bool
}

func showTreeSteps(in io.Reader, out io.Writer, root *node, inputValues []int, choice string) error {
	firstSeen := make(map[int]int)
	for i, value := range inputValues {
		if _, exists := firstSeen[value]; !exists {
			firstSeen[value] = i
		}
	}

	title := "Вершины с одним ребёнком"
	var visits []visitFrame
	var found []int
	var balanced bool
	if choice == "1" {
		_ = walkInOrder(root, func(current *node) error {
			if hasOneChild(current) {
				found = append(found, current.value)
			}
			visits = append(visits, visitFrame{current: current, found: len(found)})
			return nil
		})
	} else {
		title = "Проверка сбалансированности"
		_, balanced = checkBalance(root, func(current *node, left, right int, ok bool) {
			visits = append(visits, visitFrame{current: current, left: left, right: right, balanced: ok})
		})
	}

	last := len(inputValues) + len(visits)
	return browseFrames(in, out, title, last, func(index int) {
		switch {
		case index < len(inputValues):
			value := inputValues[index]
			fmt.Fprintln(out, "Построение дерева. Меньшие ключи идут влево, большие — вправо.")
			if firstSeen[value] == index {
				fmt.Fprintf(out, "Добавили %d.\n\n", value)
			} else {
				fmt.Fprintf(out, "%d уже есть в дереве. Пропускаем повтор.\n\n", value)
			}
			printTree(out, root, firstSeen, index, value)
		case index < last:
			frame := visits[index-len(inputValues)]
			printTree(out, root, firstSeen, len(inputValues), frame.current.value)
			fmt.Fprintln(out)
			if choice == "1" {
				printChildCheck(out, frame, found)
			} else {
				printBalanceCheck(out, frame)
			}
		default:
			if choice == "2" {
				fmt.Fprintf(out, "Ответ: %s\n", yesNo(balanced))
			} else if len(found) == 0 {
				fmt.Fprintln(out, "Вершин с одним ребёнком нет.")
			} else {
				fmt.Fprintln(out, "Вершины с одним ребёнком по возрастанию:")
				for _, value := range found {
					fmt.Fprintln(out, value)
				}
			}
		}
	})
}

func printChildCheck(out io.Writer, frame visitFrame, found []int) {
	current := frame.current
	fmt.Fprintln(out, "Обход по возрастанию: слева → вершина → справа.")
	switch {
	case current.left == nil && current.right == nil:
		fmt.Fprintf(out, "У %d нет детей. Пропускаем.\n", current.value)
	case current.left != nil && current.right != nil:
		fmt.Fprintf(out, "У %d два ребёнка: %d и %d. Пропускаем.\n", current.value, current.left.value, current.right.value)
	case current.left != nil:
		fmt.Fprintf(out, "У %d только левый ребёнок %d. Добавляем %d в ответ.\n", current.value, current.left.value, current.value)
	default:
		fmt.Fprintf(out, "У %d только правый ребёнок %d. Добавляем %d в ответ.\n", current.value, current.right.value, current.value)
	}
	count := frame.found
	fmt.Fprintf(out, "Найдено: %d", count)
	if count > 0 {
		fmt.Fprintf(out, " · %v", found[:min(count, 8)])
		if count > 8 {
			fmt.Fprint(out, " …")
		}
	}
	fmt.Fprintln(out)
}

func printBalanceCheck(out io.Writer, frame visitFrame) {
	diff := max(frame.left-frame.right, frame.right-frame.left)
	fmt.Fprintf(out, "Вершина %d: высота слева %d, справа %d. Разница — %d.\n",
		frame.current.value, frame.left, frame.right, diff)
	fmt.Fprintf(out, "Высота поддерева: 1 + max(%d, %d) = %d.\n", frame.left, frame.right, 1+max(frame.left, frame.right))
	switch {
	case diff > 1:
		fmt.Fprintln(out, "Разница больше 1. В этой вершине нарушен баланс.")
	case !frame.balanced:
		fmt.Fprintln(out, "Здесь разница допустима, но ниже уже нарушен баланс.")
	default:
		fmt.Fprintln(out, "Разница не больше 1. Поддерево сбалансировано.")
	}
}

func printTree(out io.Writer, root *node, firstSeen map[int]int, limit, selected int) {
	fmt.Fprintln(out, "Л — левый ребёнок, П — правый, [ ] — текущая вершина, … — скрытые ветви.")
	var draw func(*node, string, string, int)
	draw = func(current *node, prefix, branch string, depth int) {
		fmt.Fprint(out, prefix, branch)
		if current.value == selected {
			fmt.Fprintf(out, "[%d]", current.value)
		} else {
			fmt.Fprint(out, current.value)
		}
		left := current.left != nil && firstSeen[current.left.value] <= limit
		right := current.right != nil && firstSeen[current.right.value] <= limit
		if depth == 4 && (left || right) {
			fmt.Fprintln(out, " …")
			return
		}
		fmt.Fprintln(out)
		if depth > 0 {
			if strings.HasPrefix(branch, "├") {
				prefix += "│   "
			} else {
				prefix += "    "
			}
		}
		if left {
			leftBranch := "└─ Л: "
			if right {
				leftBranch = "├─ Л: "
			}
			draw(current.left, prefix, leftBranch, depth+1)
		}
		if right {
			draw(current.right, prefix, "└─ П: ", depth+1)
		}
	}
	draw(root, "", "", 0)
}

func browseFrames(in io.Reader, out io.Writer, title string, last int, draw func(int)) error {
	commands := bufio.NewScanner(in)
	term := os.Getenv("TERM")
	ansi := os.Getenv("WT_SESSION") != "" || term != "" && term != "dumb"
	frame := 0
	for {
		if ansi {
			fmt.Fprint(out, "\x1b[2J\x1b[H")
		} else {
			fmt.Fprintln(out)
		}
		fmt.Fprintf(out, "%s · Кадр %d из %d\n\n", title, frame+1, last+1)
		draw(frame)
		fmt.Fprint(out, "\nEnter/n вперёд · p назад · r сначала · f результат · q выход > ")
		if !commands.Scan() {
			fmt.Fprintln(out)
			return commands.Err()
		}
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
		}
	}
}
