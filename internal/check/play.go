package check

import (
	"net/url"
	"strings"
)

// MinTargetSDK is the lowest targetSdk Google Play accepts for new apps and
// updates (phones and tablets) since 31 August 2026.
const MinTargetSDK = 36

func init() {
	register("play.target-api-level", playTargetAPI)
	register("play.account-deletion", playAccountDeletion)
	register("play.privacy-policy", playPrivacyPolicy)
	register("play.photo-video-permissions", playPhotoVideo)
}

func playTargetAPI(c *Context, r *Rule) []Finding {
	a := c.Project.Android
	if a.TargetSDK == 0 {
		file := ""
		if len(a.Sources) > 0 {
			file = a.Sources[0]
		}
		f := at(file, 0, "Couldn't work out targetSdk. %s", a.TargetSDKNote)
		f.Severity = Info
		f.Fix = "Check that the app targets API level 36 or higher. A build lets Sailyard read the value from the merged manifest."
		return []Finding{f}
	}
	if a.TargetSDK >= MinTargetSDK {
		return nil
	}
	return []Finding{at(a.TargetSDKAt.File, a.TargetSDKAt.Line, "targetSdk is %d. Google Play needs %d or higher.", a.TargetSDK, MinTargetSDK)}
}

func playAccountDeletion(c *Context, r *Rule) []Finding {
	m := c.Manifest
	if !m.HasSignIn() {
		return nil
	}
	var out []Finding
	if m.Accounts.Deletion != "in_app" {
		out = append(out, c.inManifest([]string{"accounts", "deletion"},
			"People can sign in (accounts.sign_in: %s), but accounts.deletion isn't in_app.", strings.Join(m.Accounts.SignIn, ", ")))
	}
	if m.App.Links.AccountDeletion == "" {
		f := c.inManifest([]string{"app", "links", "account_deletion"},
			"app.links.account_deletion is empty. Google Play asks for a web page where people can request deletion without installing the app.")
		f.Fix = "Publish a page that explains how to ask for account deletion, set app.links.account_deletion to it, and enter the same address in Play Console's Data safety form."
		out = append(out, f)
	}
	return out
}

func playPrivacyPolicy(c *Context, r *Rule) []Finding {
	link := c.Manifest.App.Links.PrivacyPolicy
	if link == "" {
		return []Finding{c.inManifest([]string{"app", "links", "privacy_policy"}, "app.links.privacy_policy is empty.")}
	}
	if u, err := url.Parse(link); err == nil && strings.HasSuffix(strings.ToLower(u.Path), ".pdf") {
		return []Finding{c.inManifest([]string{"app", "links", "privacy_policy"}, "app.links.privacy_policy points to a PDF. Google Play needs a web page.")}
	}
	return nil
}

func playPhotoVideo(c *Context, r *Rule) []Finding {
	if p, ok := c.Manifest.Permissions["photos"]; ok && p.CoreFunction {
		return nil
	}
	var out []Finding
	for _, name := range []string{"android.permission.READ_MEDIA_IMAGES", "android.permission.READ_MEDIA_VIDEO"} {
		if p, ok := c.Project.Android.HasPermission(name); ok {
			out = append(out, at(p.File, p.Line, "The app asks for %s. Unless broad photo or video access is the app's core function, Google Play expects the photo picker instead.", strings.TrimPrefix(name, "android.permission.")))
		}
	}
	return out
}
