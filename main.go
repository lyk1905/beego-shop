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
	controllers.SetAdminCredentials(cfg.AdminUsername, cfg.AdminPassword)
	controllers.SetStore(store)
	routers.Register()

	if store.DataSource() == "directus" {
		log.Printf("[beego-shop] starting with Directus backend: %s", cfg.DirectusURL)
	} else {
		log.Printf("[beego-shop] starting in built-in demo mode (set DIRECTUS_URL to connect to Directus)")
	}
	log.Printf("[beego-shop] admin console enabled at /admin (username: %s)", cfg.AdminUsername)

	web.Run()
}
