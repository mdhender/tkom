package feature_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type invitationLink struct {
	Email string `json:"email"`
	URL   string `json:"url"`
}

func inviteLink(t *testing.T, client *laraveltest.Client, admin *models.User, email string) string {
	t.Helper()

	link := client.ActingAs(admin).
		Post("/admin/invitations", url.Values{"email": {email}}).
		AssertRedirect("/admin/invitations").
		AssertInertia("Admin/Invitations/Index").
		Flash[invitationLink]("invitationLink")

	if link.Email != email || link.URL == "" {
		t.Fatalf("invitation link = %+v, want one for %s", link, email)
	}

	u, err := url.Parse(link.URL)
	if err != nil {
		t.Fatal(err)
	}

	return u.Path
}

func acceptForm(email string) url.Values {
	return url.Values{
		"email":                 {email},
		"name":                  {"Player One"},
		"password":              {"secret-password"},
		"password_confirmation": {"secret-password"},
	}
}

func TestInviteeMustConfirmTheInvitedEmailToRegister(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	path := inviteLink(t, client, &admin, "player@example.com")

	guest := client.NewBrowser()
	guest.Get(path).
		AssertOK().
		AssertInertia("Invitations/Accept").
		AssertDontSee("player@example.com")

	guest.Post(path, acceptForm("someone-else@example.com")).AssertInvalid("email")
	client.AssertDatabaseMissing("users", db.Values{"email": "someone-else@example.com"})

	guest.Post(path, acceptForm("Player@Example.com")).
		AssertRedirect("/dashboard").
		AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{
		"name":     "Player One",
		"email":    "player@example.com",
		"is_admin": false,
	})

	other := client.NewBrowser()
	other.Get(path).
		AssertStatus(http.StatusGone).
		AssertInertia("Invitations/Unavailable").
		AssertProp("message", "This invitation has expired or has already been used.")
	other.Post(path, acceptForm("player@example.com")).AssertStatus(http.StatusGone)
}

func TestInvitationEmailGuessesAreRateLimited(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	path := inviteLink(t, client, &admin, "player@example.com")

	client.Freeze()
	guest := client.NewBrowser()
	for range 5 {
		guest.Post(path, acceptForm("wrong@example.com")).AssertInvalidMessage("email", "does not match")
	}

	guest.Post(path, acceptForm("player@example.com")).AssertInvalidMessage("email", "Too many attempts")
	client.AssertDatabaseMissing("users", db.Values{"email": "player@example.com"})
}

func TestInvitationsExpireAfterSevenDays(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	path := inviteLink(t, client, &admin, "player@example.com")
	guest := client.NewBrowser()

	client.Travel(7*24*time.Hour - time.Minute)
	guest.Get(path).AssertOK()

	client.Travel(time.Minute)
	guest.Get(path).AssertStatus(http.StatusGone)
	guest.Post(path, acceptForm("player@example.com")).AssertStatus(http.StatusGone)
}

func TestAdminCanExpireAnInvitationEarly(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	path := inviteLink(t, client, &admin, "player@example.com")
	invitation, err := model.Query[models.Invitation]().WhereEq("email", "player@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).
		Post(client.Route("admin.invitations.expiration.store", &invitation), nil).
		AssertRedirect("/admin/invitations").
		AssertProp("invitations.0.status", string(models.InvitationExpired))

	client.NewBrowser().Get(path).AssertStatus(http.StatusGone)

	client.ActingAs(&admin).
		Post(client.Route("admin.invitations.expiration.store", &invitation), nil).
		AssertStatus(http.StatusConflict)
}

func TestAdminCanDeleteAnInvitation(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	path := inviteLink(t, client, &admin, "player@example.com")
	invitation, err := model.Query[models.Invitation]().WhereEq("email", "player@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).
		Delete(client.Route("admin.invitations.destroy", &invitation)).
		AssertRedirect("/admin/invitations")

	client.AssertModelMissing(&invitation)
	client.NewBrowser().Get(path).AssertNotFound()
}

func TestAdminCannotInviteAnExistingUserOrDuplicateAPendingInvitation(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	existing := client.Create(factories.User)
	inviteLink(t, client, &admin, "player@example.com")

	client.ActingAs(&admin).
		Post("/admin/invitations", url.Values{"email": {existing.Email}}).
		AssertInvalid("email")
	client.ActingAs(&admin).
		Post("/admin/invitations", url.Values{"email": {"PLAYER@example.com"}}).
		AssertInvalidMessage("email", "pending invitation")

	client.Travel(models.InvitationTTL)
	inviteLink(t, client, &admin, "player@example.com")
}

func TestOnlyAdministratorsCanManageInvitations(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User)
	inviteLink(t, client, &admin, "player@example.com")
	invitation, err := model.Query[models.Invitation]().WhereEq("email", "player@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&player).Get("/admin/invitations").AssertForbidden()
	client.ActingAs(&player).Post("/admin/invitations", url.Values{"email": {"new@example.com"}}).AssertForbidden()
	client.ActingAs(&player).Post(client.Route("admin.invitations.expiration.store", &invitation), nil).AssertForbidden()
	client.ActingAs(&player).Delete(client.Route("admin.invitations.destroy", &invitation)).AssertForbidden()

	client.NewBrowser().Get("/admin/invitations").AssertRedirect("/login")
}
