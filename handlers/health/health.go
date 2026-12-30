package health

import "go.laravel.com/web"

type payload struct {
	Status string `json:"status"`
}

// Show reports that the process is ready to serve requests.
func Show(*web.Request) *web.Response {
	return web.JSON(payload{Status: "ok"})
}
