package wa

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/proto/waWa6"
	"go.mau.fi/whatsmeow/store"
)

// Companion modes: the identity the bridge presents to WhatsApp when pairing.
//
// The server decides what a linked device receives from the identity it had at
// pairing time. A plain WhatsApp Web client only gets an empty placeholder for
// view-once messages; a companion registered as an Android phone gets the
// media itself. This mirrors Baileys' Browsers.android (PR #2201).
const (
	// ModeAndroid registers as an Android phone. Receives view-once media.
	ModeAndroid = "android"
	// ModeSMB is the same for WhatsApp Business accounts, which reject a
	// plain Android companion (Baileys issue #2782).
	ModeSMB = "smb"
	// ModeWeb is whatsmeow's default WhatsApp Web identity.
	ModeWeb = "web"
)

// applyCompanionMode sets whatsmeow's package-level identity. It must run
// before the client is created, and only matters when pairing.
func applyCompanionMode(mode string) error {
	switch mode {
	case ModeWeb:
		// Keep whatsmeow's defaults: exactly what the bridge always used.
	case ModeAndroid:
		store.BaseClientPayload.UserAgent.Platform = waWa6.ClientPayload_UserAgent_ANDROID.Enum()
		store.BaseClientPayload.WebInfo = nil
		store.DeviceProps.PlatformType = waCompanionReg.DeviceProps_ANDROID_PHONE.Enum()
	case ModeSMB:
		// Business registration needs webInfo to stay present.
		store.BaseClientPayload.UserAgent.Platform = waWa6.ClientPayload_UserAgent_SMB_ANDROID.Enum()
		store.DeviceProps.PlatformType = waCompanionReg.DeviceProps_ANDROID_PHONE.Enum()
	default:
		return fmt.Errorf("unknown companion mode %q (use android, smb or web)", mode)
	}
	return nil
}

// modeFile records which mode a session was paired with, next to the session db.
func modeFile(sessionDB string) string { return sessionDB + ".mode" }

// checkPairedMode refuses to run a session under a different mode than it was
// paired with: the server would silently keep treating it as the old identity.
// Sessions paired before modes existed have no record and count as web.
func checkPairedMode(paired bool, path, mode string) error {
	if !paired {
		return nil
	}
	saved := ModeWeb
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		saved = strings.TrimSpace(string(data))
	case !errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("read %s: %w", path, err)
	}
	if saved == mode {
		return nil
	}
	return fmt.Errorf("the WhatsApp session was paired in %q mode but WA_COMPANION_MODE is %q; "+
		"either set WA_COMPANION_MODE=%s, or move the session database aside (keep it to go back; the topic mapping in the bridge db is untouched) and pair again",
		saved, mode, saved)
}

// recordPairedMode remembers the mode a fresh pairing used.
func recordPairedMode(path, mode string) error {
	return os.WriteFile(path, []byte(mode+"\n"), 0o600)
}
