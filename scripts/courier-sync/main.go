// courier-sync puts Video's email templates into Courier and publishes them
// (courier.Sync). Run it after changing mailer/templates:
//
//	HILLVIEW_COURIER_KEY=... go run ./scripts/courier-sync
//	go run ./scripts/courier-sync -dry-run    # list only, no key needed
//
// The key is the Courier app `hillview`'s API key (Keyring HILLVIEW_COURIER_KEY).
// COURIER_API_URL overrides https://courier.appleby.cloud. Package mailer reads env at
// init, so this needs the API's environment loaded (or KEYRING_* set).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/hillview.tv/videoAPI/mailer/courier"
)

func main() {
	dry := flag.Bool("dry-run", false, "print what would be synced")
	flag.Parse()
	if *dry {
		for _, g := range courier.CourierGroups {
			fmt.Printf("group %s (%s)\n", g.Slug, g.Kind)
		}
		for _, t := range courier.CourierTemplates {
			fmt.Printf("template %s (%q) group %q, %d bytes of HTML\n", t.Slug, t.Name, t.Group, len(t.HTML))
		}
		return
	}
	base := os.Getenv("COURIER_API_URL")
	if base == "" {
		base = "https://courier.appleby.cloud"
	}
	key := os.Getenv("HILLVIEW_COURIER_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, "HILLVIEW_COURIER_KEY is not set (or pass -dry-run)")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	res, err := courier.Sync(ctx, base, key)
	for slug, v := range res {
		fmt.Printf("template %s published version %d\n", slug, v)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "sync failed:", err)
		os.Exit(1)
	}
}
