package laravelical_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-ical"
	"github.com/bowerbird-si/laravel-go-ical/laravelical"
)

func sampleCalendar() *ical.Calendar {
	start := time.Date(2030, time.December, 24, 12, 15, 0, 0, time.UTC)
	end := time.Date(2030, time.December, 24, 13, 45, 0, 0, time.UTC)
	ev := ical.NewEvent(
		ical.WithUID(ical.NewUniqueIdentifier("adapter-1")),
		ical.WithClock(func() time.Time { return start }),
	).
		SetSummary("Sprint review").
		SetOccurrence(ical.NewTimeSpan(
			ical.NewDateTime(start, true),
			ical.NewDateTime(end, true),
		))
	return ical.NewCalendar(ev)
}

func TestResponseAndDownloadHeadersAndBody(t *testing.T) {
	cal := sampleCalendar()
	wantBody, err := ical.RenderCalendar(cal)
	if err != nil {
		t.Fatal(err)
	}

	res, err := laravelical.Response(cal)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.Status)
	}
	if got := res.Header.Get("Content-Type"); got != laravelical.ContentType {
		t.Fatalf("Content-Type = %q, want %q", got, laravelical.ContentType)
	}
	if got := res.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := res.Header.Get("Content-Disposition"); got != "" {
		t.Fatalf("unexpected Content-Disposition %q", got)
	}
	if string(res.Body) != wantBody {
		t.Fatalf("body mismatch:\ngot:\n%s\nwant:\n%s", res.Body, wantBody)
	}

	dl, err := laravelical.Download(cal, "invite.ics", laravelical.WithCalendarMethod(laravelical.MethodRequest))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := dl.Header.Get("Content-Type"), "text/calendar; charset=utf-8; method=REQUEST"; got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}
	if got, want := dl.Header.Get("Content-Disposition"), `attachment; filename="invite.ics"`; got != want {
		t.Fatalf("Content-Disposition = %q, want %q", got, want)
	}
	if !strings.Contains(string(dl.Body), "METHOD:REQUEST\r\n") {
		t.Fatalf("expected METHOD:REQUEST in body:\n%s", dl.Body)
	}
}

func TestDownloadUTF8FilenameAndInjectionGuards(t *testing.T) {
	cal := sampleCalendar()

	dl, err := laravelical.Download(cal, "réunion.ics")
	if err != nil {
		t.Fatal(err)
	}
	cd := dl.Header.Get("Content-Disposition")
	if !strings.Contains(cd, "filename*=UTF-8''r%C3%A9union.ics") {
		t.Fatalf("expected RFC 6266 UTF-8 filename* in %q", cd)
	}

	dlSemi, err := laravelical.Download(cal, "team;q'1.ics")
	if err != nil {
		t.Fatal(err)
	}
	cdSemi := dlSemi.Header.Get("Content-Disposition")
	if !strings.Contains(cdSemi, `filename="team_q'1.ics"`) || !strings.Contains(cdSemi, "filename*=UTF-8''team%3Bq%271.ics") {
		t.Fatalf("expected RFC 5987 percent-encoded semicolon and quote in %q", cdSemi)
	}

	for _, badName := range []string{"", ".", "..", "a/b.ics", `a\b.ics`, "a\r\nb.ics", `a"b.ics`, "a\x00b.ics", "bad\xffname.ics"} {
		if _, err := laravelical.Download(cal, badName); !errors.Is(err, ical.ErrInvalidArgument) {
			t.Errorf("Download(%q) = %v, want ErrInvalidArgument", badName, err)
		}
		if badName != "" {
			if _, err := laravelical.MailAttachment(cal, badName); !errors.Is(err, ical.ErrInvalidArgument) {
				t.Errorf("MailAttachment(%q) = %v, want ErrInvalidArgument", badName, err)
			}
		}
	}

	for _, badMethod := range []string{"REQUEST\r\nX-Evil: 1", "BAD METHOD", "REQUEST;evil=1"} {
		if _, err := laravelical.Response(cal, laravelical.WithMethod(badMethod)); !errors.Is(err, ical.ErrInvalidArgument) {
			t.Errorf("WithMethod(%q) = %v, want ErrInvalidArgument", badMethod, err)
		}
	}
}

func TestMethodSyncAndConflictRejection(t *testing.T) {
	cal := sampleCalendar()

	// WithMethod synchronizes METHOD into the VCALENDAR body.
	res, err := laravelical.Response(cal, laravelical.WithMethod(laravelical.MethodPublish))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := res.Header.Get("Content-Type"), "text/calendar; charset=utf-8; method=PUBLISH"; got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}
	if !strings.Contains(string(res.Body), "METHOD:PUBLISH\r\n") {
		t.Fatalf("expected METHOD:PUBLISH in body:\n%s", res.Body)
	}

	// Conflicting METHOD property on a pre-built component must be rejected.
	comp, err := ical.NewCalendarFactory().CreateCalendar(cal)
	if err != nil {
		t.Fatal(err)
	}
	cancelProp, err := ical.NewProperty("METHOD", ical.NewTextValue("CANCEL"))
	if err != nil {
		t.Fatal(err)
	}
	cancelComp := comp.WithProperty(cancelProp)

	if _, err := laravelical.ComponentResponse(cancelComp, laravelical.WithCalendarMethod(laravelical.MethodRequest)); !errors.Is(err, ical.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument on METHOD conflict, got %v", err)
	}
	if _, err := laravelical.ComponentResponse(cancelComp, laravelical.WithMethod(laravelical.MethodRequest)); !errors.Is(err, ical.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument on WithMethod conflict, got %v", err)
	}
	if _, err := laravelical.ComponentAttachment(cancelComp, "invite.ics", laravelical.WithAttachmentMethod(laravelical.MethodRequest)); !errors.Is(err, ical.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument on mail attachment METHOD conflict, got %v", err)
	}

	// Matching METHOD succeeds without duplicating the METHOD property.
	okRes, err := laravelical.ComponentResponse(cancelComp, laravelical.WithCalendarMethod(laravelical.MethodCancel))
	if err != nil {
		t.Fatalf("matching METHOD should succeed: %v", err)
	}
	if strings.Count(string(okRes.Body), "METHOD:CANCEL\r\n") != 1 {
		t.Fatalf("expected single METHOD:CANCEL property:\n%s", okRes.Body)
	}
}

