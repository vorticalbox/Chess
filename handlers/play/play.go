package play

import (
	"encoding/json"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"github.com/vorticalbox/chess/internal/coachsession"
	"github.com/vorticalbox/chess/services"
)

// Show renders the Play page with the full status snapshot for first paint.
func Show(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	props, err := svc.Session.InitialProps(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Play", statusInertiaProps(props))
}

func statusInertiaProps(st coachsession.Status) inertia.Props {
	data, err := json.Marshal(st)
	if err != nil {
		panic("play: marshal status for inertia: " + err.Error())
	}
	var props inertia.Props
	if err := json.Unmarshal(data, &props); err != nil {
		panic("play: unmarshal status inertia props: " + err.Error())
	}
	return props
}