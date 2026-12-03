package uasurfer

import "strings"

// Retrieve browser name from UA strings
func (u *UserAgent) parseBrowserName(ua string) bool {
	// Bots go first: a crawler copies a whole browser agent and appends itself,
	// so every check below would match one before we got to it. Only agents
	// carrying a hint of one pay for the full pass.
	if botSuspect(ua) && !isGStreamer(ua) {
		if name, ok := botName(ua); ok {
			u.Browser.Name = name
			return u.applyBotDefaults()
		}
	}

	// Blackberry goes next because it reads as MSIE & Safari
	if strings.Contains(ua, "blackberry") || strings.Contains(ua, "playbook") || strings.Contains(ua, "bb10") || strings.Contains(ua, "rim ") {
		u.Browser.Name = BrowserBlackberry
		return u.applyBotDefaults()
	}

	if strings.Contains(ua, "applewebkit") {
		inApp := webkitApp(ua)
		switch {
		// An app rendering the page in a frame it controls. First, because every
		// check below would claim one: on Android these carry Chrome's token and
		// on iOS Safari's, and the app is the more specific answer.
		case inApp != BrowserUnknown:
			u.Browser.Name = inApp

		case strings.Contains(ua, "qq/") || strings.Contains(ua, "qqbrowser/"):
			u.Browser.Name = BrowserQQ

		case strings.Contains(ua, "opr/") || strings.Contains(ua, "opios/"):
			u.Browser.Name = BrowserOpera

		case strings.Contains(ua, "silk/"):
			u.Browser.Name = BrowserSilk

		case strings.Contains(ua, "edg/") || strings.Contains(ua, "edgios/") || strings.Contains(ua, "edga/") || strings.Contains(ua, "edge/") || strings.Contains(ua, "iemobile/") || strings.Contains(ua, "msie "):
			u.Browser.Name = BrowserIE

		case strings.Contains(ua, "ucbrowser/") || strings.Contains(ua, "ucweb/"):
			u.Browser.Name = BrowserUCBrowser

		case strings.Contains(ua, "nintendobrowser/"):
			u.Browser.Name = BrowserNintendo

		case strings.Contains(ua, "samsungbrowser/"):
			u.Browser.Name = BrowserSamsung

		case strings.Contains(ua, "coc_coc_browser/"):
			u.Browser.Name = BrowserCocCoc

		case strings.Contains(ua, "yabrowser/"):
			u.Browser.Name = BrowserYandex

		// Edge, Silk and other chrome-identifying browsers must evaluate before chrome, unless we want to add more overhead
		case strings.Contains(ua, "chrome/") || strings.Contains(ua, "crios/") || strings.Contains(ua, "chromium/") || strings.Contains(ua, "crmo/"):
			// Chrome, or one of the browsers and webviews built on it, which
			// name themselves in the tail of the agent.
			u.Browser.Name = chromiumBrowser(ua)

		case strings.Contains(ua, "android") && !strings.Contains(ua, "chrome/") && strings.Contains(ua, "version/") && !strings.Contains(ua, "like android"):
			// Android WebView on Android >= 4.4 is purposefully being identified as Chrome above -- https://developer.chrome.com/multidevice/webview/overview
			u.Browser.Name = BrowserAndroid

		case strings.Contains(ua, "fxios"):
			u.Browser.Name = BrowserFirefox

		case strings.Contains(ua, " spotify/"):
			u.Browser.Name = BrowserSpotify

		// presume it's safari unless an esoteric browser is being specified (webOSBrowser, SamsungBrowser, etc.)
		case strings.Contains(ua, "like gecko") && strings.Contains(ua, "mozilla/") && strings.Contains(ua, "safari/") && !strings.Contains(ua, "linux") && !strings.Contains(ua, "android") && !strings.Contains(ua, "browser/") && !strings.Contains(ua, "os/") && !strings.Contains(ua, "yabrowser/"):
			u.Browser.Name = BrowserSafari

		// if we got this far and the device is iPhone or iPad, assume safari. Some agents don't actually contain the word "safari"
		case strings.Contains(ua, "iphone") || strings.Contains(ua, "ipad"):
			u.Browser.Name = BrowserSafari

		// Google's search app on iPhone, leverages native Safari rather than Chrome
		case strings.Contains(ua, " gsa/"):
			u.Browser.Name = BrowserSafari

		default:
			goto notwebkit

		}
		return u.applyBotDefaults()
	}

notwebkit:
	switch {
	case strings.Contains(ua, "qq/") || strings.Contains(ua, "qqbrowser/"):
		u.Browser.Name = BrowserQQ

	case strings.Contains(ua, "msie") || strings.Contains(ua, "trident"):
		u.Browser.Name = BrowserIE

	case strings.Contains(ua, "gecko") && (strings.Contains(ua, "firefox") || strings.Contains(ua, "iceweasel") || strings.Contains(ua, "seamonkey") || strings.Contains(ua, "icecat")):
		u.Browser.Name = BrowserFirefox

	case strings.Contains(ua, "presto") || strings.Contains(ua, "opera"):
		u.Browser.Name = BrowserOpera

	case strings.Contains(ua, "ucbrowser"):
		u.Browser.Name = BrowserUCBrowser

	// Yandex names every one of its crawlers "Yandex<something>" and its own
	// browser is matched above, so the bare vendor name is safe here. Yahoo's is
	// not, and is handled by token in botMarkers instead.
	case strings.Contains(ua, "yandex"):
		u.Browser.Name = BrowserYandexBot

	// A TV's video player, not a script: GStreamer names the HTTP library it
	// fetches with - "curlhttpsrc libcurl/7.78.0" - and curl/ is a bot marker.
	case isGStreamer(ua):
		u.Browser.Name = BrowserUnknown

	default:
		// No browser token at all: the shape of a script, an HTTP library or a
		// crawler that never pretended to be a browser. None of those trip
		// botSuspect, so they get the full pass here, where it costs nothing -
		// the alternative for these agents is reporting Unknown. It is also the
		// one place a bare contact URL can be trusted, nothing here being a
		// browser.
		switch name, ok := botName(ua); {
		case ok:
			u.Browser.Name = name
		case hasContactURL(ua):
			u.Browser.Name = BrowserBot
		default:
			u.Browser.Name = BrowserUnknown
		}
	}

	return u.applyBotDefaults()
}