func TestMailEmailMIMERoundTrip(t *testing.T) {
	cal := sampleCalendar()
	att, err := laravelical.MailAttachment(
		cal,
		"réunion.ics",
		laravelical.WithAttachmentCalendarMethod(laravelical.MethodRequest),
	)
	if err != nil {
		t.Fatal(err)
	}
	email := &mail.Email{
		From:        mail.Addr("noreply@example.com"),
		To:          []mail.Address{mail.Addr("guest@example.com")},
		Subject:     "Meeting invite",
		Text:        "See attached calendar invite.",
		Attachments: []mail.Attachment{att},
	}
	rawMIME, err := email.MIME(context.Background())
	if err != nil {
		t.Fatalf("email.MIME: %v", err)
	}
	mimeStr := string(rawMIME)
	if !strings.Contains(mimeStr, "text/calendar") || !strings.Contains(mimeStr, "method=REQUEST") {
		t.Fatalf("expected text/calendar with method=REQUEST in MIME:\n%s", mimeStr)
	}
	if !strings.Contains(mimeStr, "utf-8''r%C3%A9union.ics") && !strings.Contains(mimeStr, "UTF-8''r%C3%A9union.ics") {
		t.Fatalf("expected RFC 2231 Unicode filename in MIME:\n%s", mimeStr)
	}
}

func TestMailAttachmentRoundTripAndMethod(t *testing.T) {
	cal := sampleCalendar()

	att, err := laravelical.MailAttachment(cal, "", laravelical.WithAttachmentCalendarMethod(laravelical.MethodRequest))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := att.Name(), laravelical.DefaultFilename; got != want {
		t.Fatalf("Name() = %q, want %q", got, want)
	}
	if got, want := att.ContentType(), "text/calendar; charset=utf-8; method=REQUEST"; got != want {
		t.Fatalf("ContentType() = %q, want %q", got, want)
	}
	data, err := att.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "METHOD:REQUEST\r\n") || !strings.Contains(string(data), "UID:adapter-1\r\n") {
		t.Fatalf("unexpected attachment bytes:\n%s", data)
	}

	// Verify queued-email JSON round-trip supported by go.laravel.com/mail.
	encoded, err := json.Marshal(att)
	if err != nil {
		t.Fatalf("json.Marshal(att): %v", err)
	}
	var decoded mail.Attachment
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("json.Unmarshal(att): %v", err)
	}
	decodedData, err := decoded.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(decodedData) != string(data) {
		t.Fatalf("decoded attachment bytes differ")
	}

	if _, err := laravelical.MailAttachment(cal, "bad/path.ics"); !errors.Is(err, ical.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument for path separator in filename, got %v", err)
	}
}

func TestPackageRegistrationAndServiceDefaults(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelical.New(func(cfg *laravelical.Config) {
				cfg.ProductIdentifier = "-//Example App//Calendar//EN"
				cfg.DefaultMethod = laravelical.MethodPublish
				cfg.DefaultFilename = "feed.ics"
			}),
		},
		Routes: laravel.Routes{
			Bare: func(route *routing.Router, _ *config.Config) {
				route.Get("/calendar.ics", func(r *web.Request) *web.Response {
					res, err := laravelical.From(r).Response(sampleCalendar())
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				route.Get("/download.ics", func(r *web.Request) *web.Response {
					cfg := laravelical.ConfigFrom(r)
					res, err := laravelical.From(r).Download(sampleCalendar(), cfg.DefaultFilename)
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
			},
		},
	})

	resp := client.Get("/calendar.ics")
	if resp.Status != http.StatusOK {
		t.Fatalf("GET /calendar.ics status = %d, want 200", resp.Status)
	}
	if got, want := resp.Header.Get("Content-Type"), "text/calendar; charset=utf-8; method=PUBLISH"; got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}
	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if !strings.Contains(resp.Body, "PRODID:-//Example App//Calendar//EN\r\n") {
		t.Fatalf("expected custom PRODID in response body:\n%s", resp.Body)
	}

	dl := client.Get("/download.ics")
	if dl.Status != http.StatusOK {
		t.Fatalf("GET /download.ics status = %d, want 200", dl.Status)
	}
	if got, want := dl.Header.Get("Content-Disposition"), `attachment; filename="feed.ics"`; got != want {
		t.Fatalf("Content-Disposition = %q, want %q", got, want)
	}

	// Verify nil request falls back to default config without panicking.
	if got := laravelical.ConfigFrom((*web.Request)(nil)).DefaultFilename; got != laravelical.DefaultFilename {
		t.Fatalf("ConfigFrom(nil).DefaultFilename = %q, want %q", got, laravelical.DefaultFilename)
	}

	// Verify bad config fails validation.
	bad := laravelical.Config{DefaultMethod: "BAD\r\nMETHOD"}
	if err := bad.Validate(); !errors.Is(err, ical.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument for bad config, got %v", err)
	}
}
