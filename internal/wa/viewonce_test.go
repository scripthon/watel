package wa

import (
	"context"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

// In android mode the server delivers view-once media itself. It must reach
// the topic labelled as view-once instead of being dropped. The media has no
// path here, so the download fails offline and leaves a note: the label and
// the caption must survive either way.
func TestDirectViewOnceIsForwardedWithLabel(t *testing.T) {
	client := newOfflineClient(t)
	chat := types.NewJID("6281234567890", types.DefaultUserServer)

	evt := &events.Message{RawMessage: &waE2E.Message{
		ViewOnceMessageV2: &waE2E.FutureProofMessage{Message: &waE2E.Message{
			ImageMessage: &waE2E.ImageMessage{
				Caption:  proto.String("rahasia"),
				Mimetype: proto.String("image/jpeg"),
				ViewOnce: proto.Bool(true),
			},
		}},
	}}
	evt.Info.Chat, evt.Info.Sender, evt.Info.ID = chat, chat, "VO1"
	evt.UnwrapRaw()

	got := client.extract(context.Background(), evt)
	if got == nil {
		t.Fatal("a direct view-once message was dropped")
	}
	if !strings.Contains(got.Text, "(view once)") {
		t.Errorf("Text = %q, want the view-once label", got.Text)
	}
	if !strings.Contains(got.Text, "rahasia") {
		t.Errorf("Text = %q, want the caption kept", got.Text)
	}
}
