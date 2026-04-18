package server

import (
	"bufio"
	"fmt"
	"math/rand"
	"net"
)

type Client struct { // Структура клиента
	conn net.Conn // сетевое соединение (канал связи)
	name string   // имя пользователя в чате
}
type Message struct { // Структура сообщения
	clientName string
	text       string
	conn       net.Conn
}

// мапа (словарь), где ключ - соединение, значение - структура клиента
var clients = make(map[net.Conn]Client)

// канал (очередь) сообщений. Горутины общаются через него без блокировок.
var broadcast = make(chan Message)

func notifyClients(msg string, exclude *net.Conn) {
	if exclude == nil {
		for _, cl := range clients {
			cl.conn.Write([]byte(msg + "\n")) // отправляем сообщение
		}
	} else {
		for _, cl := range clients {
			if cl.conn != *exclude {
				cl.conn.Write([]byte(msg + "\n"))
			}
		}
	}
}

func handleClient(conn net.Conn) {
	defer func() {
		go notifyClients(fmt.Sprintf("%s[-]%s %s (%s) отключился", Red, Reset, clients[conn].name, conn.RemoteAddr()), &conn)
		delete(clients, conn)
		conn.Close()
	}()

	clientName := randomName()
	clients[conn] = Client{
		conn: conn,
		name: clientName,
	} // клиент в сети
	conn.Write([]byte(fmt.Sprintf("Твоё имя: %s%s%s\n", BrightWhite, clientName, Reset)))

	go notifyClients(fmt.Sprintf("%s[+]%s %s (%s) подключился", Green, Reset, clientName, conn.RemoteAddr()), &conn)

	reader := bufio.NewScanner(conn) // буферизированное чтение из соединения
	for reader.Scan() {              // читает до символа \n, возвращает true пока есть данные
		msg := reader.Text()
		broadcast <- Message{ // отправляет сообщение в канал
			clientName: clientName,
			text:       msg,
			conn:       conn,
		}
	}
}

// рассылка сообщений
func handleMessage() {
	for { // бесконечный цикл, который ждет сообщений из канала
		msg := <-broadcast // берем то что щас лежит в канале или блокируемся если он пуст
		switch msg.text {
		case "/online":
			msg.conn.Write([]byte(Green + getOnlineNames(&clients)))
		case "/roll":
			roll := rand.Intn(6) + 1
			go notifyClients(fmt.Sprintf("%s%s кинул кубик%s: %d", Green, msg.clientName, Reset, roll), nil)
		case "/exit":
		default:
			go notifyClients(fmt.Sprintf("%s%s:%s %s", BrightWhite, msg.clientName, Reset, msg.text), &msg.conn)
		}
	}
}

func Start() {
	// создает TCP-слушатель на порту 9009 на всех интерфейсах
	// 127.0.0.1:9009 - слушаем локалхост на порту 9009
	listener, err := net.Listen("tcp", "127.0.0.1:9009")
	if err != nil {
		panic(err)
	}
	fmt.Println("Server started on :9009")

	go handleMessage() // запускает функцию в отдельной горутине (легковесный поток)

	for { // Бесконечный цикл принятия клиентов
		conn, err := listener.Accept() // Блокирующий вызов, который ждет подключения нового клиента
		if err != nil {
			continue
		}

		go handleClient(conn) // Запуск обработки клиента
	}
}
