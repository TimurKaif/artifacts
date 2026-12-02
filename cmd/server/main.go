package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/TimurKaif/artifacts/config"
	"github.com/TimurKaif/artifacts/internal/character"
	"github.com/TimurKaif/artifacts/internal/commands"
	"github.com/TimurKaif/artifacts/internal/transport"
)

func main() {
	charFlag := flag.String("character", "", "имя персонажа (например, -character=Buba)")
	flag.Parse()

	cfg, err := config.NewConfigFromEnv()
	if err != nil {
		log.Fatalf("Ошибка конфигурации: %v", err)
	}

	scanner := bufio.NewScanner(os.Stdin)
	characterName := resolveCharacterName(*charFlag, scanner)

	charState := character.NewState(characterName)
	client := transport.NewClient(cfg)
	executor := commands.NewExecutor(client, charState)

	fmt.Printf("Персонаж: %s\n", characterName)
	fmt.Println("Введите 'help' для списка команд")
	fmt.Println()

	executor.Status()
	fmt.Println()

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		cmd := parts[0]

		switch cmd {
		case "move":
			if len(parts) != 3 {
				fmt.Println("Использование: move X Y")
				fmt.Println("Пример: move 4 -1")
				continue
			}

			x, err1 := strconv.Atoi(parts[1])
			y, err2 := strconv.Atoi(parts[2])
			if err1 != nil || err2 != nil {
				fmt.Println("X и Y должны быть числами")
				continue
			}

			executor.Move(x, y)

		case "attack":
			executor.Attack(nil)

		case "status", "info":
			executor.Status()

		case "help":
			printHelp()

		case "exit", "quit", "q":
			fmt.Println("Bye Bye!")
			return

		default:
			fmt.Printf("Неизвестная команда: %s\n", cmd)
			fmt.Println("Введите 'help' для справки")
		}

		fmt.Println()
	}
}

func resolveCharacterName(fromFlag string, scanner *bufio.Scanner) string {
	name := strings.TrimSpace(fromFlag)
	if name != "" {
		return name
	}

	for {
		fmt.Print("Введите имя персонажа: ")
		if !scanner.Scan() {
			log.Fatal("Не удалось прочитать имя персонажа")
		}
		name = strings.TrimSpace(scanner.Text())
		if name != "" {
			return name
		}
		fmt.Println("Нет персонажа. Нет игры. Пока...")
	}
}

func printHelp() {
	fmt.Println("Доступные команды:")
	fmt.Println("  move X Y    - Переместиться в точку (X, Y)")
	fmt.Println("  status      - Показать текущий статус персонажа")
	fmt.Println("  attack      - Атаковать")
	fmt.Println("  help        - Показать эту справку")
	fmt.Println("  exit        - Выйти из программы")
}
