package server

import (
	"fmt"
	"math/rand"
	"net"
	"strings"
	"time"
)

const (
	Reset       = "\033[0m"
	Red         = "\033[31m"
	Green       = "\033[32m"
	BrightWhite = "\033[97m"
)

func randomName() string {
	names := []string{
		"Утка", "ДокторКто", "Фотограф", "Кот", "Пират", "Робот", "Пришелец",
		"Волшебник", "Джедай", "Викинг", "Самурай", "Ковбой", "Вампир", "Эльф",
		"Дракон", "Феникс", "Кракен", "Шерлок", "Мориарти", "Эйнштейн", "Ньютон",
		"Пикассо", "ВанГог", "Бэтмен", "Супермен", "ЖелезныйЧеловек", "Тор", "Халк",
		"ЧернаяВдова", "КотВСапогах", "Шляпник", "Хагрид", "Добби", "Фродо", "Арагорн",
		"Леголас", "Гимли",
	}
	rand.Seed(time.Now().UnixNano())
	return names[rand.Intn(len(names))] + fmt.Sprintf("%d", rand.Intn(1000))
}

func getOnlineNames(clients *map[net.Conn]Client) string {
	var clientNames []string
	for conn, cl := range *clients {
		if len(cl.name) > 1 {
			clientNames = append(clientNames, fmt.Sprintf("%s (%s)", cl.name, conn.RemoteAddr()))
		}
	}

	return strings.Join(clientNames, ", ") + Reset + "\n"
}