// Retrieve browser version
// Methods used in order:
// 1st: look for generic version/#
// 2nd: look for browser-specific instructions (e.g. chrome/34)
// 3rd: infer from OS (iOS only)
func (u *UserAgent) parseBrowserVersion(ua string) {
	switch u.Browser.Name {
	// These state their own version, and the "version/" token in their agents
	// belongs to something else: to the engine an app embeds, or to whatever an
	// Android vendor decided to put there.
	case BrowserChrome, BrowserFacebook, BrowserInstagram, BrowserWeChat, BrowserTikTok,
		BrowserSnapchat, BrowserLine, BrowserVivaldi, BrowserWhale, BrowserMIUI,
		BrowserHuawei, BrowserDuckDuckGo, BrowserUCBrowser, BrowserYandex, BrowserQQ:

	default:
		// if there is a 'version/#' attribute with numeric version, use it
		if u.Browser.Version.parseAfter(ua, "version/") {
			return
		}
	}

	switch u.Browser.Name {
	case BrowserChrome:
		// match both chrome and crios
		_ = u.Browser.Version.parseAfter(ua, "chrome/", "crios/", "crmo/")
	case BrowserYandex:
		_ = u.Browser.Version.parseAfter(ua, "yabrowser/")
	case BrowserQQ:
		_ = u.Browser.Version.parseAfter(ua, "qq/", "qqbrowser/")
	case BrowserIE:
		if u.Browser.Version.parseAfter(ua, "msie ", "edge/", "edgios/", "edga/", "edg/") {
			return
		}

		// get MSIE version from trident version https://en.wikipedia.org/wiki/Trident_(layout_engine)
		if u.Browser.Version.parseAfter(ua, "trident/") {
			// convert trident versions 3-7 to MSIE version
			if (u.Browser.Version.Major >= 3) && (u.Browser.Version.Major <= 7) {
				u.Browser.Version.Major += 4
			}
		}

	case BrowserFirefox:
		_ = u.Browser.Version.parseAfter(ua, "firefox/", "fxios/")

	case BrowserSafari: // executes typically if we're on iOS and not using a familiar browser
		u.Browser.Version = u.OS.Version
		// early Safari used a version number +1 to OS version
		if (u.Browser.Version.Major <= 3) && (u.Browser.Version.Major >= 1) {
			u.Browser.Version.Major++
		}

	case BrowserUCBrowser:
		_ = u.Browser.Version.parseAfter(ua, "ucbrowser/")

	case BrowserOpera:
		_ = u.Browser.Version.parseAfter(ua, "opr/", "opios/", "opera/")

	case BrowserSilk:
		_ = u.Browser.Version.parseAfter(ua, "silk/")

	case BrowserSpotify:
		_ = u.Browser.Version.parseAfter(ua, "spotify/")

	case BrowserCocCoc:
		_ = u.Browser.Version.parseAfter(ua, "coc_coc_browser/")

	// The in-app webviews. Facebook states the app version as FBAV and Instagram
	// states it after its name with a space, both of which are the app's own
	// numbering rather than a browser release.
	case BrowserFacebook:
		_ = u.Browser.Version.parseAfter(ua, "fbav/")
	case BrowserInstagram:
		_ = u.Browser.Version.parseAfter(ua, "instagram ")
	case BrowserWeChat:
		_ = u.Browser.Version.parseAfter(ua, "micromessenger/")
	case BrowserTikTok:
		_ = u.Browser.Version.parseAfter(ua, "musical_ly_", "trill_")
	case BrowserSnapchat:
		_ = u.Browser.Version.parseAfter(ua, "snapchat/")
	case BrowserLine:
		_ = u.Browser.Version.parseAfter(ua, "line/")

	case BrowserVivaldi:
		_ = u.Browser.Version.parseAfter(ua, "vivaldi/")
	case BrowserWhale:
		_ = u.Browser.Version.parseAfter(ua, "whale/")
	case BrowserMIUI:
		_ = u.Browser.Version.parseAfter(ua, "miuibrowser/")
	case BrowserHuawei:
		_ = u.Browser.Version.parseAfter(ua, "huaweibrowser/")
	case BrowserDuckDuckGo:
		_ = u.Browser.Version.parseAfter(ua, "duckduckgo/")
	}
}

// isGStreamer reports whether ua is GStreamer, the media framework the video
// players of TVs and set top boxes are built on. It fetches the ad's video and
// tracking pixels itself and names its HTTP source and library, never the TV:
// "GStreamer souphttpsrc 1.20.6 libsoup/2.72.0".
func isGStreamer(ua string) bool {
	return strings.HasPrefix(ua, "gstreamer ")
}
