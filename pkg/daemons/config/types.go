package config

import "net/http"

type Node struct {
	ServerURL string
}

type Control struct {
	BindAddress string
	HTTPSPort   int
	Runtime     *ControlRuntime
}

type ControlRuntime struct {
	Handler   http.Handler
	APIServer http.Handler
}
