package laravelical_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-ical/laravelical"
)

func TestCookbookLaravelRouteAndMailInvite(t *testing.T) {
	calendar := sampleCalendar()

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelical.New()},
		Routes: laravel.Routes{
			Bare: func(route *routing.Router, _ *config.Config) {
				route.Get("/calendar/feed.ics", func(r *web.Request) *web.Response {
					res, err := laravelical.From(r).Download(calendar, "team-feed.ics")
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
			},
		},
	})

	resp := client.Get("/calendar/feed.ics")
	if resp.Status != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.Status)
	}
	if got, want := resp.Header.Get("Content-Disposition"), `attachment; filename="team-feed.ics"`; got != want {
		t.Fatalf("Content-Disposition = %q, want %q", got, want)
	}

	att, err := laravelical.MailAttachment(
		calendar,
		"invite.ics",
		laravelical.WithAttachmentCalendarMethod(laravelical.MethodRequest),
	)
	if err != nil {
		t.Fatal(err)
	}
	data, err := att.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "METHOD:REQUEST\r\n") {
		t.Fatalf("expected METHOD:REQUEST in mail attachment:\n%s", data)
	}
}
