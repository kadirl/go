package server

import (
	"hw3/internal/config"
	"hw3/internal/storage"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Server struct {
	app      *echo.Echo
	conf     *config.Config
	quit     chan os.Signal
	created  bool
	running  bool
	services *ServerServices
	handlers *ServerHandlers
}

func NewServer(conf *config.Config) (*Server, error) {
	var err error
	
	serv := &Server{
		conf:     conf,
		quit:     make(chan os.Signal),
		created:  false,
		running:  false,
		services: nil,
		handlers: nil,
	}

	//Создаем коннект к базе
	unveristyRepository, err := storage.NewUniversityRepository(conf)
	if err != nil {
		return nil, err
	}

	// Создаем сервисы
	serv.services, err = newServices(conf, unveristyRepository)
	if err != nil {
		return nil, err
	}

	// Создаем контроллеры
	serv.handlers, err = newHandlers(serv.services)
	if err != nil {
		return nil, err
	}

	// Настройка http сервера
	err = serv.Setup()
	if err != nil {
		return nil, err
	}
	return serv, nil
}

// Настройка HTTP сервера
func (s *Server) Setup() error {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"*"},
	}))

	excludeUrls := make(map[string]interface{})
	excludeUrls["/ready"] = nil
	excludeUrls["/live"] = nil
	excludeUrls["/metrics"] = nil
	excludeUrls["/swagger/index.html"] = nil
	excludeUrls["/swagger/swagger-ui.css"] = nil
	excludeUrls["/swagger/swagger-ui-bundle.js"] = nil
	excludeUrls["/swagger/swagger-ui-standalone-preset.js"] = nil
	excludeUrls["/swagger/favicon-32x32.png"] = nil
	excludeUrls["/swagger/doc.json"] = nil

	s.routeSwagger(e)
	s.routeHealth(e)
	s.routeApiV1(e)
	s.app = e

	return nil
}

func (s *Server) RunBlocking() error {
	wg := &sync.WaitGroup{}
	wg.Add(1)

	go s.start(wg)

	wg.Wait()

	return nil
}

// Запускает физический сервер
func (s *Server) start(wg *sync.WaitGroup) {
	defer wg.Done()

	go func() {

		timeout, _ := time.ParseDuration(s.conf.Server.Timeout)
		srv := &http.Server{
			Addr:         s.conf.Server.Addr,
			ReadTimeout:  timeout,
			WriteTimeout: timeout,
			IdleTimeout:  timeout,
		}

		err := s.app.StartServer(srv)
		if err != nil {
			log.Printf("Server error: %v", err) 
			time.Sleep(1 * time.Second)
			s.quit <- syscall.SIGTERM
		}
	}()

	s.running = true

	signal.Notify(s.quit, syscall.SIGINT, syscall.SIGTERM)
	<-s.quit // Блокируемся туту пока не получим сообщение об останоовке

	s.running = false
}