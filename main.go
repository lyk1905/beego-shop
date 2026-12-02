package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/beego/beego/v2/server/web"

	"beego-shop/controllers"
	"beego-shop/internal/config"
	"beego-shop/internal/service"
	"beego-shop/routers"
)

func main() {
	// Ensure conf/app.conf is loaded even when BEEGO_RUNMODE is set (Beego's init
	// otherwise looks only for "<runmode>.app.conf" and skips conf/app.conf).
	if _, err := os.Stat("conf/app.conf"); err == nil {
		_ = web.LoadAppConfig("ini", "conf/app.conf")
	}

	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("[beego-shop] %v", err)
	}

	sessionSecret := cfg.SessionSecret
	if sessionSecret == "" {
		var rnd [32]byte
		if _, err := rand.Read(rnd[:]); err == nil {
			sessionSecret = hex.EncodeToString(rnd[:])
		}
		log.Printf("[beego-shop] dev mode: generated ephemeral session secret")
	}

	// Explicitly enforce critical Beego HTTP and session settings in code so
	// production behavior never depends on which conf file Beego's init() picked.
	web.BConfig.RunMode = cfg.RunMode
	web.BConfig.CopyRequestBody = true
	web.BConfig.WebConfig.AutoRender = true
	web.BConfig.WebConfig.ViewsPath = "views"
	web.BConfig.EnableErrorsRender = false
	web.BConfig.ServerName = ""
	web.BConfig.Listen.ServerTimeOut = 30
	web.BConfig.WebConfig.Session.SessionOn = true
	if web.BConfig.WebConfig.Session.SessionProvider == "" {
		web.BConfig.WebConfig.Session.SessionProvider = "memory"
	}
	if web.BConfig.WebConfig.Session.SessionName == "" || web.BConfig.WebConfig.Session.SessionName == "beegosessionID" {
		web.BConfig.WebConfig.Session.SessionName = "beego_shop_sid"
	}
	web.BConfig.WebConfig.Session.SessionGCMaxLifetime = 86400
	web.BConfig.WebConfig.Session.SessionCookieLifeTime = 86400
	web.BConfig.WebConfig.Session.SessionDisableHTTPOnly = false
	web.BConfig.WebConfig.Session.SessionCookieSameSite = http.SameSiteLaxMode

	store := service.NewStore(cfg)

	controllers.SetAppTitle(cfg.AppName)
	controllers.SetSecurityConfig(sessionSecret, cfg.CookieSecure)
	controllers.SetAdminAuth(controllers.AdminAuthConfig{
		Username:     cfg.AdminUsername,
		Password:     cfg.AdminPassword,
		PasswordHash: cfg.AdminPasswordHash,
	})
	controllers.ConfigureLoginRateLimit(cfg.LoginRateMax, cfg.LoginRateWindow)
	controllers.SetStore(store)
	routers.Register()

	if store.DataSource() == "directus" {
		log.Printf("[beego-shop] starting in %s mode with Directus backend", cfg.RunMode)
	} else {
		log.Printf("[beego-shop] starting in %s mode with in-memory store", cfg.RunMode)
	}

	// Capture SIGINT / SIGTERM for graceful HTTP server shutdown.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("[beego-shop] received signal %s, initiating graceful shutdown...", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if web.BeeApp != nil && web.BeeApp.Server != nil {
			if err := web.BeeApp.Server.Shutdown(ctx); err != nil {
				log.Printf("[beego-shop] graceful shutdown error: %v", err)
			}
		}
	}()

	web.RunWithMiddleWares("", controllers.CookieSecurityMiddleware(cfg.CookieSecure))
	log.Printf("[beego-shop] server stopped cleanly")
}
