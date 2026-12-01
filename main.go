package main

import (
	"log"

	"github.com/beego/beego/v2/server/web"

	"beego-shop/controllers"
	"beego-shop/internal/config"
	"beego-shop/internal/service"
	"beego-shop/routers"
)

func main() {
	cfg := config.Load()
	store := service.NewStore(cfg)

	controllers.SetAppTitle(cfg.AppName)
	controllers.SetStore(store)
	routers.Register()

	if store.DataSource() == "directus" {
		log.Printf("[beego-shop] starting with Directus backend: %s", cfg.DirectusURL)
	} else {
		log.Printf("[beego-shop] starting in built-in demo mode (set DIRECTUS_URL to connect to Directus)")
	}

	web.Run()
}
