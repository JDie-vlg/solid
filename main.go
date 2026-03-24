package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type Order struct {
	ID       int
	Customer string
	Products string
	Total    float64
	Status   string
}

type SMSSender struct {
	phoneNumber string
}

type EmailSender struct {
}

type OrderService struct {
	repository RepositoryWriter
	notifier   Notifier
}

type RepositoryWriter interface {
	SaveOrder(customer string, products []string, total float64) error
}

type Notifier interface {
	Send(customer string) error
}

type SQLiteRepository struct {
	db *sql.DB
}

func NewEmailSender() *EmailSender {
	return &EmailSender{}
}

func (e *EmailSender) Send(customer string) error {
	fmt.Printf("Email уведомление отправлено клиенту %s.\n ", customer)
	return nil
}

func NewSMSSender(phoneNumber string) *SMSSender {
	return &SMSSender{phoneNumber: phoneNumber}
}

func (s *SMSSender) Send(customer string) error {
	fmt.Printf("SMS уведомление отправлено клиенту %s на номер %s\n", customer, s.phoneNumber)
	return nil
}

func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

func (s *SQLiteRepository) SaveOrder(customer string, products []string, total float64) error {
	_, err := s.db.Exec(
		"INSERT INTO orders (customer, products, total, status) VALUES (?, ?, ?, ?)",
		customer, fmt.Sprintf("%v", products), total, "pending",
	)
	return err
}

func NewOrderService(repository RepositoryWriter, notifier Notifier) *OrderService {
	return &OrderService{
		repository: repository,
		notifier:   notifier,
	}
}

func (s *OrderService) CreateOrder(customer string, products []string, total float64) error {
	// Создание заказа в БД
	err := s.repository.SaveOrder(customer, products, total)
	if err != nil {
		return err
	}

	// Отправка уведомления
	err = s.notifier.Send(customer)
	if err != nil {
		return err
	}

	return nil
}

func (s *OrderService) sendEmailNotification(customer string) {
	fmt.Printf("Уведомление отправлено клиенту %s\n", customer)
}

func main() {

	db, err := sql.Open("sqlite3", "orders.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
    CREATE TABLE IF NOT EXISTS orders (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        customer TEXT NOT NULL,
        products TEXT NOT NULL,
        total REAL NOT NULL,
        status TEXT NOT NULL
    )`)
	if err != nil {
		log.Fatal(err)
	}

	repository := NewSQLiteRepository(db)

	fmt.Println("----------EmailSender----------")
	emailNotifier := NewEmailSender()

	orderServiceEmail := NewOrderService(repository, emailNotifier)

	err = orderServiceEmail.CreateOrder("Иван", []string{"apple", "banana"}, 10.5)
	if err != nil {
		log.Printf("Ошибка создания заказа с email: %v", err)
	}
	fmt.Println()

	fmt.Println("----------SMSSender----------")
	SMSNotifier := NewSMSSender("+7(909)-353-41-12")

	orderServiceSMS := NewOrderService(repository, SMSNotifier)

	err = orderServiceSMS.CreateOrder("Алексей", []string{"pinaple"}, 13.5)
	if err != nil {
		log.Printf("Ошибка создания заказа по СМС: %v", err)
	}
	fmt.Println()

	fmt.Println("---------Изменение способа уведомлений-----------")

	var notifier Notifier

	notifier = NewEmailSender()
	dynamicService := NewOrderService(repository, notifier)
	dynamicService.CreateOrder("Алексей", []string{"pinaple"}, 13.5)

	notifier = NewSMSSender("+7(909)-353-41-12")
	dynamicService = NewOrderService(repository, notifier)
	dynamicService.CreateOrder("Петр", []string{"apple"}, 10.5)
}
