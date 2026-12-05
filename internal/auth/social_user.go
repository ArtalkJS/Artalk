package auth

import (
	"fmt"
	"strings"

	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/markbates/goth"
)

type SocialUser struct {
	goth.User
	RemoteUID          string
	Link               string
	emailIsPlaceholder bool
}

func GetSocialUser(u goth.User, conf *config.AuthConf) (SocialUser, error) {
	if strings.TrimSpace(u.UserID) == "" {
		return SocialUser{}, fmt.Errorf("missing social identity subject")
	}
	remoteUID := u.UserID
	var err error
	switch u.Provider {
	case "gitea":
		remoteUID, err = giteaRemoteUID(conf.Gitea.SiteURL, u.UserID)
	case "okta":
		remoteUID, err = oktaRemoteUID(conf.Okta.Issuer, u.UserID)
	}
	if err != nil {
		return SocialUser{}, err
	}
	var link string
	if u.Provider == "github" {
		if l, ok := u.RawData["blog"].(string); ok && l != "" {
			link = l
		} else if l, ok := u.RawData["html_url"].(string); ok && l != "" {
			link = l
		}
	}

	// Steam returns a message instead of an email address.
	emailIsPlaceholder := u.Provider == "steam" || u.Email == ""
	if emailIsPlaceholder {
		u.Email = u.UserID + "@" + u.Provider + ".com"
	}
	if u.Name == "" {
		u.Name, _, _ = strings.Cut(u.Email, "@")
	}

	return SocialUser{
		User:               u,
		RemoteUID:          remoteUID,
		Link:               link,
		emailIsPlaceholder: emailIsPlaceholder,
	}, nil
}

// Trust a mailbox claim only when the provider attests to that same address.
func providerVerifiedEmail(u SocialUser) bool {
	if u.emailIsPlaceholder {
		return false
	}
	email, _ := u.RawData["email"].(string)
	if _, hasEmail := u.RawData["email"]; u.Provider == "github" && hasEmail && email == "" {
		// Goth retrieves the verified primary email when the public profile omits it.
		return u.Email != ""
	}
	if email == "" || email != u.Email {
		return false
	}
	key := "email_verified"
	switch u.Provider {
	case "discord":
		key = "verified"
	case "google":
		key = "verified_email"
	case "okta", "auth0":
	default:
		return false
	}
	verified, _ := u.RawData[key].(bool)
	return verified
}
